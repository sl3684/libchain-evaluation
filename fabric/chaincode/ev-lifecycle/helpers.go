package main

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"strconv"
	"strings"
	"time"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

const (
	prefixBatteryManufacturer = "BMANU"
	prefixEVManufacturer      = "EVMANU"
	prefixRecycler            = "RECY"
	prefixOwner               = "OWNER"
	prefixBatteryType         = "BTYPE"
	prefixEVType              = "EVTYPE"
	prefixBattery             = "BATT"
	prefixEV                  = "EV"
	prefixTest                = "TEST"
)

func txRFC3339(ctx contractapi.TransactionContextInterface) string {
	ts, err := ctx.GetStub().GetTxTimestamp()
	if err != nil {
		return time.Now().UTC().Format(time.RFC3339Nano)
	}
	return time.Unix(ts.Seconds, int64(ts.Nanos)).UTC().Format(time.RFC3339Nano)
}

func newID(ctx contractapi.TransactionContextInterface, prefix string) (string, error) {
	ts, err := ctx.GetStub().GetTxTimestamp()
	if err != nil {
		return "", err
	}
	// Client SDKs set the transaction timestamp with millisecond resolution, so two transactions
	// submitted in the same millisecond used to get the same ID and silently overwrite each other.
	// The sub-millisecond digits are therefore taken from the transaction ID, which is unique and
	// identical on every endorsing peer. The ID keeps its format: <prefix>_<seconds><9 digits>.
	return fmt.Sprintf("%s_%d%09d", prefix, ts.Seconds, uniqueNanos(ts.Nanos, ctx.GetStub().GetTxID())), nil
}

// uniqueNanos keeps the millisecond part of nanos and replaces the rest with a value derived from txID.
func uniqueNanos(nanos int32, txID string) int32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(txID))
	return (nanos/1_000_000)*1_000_000 + int32(h.Sum32()%1_000_000)
}

// batteryByManufacturerIndex is a composite-key index: one key per (manufacturer, battery).
// Registering a battery only creates its own key, so concurrent registrations for the same
// manufacturer no longer conflict. It replaces the single list key IDX_MANUFACTURER_<id>_BATTERIES,
// which every registration had to read and rewrite; that list is still read for older batteries.
const batteryByManufacturerIndex = "MANUFACTURER~BATTERY"

func addBatteryToManufacturerIndex(ctx contractapi.TransactionContextInterface, manufacturerID, batteryID string) error {
	key, err := ctx.GetStub().CreateCompositeKey(batteryByManufacturerIndex, []string{manufacturerID, batteryID})
	if err != nil {
		return err
	}
	return ctx.GetStub().PutState(key, []byte{0})
}

func batteriesByManufacturer(ctx contractapi.TransactionContextInterface, manufacturerID string) ([]*Battery, error) {
	list, err := queryByIndex[Battery](ctx, "IDX_MANUFACTURER_"+manufacturerID+"_BATTERIES")
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, b := range list {
		seen[b.BatteryID] = true
	}
	it, err := ctx.GetStub().GetStateByPartialCompositeKey(batteryByManufacturerIndex, []string{manufacturerID})
	if err != nil {
		return nil, err
	}
	defer it.Close()
	for it.HasNext() {
		kv, err := it.Next()
		if err != nil {
			return nil, err
		}
		_, parts, err := ctx.GetStub().SplitCompositeKey(kv.Key)
		if err != nil || len(parts) != 2 || seen[parts[1]] {
			continue
		}
		if b, err := getJSON[Battery](ctx, parts[1]); err == nil {
			seen[parts[1]] = true
			list = append(list, b)
		}
	}
	return list, nil
}

func putJSON(ctx contractapi.TransactionContextInterface, key string, value any) error {
	bytes, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return ctx.GetStub().PutState(key, bytes)
}

func getJSON[T any](ctx contractapi.TransactionContextInterface, key string) (*T, error) {
	bytes, err := ctx.GetStub().GetState(key)
	if err != nil {
		return nil, err
	}
	if bytes == nil {
		return nil, fmt.Errorf("asset %s does not exist", key)
	}
	var value T
	if err := json.Unmarshal(bytes, &value); err != nil {
		return nil, err
	}
	return &value, nil
}

func exists(ctx contractapi.TransactionContextInterface, key string) (bool, error) {
	bytes, err := ctx.GetStub().GetState(key)
	return bytes != nil, err
}

func parseFloat(value string, fieldName string) (float64, error) {
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be a number", fieldName)
	}
	return parsed, nil
}

func addToIndex(ctx contractapi.TransactionContextInterface, indexKey string, id string) error {
	var ids []string
	bytes, err := ctx.GetStub().GetState(indexKey)
	if err != nil {
		return err
	}
	if bytes != nil {
		if err := json.Unmarshal(bytes, &ids); err != nil {
			return err
		}
	}
	for _, existing := range ids {
		if existing == id {
			return nil
		}
	}
	ids = append(ids, id)
	return putJSON(ctx, indexKey, ids)
}

func removeFromIndex(ctx contractapi.TransactionContextInterface, indexKey string, id string) error {
	var ids []string
	bytes, err := ctx.GetStub().GetState(indexKey)
	if err != nil || bytes == nil {
		return err
	}
	if err := json.Unmarshal(bytes, &ids); err != nil {
		return err
	}
	filtered := make([]string, 0, len(ids))
	for _, existing := range ids {
		if existing != id {
			filtered = append(filtered, existing)
		}
	}
	return putJSON(ctx, indexKey, filtered)
}

func queryAllByPrefix[T any](ctx contractapi.TransactionContextInterface, prefix string) ([]*T, error) {
	startKey := prefix + "_"
	endKey := prefix + "_" + "\x7f"
	iterator, err := ctx.GetStub().GetStateByRange(startKey, endKey)
	if err != nil {
		return nil, err
	}
	defer iterator.Close()

	results := []*T{}
	for iterator.HasNext() {
		item, err := iterator.Next()
		if err != nil {
			return nil, err
		}
		if strings.HasPrefix(item.Key, "IDX_") {
			continue
		}
		var value T
		if err := json.Unmarshal(item.Value, &value); err != nil {
			continue
		}
		results = append(results, &value)
	}
	return results, nil
}

func queryByIndex[T any](ctx contractapi.TransactionContextInterface, indexKey string) ([]*T, error) {
	bytes, err := ctx.GetStub().GetState(indexKey)
	if err != nil || bytes == nil {
		return []*T{}, err
	}
	var ids []string
	if err := json.Unmarshal(bytes, &ids); err != nil {
		return nil, err
	}
	results := []*T{}
	for _, id := range ids {
		value, err := getJSON[T](ctx, id)
		if err == nil {
			results = append(results, value)
		}
	}
	return results, nil
}
