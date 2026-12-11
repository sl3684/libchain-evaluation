package main

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

const (
	configKey     = "CONFIG"
	batteryPrefix = "BATTERY_"
	docTypeBatt   = "Battery"
)

type SmartContract struct {
	contractapi.Contract
}

// ---------------------------------------------------------------------------
// Configuration: the REA switch
// ---------------------------------------------------------------------------

// InitConfig sets whether the REA checks are enforced ("true" for C2, "false" for C1).
// It must be called once after deployment and refuses to overwrite an existing value,
// so a deployed chaincode cannot be switched between configurations.
func (s *SmartContract) InitConfig(ctx contractapi.TransactionContextInterface, reaEnabled string) error {
	existing, err := ctx.GetStub().GetState(configKey)
	if err != nil {
		return err
	}
	if existing != nil {
		return coded(CodeDuplicate, "configuration is already initialised and cannot be changed")
	}
	var enabled bool
	switch strings.ToLower(strings.TrimSpace(reaEnabled)) {
	case "true":
		enabled = true
	case "false":
		enabled = false
	default:
		return coded(CodeBadRequest, "reaEnabled must be \"true\" or \"false\"")
	}
	submitter, err := submitterOf(ctx)
	if err != nil {
		return err
	}
	cfg := Config{REAEnabled: enabled, InitialisedAt: txTime(ctx), InitialisedBy: submitter.Name}
	raw, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	return ctx.GetStub().PutState(configKey, raw)
}

// GetConfig returns the configuration as JSON.
func (s *SmartContract) GetConfig(ctx contractapi.TransactionContextInterface) (string, error) {
	cfg, err := loadConfig(ctx)
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(cfg)
	return string(raw), err
}

// ---------------------------------------------------------------------------
// Write transactions. Each takes the battery ID and the record as a JSON string
// (the same body the REST interface receives) and returns the updated battery.
// ---------------------------------------------------------------------------

// RegisterBattery creates a battery.
func (s *SmartContract) RegisterBattery(ctx contractapi.TransactionContextInterface, batteryID, recordJSON string) (string, error) {
	var rec Registration
	if err := parseRecord(recordJSON, &rec, &rec.RecordMeta); err != nil {
		return "", err
	}
	batteryID = strings.TrimSpace(batteryID)
	if batteryID == "" {
		return "", coded(CodeBadRequest, "batteryId is required")
	}
	w, err := beginWrite(ctx)
	if err != nil {
		return "", err
	}
	existing, err := getBattery(ctx, batteryID)
	if err != nil {
		return "", err
	}
	if existing != nil {
		return "", coded(CodeDuplicate, "battery %s already exists", batteryID)
	}
	if err := validateREA(w.cfg, EventRegistration, nil, w.submitter); err != nil {
		return "", err
	}
	w.stamp(&rec.RecordMeta)
	b := &Battery{
		DocType:         docTypeBatt,
		BatteryID:       batteryID,
		Status:          statusAfter(EventRegistration, "", ""),
		Registration:    rec,
		VehicleBindings: []VehicleBinding{},
		Maintenance:     []MaintenanceRecord{},
		EolAssessments:  []EolAssessment{},
		RecyclingClaims: []RecyclingClaim{},
		CreatedAt:       w.txTime,
	}
	return putBattery(ctx, b, w.txTime)
}

// BindVehicle records that the battery was installed in a vehicle; the battery enters service.
func (s *SmartContract) BindVehicle(ctx contractapi.TransactionContextInterface, batteryID, recordJSON string) (string, error) {
	var rec VehicleBinding
	if err := parseRecord(recordJSON, &rec, &rec.RecordMeta); err != nil {
		return "", err
	}
	if strings.TrimSpace(rec.VIN) == "" {
		return "", coded(CodeBadRequest, "vin is required")
	}
	w, b, err := beginRecord(ctx, EventVehicleBinding, batteryID, rec.RecordID)
	if err != nil {
		return "", err
	}
	w.stamp(&rec.RecordMeta)
	b.VehicleBindings = append(b.VehicleBindings, rec)
	b.Status = statusAfter(EventVehicleBinding, b.Status, "")
	return putBattery(ctx, b, w.txTime)
}

