package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

const eventTypeSohAssessment = "SOH_ASSESSMENT"

var sha256Hex = regexp.MustCompile(`^[0-9a-f]{64}$`)

func parseSohAssessmentDetail(detailJSON string) (*SohAssessmentDetail, error) {
	var d SohAssessmentDetail
	dec := json.NewDecoder(strings.NewReader(detailJSON))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&d); err != nil {
		return nil, fmt.Errorf("invalid SoH assessment detail: %w", err)
	}
	d.DataSha256 = strings.ToLower(strings.TrimSpace(d.DataSha256))
	return &d, nil
}

// sohInstallation picks the installation a BMS log belongs to: the given vehicle, or the
// battery's current (else most recent) vehicle when vin is empty.
func sohInstallation(b *Battery, vin string) (*Installation, error) {
	installs := installationsOf(b)
	if len(installs) == 0 {
		return nil, fmt.Errorf("battery %s has never been fitted to a vehicle", b.BatteryID)
	}
	if vin == "" {
		return &installs[len(installs)-1], nil
	}
	for i := len(installs) - 1; i >= 0; i-- {
		if installs[i].VIN == vin {
			return &installs[i], nil
		}
	}
	return nil, fmt.Errorf("battery %s was never fitted to vehicle %s; the BMS log must come from a vehicle that carried it", b.BatteryID, vin)
}

// validateSohAssessment returns the installation the assessment is attributed to.
func validateSohAssessment(b *Battery, d *SohAssessmentDetail, vin string) (*Installation, error) {
	if err := forbidIfRecycledOrSecondLife(b); err != nil {
		return nil, err
	}
	if err := requireStatus(b, statusInUse, statusEndOfLife); err != nil {
		return nil, err
	}
	if d.SohPct <= 0 || d.SohPct > 100 {
		return nil, fmt.Errorf("sohPct must be in (0, 100], got %v", d.SohPct)
	}
	if !sha256Hex.MatchString(d.DataSha256) {
		return nil, fmt.Errorf("dataSha256 must be 64 lowercase hex characters")
	}
	if strings.TrimSpace(d.ModelName) == "" || strings.TrimSpace(d.ModelVersion) == "" {
		return nil, fmt.Errorf("modelName and modelVersion are required")
	}
	if d.WindowEndKm < d.WindowStartKm {
		return nil, fmt.Errorf("windowEndKm (%v) is before windowStartKm (%v)", d.WindowEndKm, d.WindowStartKm)
	}
	for _, e := range b.MaintenanceEvents {
		if e.SohAssessment != nil && e.SohAssessment.DataSha256 == d.DataSha256 {
			return nil, fmt.Errorf("battery %s already has an SoH assessment for this data (event %s)", b.BatteryID, e.EventID)
		}
	}
	inst, err := sohInstallation(b, vin)
	if err != nil {
		return nil, err
	}
	if d.WindowStartKm < inst.StartKm {
		return nil, fmt.Errorf("log starts at %v km, before battery %s was installed in vehicle %s at %v km", d.WindowStartKm, b.BatteryID, inst.VIN, inst.StartKm)
	}
	if inst.EndKm != nil && d.WindowEndKm > *inst.EndKm {
		return nil, fmt.Errorf("log ends at %v km, after battery %s was removed from vehicle %s at %v km", d.WindowEndKm, b.BatteryID, inst.VIN, *inst.EndKm)
	}
	for _, e := range b.MaintenanceEvents {
		if e.SohAssessment != nil && eventVIN(b, e.VIN) == inst.VIN && d.WindowEndKm < e.SohAssessment.WindowEndKm {
			return nil, fmt.Errorf("log ends at %v km, before the latest assessment for this vehicle (%v km, event %s)", d.WindowEndKm, e.SohAssessment.WindowEndKm, e.EventID)
		}
	}
	return inst, nil
}

// AddSohAssessment appends a model-based SoH estimate as a SOH_ASSESSMENT maintenance event.
// Who may call it is decided by the gateway; assessorRole is recorded for accountability.
func (s *SmartContract) AddSohAssessment(ctx contractapi.TransactionContextInterface, batteryID, vin, eventDate, assessorID, assessorName, assessorRole, detailJSON, notes, updatedBy, updatedAt string) (string, error) {
	battery, err := s.getBattery(ctx, batteryID)
	if err != nil {
		return "", err
	}
	detail, err := parseSohAssessmentDetail(detailJSON)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(assessorRole) == "" {
		return "", fmt.Errorf("assessorRole is required")
	}
	inst, err := validateSohAssessment(battery, detail, vin)
	if err != nil {
		return "", err
	}
	vin = inst.VIN
	materializeInstallations(battery)
	eventID, err := newID(ctx, "MEVT")
	if err != nil {
		return "", err
	}
	battery.MaintenanceEvents = append(battery.MaintenanceEvents, MaintenanceEvent{
		EventID:            eventID,
		VIN:                vin,
		BatteryID:          batteryID,
		EventDate:          eventDate,
		EventType:          eventTypeSohAssessment,
		ServiceCompanyID:   assessorID,
		ServiceCompanyName: assessorName,
		OdometerKm:         detail.WindowEndKm,
		StateOfHealthPct:   detail.SohPct,
		Notes:              notes,
		AssessorRole:       assessorRole,
		SohAssessment:      detail,
	})
	battery.UpdatedAt = updatedAt
	battery.UpdatedBy = updatedBy
	if err := s.putBattery(ctx, battery); err != nil {
		return "", err
	}
	return eventID, nil
}
