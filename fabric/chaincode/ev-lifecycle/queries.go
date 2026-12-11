package main

import (
	"encoding/json"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

func (s *SmartContract) QueryBattery(ctx contractapi.TransactionContextInterface, id string) (string, error) {
	battery, err := getJSON[Battery](ctx, id)
	if err != nil {
		return "", err
	}
	out, err := json.Marshal(battery)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func marshalQueryOne[T any](value *T) (string, error) {
	if value == nil {
		return "{}", nil
	}
	b, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (s *SmartContract) QueryEV(ctx contractapi.TransactionContextInterface, id string) (string, error) {
	v, err := getJSON[EV](ctx, id)
	if err != nil {
		return "", err
	}
	return marshalQueryOne(v)
}

func (s *SmartContract) QueryBatteryManufacturer(ctx contractapi.TransactionContextInterface, id string) (string, error) {
	v, err := getJSON[BatteryManufacturer](ctx, id)
	if err != nil {
		return "", err
	}
	return marshalQueryOne(v)
}

func (s *SmartContract) QueryEVManufacturer(ctx contractapi.TransactionContextInterface, id string) (string, error) {
	v, err := getJSON[EVManufacturer](ctx, id)
	if err != nil {
		return "", err
	}
	return marshalQueryOne(v)
}

func (s *SmartContract) QueryRecycler(ctx contractapi.TransactionContextInterface, id string) (string, error) {
	v, err := getJSON[Recycler](ctx, id)
	if err != nil {
		return "", err
	}
	return marshalQueryOne(v)
}

func (s *SmartContract) QueryEVOwner(ctx contractapi.TransactionContextInterface, id string) (string, error) {
	v, err := getJSON[EVOwner](ctx, id)
	if err != nil {
		return "", err
	}
	return marshalQueryOne(v)
}

func marshalQueryList[T any](list []*T) (string, error) {
	b, err := json.Marshal(list)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (s *SmartContract) QueryAllBatteryManufacturers(ctx contractapi.TransactionContextInterface) (string, error) {
	list, err := queryAllByPrefix[BatteryManufacturer](ctx, prefixBatteryManufacturer)
	if err != nil {
		return "", err
	}
	return marshalQueryList(list)
}

func (s *SmartContract) QueryAllEVManufacturers(ctx contractapi.TransactionContextInterface) (string, error) {
	list, err := queryAllByPrefix[EVManufacturer](ctx, prefixEVManufacturer)
	if err != nil {
		return "", err
	}
	return marshalQueryList(list)
}

func (s *SmartContract) QueryAllRecyclers(ctx contractapi.TransactionContextInterface) (string, error) {
	list, err := queryAllByPrefix[Recycler](ctx, prefixRecycler)
	if err != nil {
		return "", err
	}
	return marshalQueryList(list)
}

func (s *SmartContract) QueryAllEVOwners(ctx contractapi.TransactionContextInterface) (string, error) {
	list, err := queryAllByPrefix[EVOwner](ctx, prefixOwner)
	if err != nil {
		return "", err
	}
	return marshalQueryList(list)
}

func (s *SmartContract) QueryAllBatteryTypes(ctx contractapi.TransactionContextInterface) (string, error) {
	list, err := queryAllByPrefix[BatteryType](ctx, prefixBatteryType)
	if err != nil {
		return "", err
	}
	return marshalQueryList(list)
}

func (s *SmartContract) QueryAllBatteryTypesByManufacturer(ctx contractapi.TransactionContextInterface, manufacturerID string) (string, error) {
	list, err := queryByIndex[BatteryType](ctx, "IDX_MANUFACTURER_"+manufacturerID+"_BATTERY_TYPES")
	if err != nil {
		return "", err
	}
	return marshalQueryList(list)
}

func (s *SmartContract) QueryAllBatteries(ctx contractapi.TransactionContextInterface) (string, error) {
	list, err := queryAllByPrefix[Battery](ctx, prefixBattery)
	if err != nil {
		return "", err
	}
	return marshalQueryList(list)
}

func (s *SmartContract) QueryAllBatteriesByManufacturer(ctx contractapi.TransactionContextInterface, manufacturerID string) (string, error) {
	list, err := batteriesByManufacturer(ctx, manufacturerID)
	if err != nil {
		return "", err
	}
	return marshalQueryList(list)
}

func (s *SmartContract) QueryAllEVTypes(ctx contractapi.TransactionContextInterface) (string, error) {
	list, err := queryAllByPrefix[EVType](ctx, prefixEVType)
	if err != nil {
		return "", err
	}
	return marshalQueryList(list)
}

func (s *SmartContract) QueryAllEVTypesByManufacturer(ctx contractapi.TransactionContextInterface, manufacturerID string) (string, error) {
	list, err := queryByIndex[EVType](ctx, "IDX_MANUFACTURER_"+manufacturerID+"_EV_TYPES")
	if err != nil {
		return "", err
	}
	return marshalQueryList(list)
}

func (s *SmartContract) QueryAllEVs(ctx contractapi.TransactionContextInterface) (string, error) {
	list, err := queryAllByPrefix[EV](ctx, prefixEV)
	if err != nil {
		return "", err
	}
	return marshalQueryList(list)
}

func (s *SmartContract) QueryAllEVsByManufacturer(ctx contractapi.TransactionContextInterface, manufacturerID string) (string, error) {
	list, err := queryByIndex[EV](ctx, "IDX_MANUFACTURER_"+manufacturerID+"_EVS")
	if err != nil {
		return "", err
	}
	return marshalQueryList(list)
}

func (s *SmartContract) QueryAllEVsByOwner(ctx contractapi.TransactionContextInterface, ownerID string) (string, error) {
	list, err := queryByIndex[EV](ctx, "IDX_OWNER_"+ownerID+"_EVS")
	if err != nil {
		return "", err
	}
	return marshalQueryList(list)
}

func (s *SmartContract) QueryAllTestResults(ctx contractapi.TransactionContextInterface) (string, error) {
	list, err := queryAllByPrefix[TestResult](ctx, prefixTest)
	if err != nil {
		return "", err
	}
	return marshalQueryList(list)
}

func (s *SmartContract) QueryBatteryProduction(ctx contractapi.TransactionContextInterface, batteryID string) (string, error) {
	battery, err := getJSON[Battery](ctx, batteryID)
	if err != nil {
		return "", err
	}
	out, err := json.Marshal(battery.Production)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func (s *SmartContract) QueryVehicleProduction(ctx contractapi.TransactionContextInterface, batteryID string) (string, error) {
	battery, err := getJSON[Battery](ctx, batteryID)
	if err != nil {
		return "", err
	}
	if battery.VehicleProduction == nil {
		return "{}", nil
	}
	out, err := json.Marshal(battery.VehicleProduction)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func (s *SmartContract) QueryVehicleSales(ctx contractapi.TransactionContextInterface, batteryID string) (string, error) {
	battery, err := getJSON[Battery](ctx, batteryID)
	if err != nil {
		return "", err
	}
	if battery.VehicleSales == nil {
		return "{}", nil
	}
	out, err := json.Marshal(battery.VehicleSales)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func (s *SmartContract) QueryMaintenanceEventsByBattery(ctx contractapi.TransactionContextInterface, batteryID string) (string, error) {
	battery, err := getJSON[Battery](ctx, batteryID)
	if err != nil {
		return "", err
	}
	out, err := json.Marshal(battery.MaintenanceEvents)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func (s *SmartContract) QuerySwapEventsByBattery(ctx contractapi.TransactionContextInterface, batteryID string) (string, error) {
	battery, err := getJSON[Battery](ctx, batteryID)
	if err != nil {
		return "", err
	}
	out, err := json.Marshal(battery.SwapEvents)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func (s *SmartContract) QueryScrapRecordsByBattery(ctx contractapi.TransactionContextInterface, batteryID string) (string, error) {
	battery, err := getJSON[Battery](ctx, batteryID)
	if err != nil {
		return "", err
	}
	out, err := json.Marshal(battery.ScrapRecords)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func (s *SmartContract) QueryRecyclingRecordsByBattery(ctx contractapi.TransactionContextInterface, batteryID string) (string, error) {
	battery, err := getJSON[Battery](ctx, batteryID)
	if err != nil {
		return "", err
	}
	out, err := json.Marshal(battery.RecyclingRecords)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func (s *SmartContract) QuerySecondLifeRecordsByBattery(ctx contractapi.TransactionContextInterface, batteryID string) (string, error) {
	battery, err := getJSON[Battery](ctx, batteryID)
	if err != nil {
		return "", err
	}
	out, err := json.Marshal(battery.SecondLifeRecords)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func (s *SmartContract) QueryRegenerationRecordsByBattery(ctx contractapi.TransactionContextInterface, batteryID string) (string, error) {
	battery, err := getJSON[Battery](ctx, batteryID)
	if err != nil {
		return "", err
	}
	out, err := json.Marshal(battery.RegenerationRecords)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func (s *SmartContract) QueryCarbonFootprint(ctx contractapi.TransactionContextInterface, batteryID string) (string, error) {
	battery, err := getJSON[Battery](ctx, batteryID)
	if err != nil {
		return "", err
	}
	if battery.CarbonFootprint == nil {
		return "{}", nil
	}
	out, err := json.Marshal(battery.CarbonFootprint)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func (s *SmartContract) QueryCircularity(ctx contractapi.TransactionContextInterface, batteryID string) (string, error) {
	battery, err := getJSON[Battery](ctx, batteryID)
	if err != nil {
		return "", err
	}
	if battery.Circularity == nil {
		return "{}", nil
	}
	out, err := json.Marshal(battery.Circularity)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func (s *SmartContract) QuerySupplyChain(ctx contractapi.TransactionContextInterface, batteryID string) (string, error) {
	battery, err := getJSON[Battery](ctx, batteryID)
	if err != nil {
		return "", err
	}
	if battery.SupplyChain == nil {
		return "{}", nil
	}
	out, err := json.Marshal(battery.SupplyChain)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func (s *SmartContract) DebugListAllKeys(ctx contractapi.TransactionContextInterface) (string, error) {
	iterator, err := ctx.GetStub().GetStateByRange("", "")
	if err != nil {
		return "", err
	}
	defer iterator.Close()

	keys := []string{}
	for iterator.HasNext() {
		item, err := iterator.Next()
		if err != nil {
			return "", err
		}
		keys = append(keys, item.Key)
	}
	b, err := json.Marshal(keys)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