// AddMaintenance records a maintenance event.
func (s *SmartContract) AddMaintenance(ctx contractapi.TransactionContextInterface, batteryID, recordJSON string) (string, error) {
	var rec MaintenanceRecord
	if err := parseRecord(recordJSON, &rec, &rec.RecordMeta); err != nil {
		return "", err
	}
	w, b, err := beginRecord(ctx, EventMaintenance, batteryID, rec.RecordID)
	if err != nil {
		return "", err
	}
	w.stamp(&rec.RecordMeta)
	b.Maintenance = append(b.Maintenance, rec)
	b.Status = statusAfter(EventMaintenance, b.Status, "")
	return putBattery(ctx, b, w.txTime)
}

// AddEolAssessment records the end-of-life assessment and its outcome; the battery leaves service.
func (s *SmartContract) AddEolAssessment(ctx contractapi.TransactionContextInterface, batteryID, recordJSON string) (string, error) {
	var rec EolAssessment
	if err := parseRecord(recordJSON, &rec, &rec.RecordMeta); err != nil {
		return "", err
	}
	if rec.Outcome != OutcomeRecycling && rec.Outcome != OutcomeSecondLife {
		return "", coded(CodeBadRequest, "outcome must be %s or %s", OutcomeRecycling, OutcomeSecondLife)
	}
	w, b, err := beginRecord(ctx, EventEolAssessment, batteryID, rec.RecordID)
	if err != nil {
		return "", err
	}
	w.stamp(&rec.RecordMeta)
	b.EolAssessments = append(b.EolAssessments, rec)
	b.Status = statusAfter(EventEolAssessment, b.Status, rec.Outcome)
	return putBattery(ctx, b, w.txTime)
}

// AddRecyclingClaim records that the battery was recycled.
func (s *SmartContract) AddRecyclingClaim(ctx contractapi.TransactionContextInterface, batteryID, recordJSON string) (string, error) {
	var rec RecyclingClaim
	if err := parseRecord(recordJSON, &rec, &rec.RecordMeta); err != nil {
		return "", err
	}
	w, b, err := beginRecord(ctx, EventRecyclingClaim, batteryID, rec.RecordID)
	if err != nil {
		return "", err
	}
	w.stamp(&rec.RecordMeta)
	b.RecyclingClaims = append(b.RecyclingClaims, rec)
	b.Status = statusAfter(EventRecyclingClaim, b.Status, "")
	return putBattery(ctx, b, w.txTime)
}

// ---------------------------------------------------------------------------
// Queries
// ---------------------------------------------------------------------------

// QueryBattery returns the battery document as JSON.
func (s *SmartContract) QueryBattery(ctx contractapi.TransactionContextInterface, batteryID string) (string, error) {
	raw, err := ctx.GetStub().GetState(batteryPrefix + batteryID)
	if err != nil {
		return "", err
	}
	if raw == nil {
		return "", coded(CodeNotFound, "battery %s does not exist", batteryID)
	}
	return string(raw), nil
}

// HistoryEntry is one committed version of a battery document.
type HistoryEntry struct {
	TxID      string          `json:"txId"`
	Timestamp string          `json:"timestamp"`
	IsDelete  bool            `json:"isDelete"`
	Value     json.RawMessage `json:"value,omitempty"`
}

// GetBatteryHistory returns every committed version of the battery document, newest first.
// The history comes from the ledger itself and cannot be edited through the chaincode.
func (s *SmartContract) GetBatteryHistory(ctx contractapi.TransactionContextInterface, batteryID string) (string, error) {
	it, err := ctx.GetStub().GetHistoryForKey(batteryPrefix + batteryID)
	if err != nil {
		return "", err
	}
	defer it.Close()
	entries := []HistoryEntry{}
	for it.HasNext() {
		mod, err := it.Next()
		if err != nil {
			return "", err
		}
		entry := HistoryEntry{TxID: mod.TxId, IsDelete: mod.IsDelete}
		if mod.Timestamp != nil {
			entry.Timestamp = time.Unix(mod.Timestamp.Seconds, int64(mod.Timestamp.Nanos)).UTC().Format(time.RFC3339Nano)
		}
		if !mod.IsDelete && len(mod.Value) > 0 {
			entry.Value = json.RawMessage(mod.Value)
		}
		entries = append(entries, entry)
	}
	if len(entries) == 0 {
		return "", coded(CodeNotFound, "battery %s does not exist", batteryID)
	}
	raw, err := json.Marshal(entries)
	return string(raw), err
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// writeCtx holds what every write needs: the configuration, the submitter and the transaction time.
type writeCtx struct {
	cfg       Config
	submitter Submitter
	txID      string
	txTime    string
}

// stamp fills the server-side fields of a record, overwriting anything the client sent for them.
func (w *writeCtx) stamp(meta *RecordMeta) {
	meta.SubmittedBy = w.submitter.Name
	meta.SubmitterMSP = w.submitter.MSPID
	meta.SubmitterRole = w.submitter.Role
	meta.TxID = w.txID
	meta.TxTimestamp = w.txTime
}

func beginWrite(ctx contractapi.TransactionContextInterface) (*writeCtx, error) {
	cfg, err := loadConfig(ctx)
	if err != nil {
		return nil, err
	}
	submitter, err := submitterOf(ctx)
	if err != nil {
		return nil, err
	}
	return &writeCtx{cfg: cfg, submitter: submitter, txID: ctx.GetStub().GetTxID(), txTime: txTime(ctx)}, nil
}

// beginRecord runs everything that precedes a write to an existing battery: basic validation
// (battery exists, record ID unused) in every configuration, then the REA checks.
func beginRecord(ctx contractapi.TransactionContextInterface, event, batteryID, recordID string) (*writeCtx, *Battery, error) {
	w, err := beginWrite(ctx)
	if err != nil {
		return nil, nil, err
	}
	b, err := getBattery(ctx, batteryID)
	if err != nil {
		return nil, nil, err
	}
	if b == nil {
		return nil, nil, coded(CodeNotFound, "battery %s does not exist", batteryID)
	}
	if hasRecord(b, recordID) {
		return nil, nil, coded(CodeDuplicate, "record %s already exists on battery %s", recordID, batteryID)
	}
	if err := validateREA(w.cfg, event, b, w.submitter); err != nil {
		return nil, nil, err
	}
	return w, b, nil
}

// parseRecord decodes the record body and checks the fields every record must have.
func parseRecord(recordJSON string, rec any, meta *RecordMeta) error {
	if err := json.Unmarshal([]byte(recordJSON), rec); err != nil {
		return coded(CodeBadRequest, "record is not valid JSON: %v", err)
	}
	meta.RecordID = strings.TrimSpace(meta.RecordID)
	if meta.RecordID == "" {
		return coded(CodeBadRequest, "recordId is required")
	}
	return nil
}

func loadConfig(ctx contractapi.TransactionContextInterface) (Config, error) {
	var cfg Config
	raw, err := ctx.GetStub().GetState(configKey)
	if err != nil {
		return cfg, err
	}
	if raw == nil {
		return cfg, coded(CodeConfigMissing, "chaincode is not initialised; call InitConfig first")
	}
	return cfg, json.Unmarshal(raw, &cfg)
}

func getBattery(ctx contractapi.TransactionContextInterface, batteryID string) (*Battery, error) {
	raw, err := ctx.GetStub().GetState(batteryPrefix + batteryID)
	if err != nil || raw == nil {
		return nil, err
	}
	var b Battery
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil, err
	}
	return &b, nil
}

func putBattery(ctx contractapi.TransactionContextInterface, b *Battery, updatedAt string) (string, error) {
	b.UpdatedAt = updatedAt
	raw, err := json.Marshal(b)
	if err != nil {
		return "", err
	}
	if err := ctx.GetStub().PutState(batteryPrefix+b.BatteryID, raw); err != nil {
		return "", err
	}
	return string(raw), nil
}

// submitterOf reads the submitter's name, organization and role from its certificate.
// The role is the "role" attribute that the Fabric CA wrote into the certificate.
func submitterOf(ctx contractapi.TransactionContextInterface) (Submitter, error) {
	var s Submitter
	id := ctx.GetClientIdentity()
	mspID, err := id.GetMSPID()
	if err != nil {
		return s, err
	}
	cert, err := id.GetX509Certificate()
	if err != nil {
		return s, err
	}
	role, _, err := id.GetAttributeValue("role")
	if err != nil {
		return s, err
	}
	return Submitter{Name: cert.Subject.CommonName, MSPID: mspID, Role: role}, nil
}

// txTime is the transaction timestamp, identical on every endorsing peer.
func txTime(ctx contractapi.TransactionContextInterface) string {
	ts, err := ctx.GetStub().GetTxTimestamp()
	if err != nil {
		return ""
	}
	return time.Unix(ts.Seconds, int64(ts.Nanos)).UTC().Format(time.RFC3339Nano)
}
