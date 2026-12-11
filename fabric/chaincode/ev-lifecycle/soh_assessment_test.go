package main

import (
	"strings"
	"testing"
)

const validSha = "926b876f6cc1a5e3ad230827b25069bf66f08ec21dd74a04468e5c8f287d6329"

func inUseBattery() *Battery {
	return &Battery{
		BatteryID:         "BATT_1",
		CurrentStatus:     statusInUse,
		CurrentVehicleVIN: "VIN_A",
		VehicleSales:      &VehicleSales{},
		Installations:     []Installation{{VIN: "VIN_A", Reason: installReasonProduction}},
	}
}

func validDetail() *SohAssessmentDetail {
	return &SohAssessmentDetail{
		SohPct:        85.5,
		DataSha256:    validSha,
		ModelName:     "tcn_itransformer",
		ModelVersion:  "001646f04413",
		WindowStartKm: 100,
		WindowEndKm:   1800,
	}
}

func kmPtr(v float64) *float64 { return &v }

func TestParseSohAssessmentDetail(t *testing.T) {
	d, err := parseSohAssessmentDetail(`{"sohPct":85.5,"dataSha256":"` + strings.ToUpper(validSha) + `","modelName":"m","modelVersion":"v","windowStartKm":1,"windowEndKm":2,"warnings":["w"]}`)
	if err != nil {
		t.Fatal(err)
	}
	if d.DataSha256 != validSha || d.SohPct != 85.5 || len(d.Warnings) != 1 {
		t.Fatalf("unexpected detail: %+v", d)
	}
	if _, err := parseSohAssessmentDetail(`{"sohPct":85,"surprise":1}`); err == nil {
		t.Fatal("expected unknown field to be rejected")
	}
	if _, err := parseSohAssessmentDetail(`not json`); err == nil {
		t.Fatal("expected malformed JSON to be rejected")
	}
}

func TestValidateSohAssessment(t *testing.T) {
	inst, err := validateSohAssessment(inUseBattery(), validDetail(), "")
	if err != nil {
		t.Fatalf("valid assessment rejected: %v", err)
	}
	if inst.VIN != "VIN_A" {
		t.Fatalf("assessment attributed to %q, want VIN_A", inst.VIN)
	}

	swapped := func() *Battery {
		b := inUseBattery()
		b.Installations = []Installation{
			{VIN: "VIN_A", StartKm: 0, EndKm: kmPtr(5000), EndReason: endReasonSwap},
			{VIN: "VIN_B", StartKm: 20000, Reason: installReasonSwap},
		}
		b.CurrentVehicleVIN = "VIN_B"
		return b
	}

	cases := map[string]struct {
		battery func() *Battery
		detail  func(d *SohAssessmentDetail)
		vin     string
		wantErr string
	}{
		"not in use": {
			battery: func() *Battery { b := inUseBattery(); b.CurrentStatus = statusInVehicle; return b },
			wantErr: "invalid lifecycle state",
		},
		"recycled": {
			battery: func() *Battery { b := inUseBattery(); b.CurrentStatus = statusRecycled; return b },
			wantErr: "RECYCLED",
		},
		"soh zero":     {detail: func(d *SohAssessmentDetail) { d.SohPct = 0 }, wantErr: "sohPct"},
		"soh over 100": {detail: func(d *SohAssessmentDetail) { d.SohPct = 100.1 }, wantErr: "sohPct"},
		"short hash":   {detail: func(d *SohAssessmentDetail) { d.DataSha256 = "abc" }, wantErr: "dataSha256"},
		"no model":     {detail: func(d *SohAssessmentDetail) { d.ModelVersion = " " }, wantErr: "modelVersion"},
		"window order": {detail: func(d *SohAssessmentDetail) { d.WindowEndKm = 50 }, wantErr: "windowEndKm"},
		"duplicate data": {
			battery: func() *Battery {
				b := inUseBattery()
				b.MaintenanceEvents = []MaintenanceEvent{{EventID: "MEVT_1", VIN: "VIN_A", SohAssessment: validDetail()}}
				return b
			},
			wantErr: "already has an SoH assessment",
		},
		"unknown vehicle": {vin: "VIN_X", wantErr: "never fitted to vehicle VIN_X"},
		"log before install": {
			battery: swapped,
			detail:  func(d *SohAssessmentDetail) { d.WindowStartKm, d.WindowEndKm = 15000, 25000 },
			wantErr: "before battery BATT_1 was installed",
		},
		"log after removal": {
			battery: swapped,
			vin:     "VIN_A",
			detail:  func(d *SohAssessmentDetail) { d.WindowStartKm, d.WindowEndKm = 1000, 6000 },
			wantErr: "after battery BATT_1 was removed",
		},
		"older than latest on same vehicle": {
			battery: func() *Battery {
				b := inUseBattery()
				prev := validDetail()
				prev.DataSha256 = strings.Repeat("a", 64)
				prev.WindowEndKm = 9000
				b.MaintenanceEvents = []MaintenanceEvent{{EventID: "MEVT_1", VIN: "VIN_A", SohAssessment: prev}}
				return b
			},
			wantErr: "before the latest assessment",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			b := inUseBattery()
			if tc.battery != nil {
				b = tc.battery()
			}
			d := validDetail()
			if tc.detail != nil {
				tc.detail(d)
			}
			_, err := validateSohAssessment(b, d, tc.vin)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("want error containing %q, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestValidateSohAssessmentAcrossInstallations(t *testing.T) {
	b := inUseBattery()
	b.Installations = []Installation{
		{VIN: "VIN_A", StartKm: 0, EndKm: kmPtr(5000), EndReason: endReasonSwap},
		{VIN: "VIN_B", StartKm: 20000, Reason: installReasonSwap},
	}
	prev := validDetail()
	prev.DataSha256 = strings.Repeat("b", 64)
	prev.WindowEndKm = 30000
	b.MaintenanceEvents = []MaintenanceEvent{{EventID: "MEVT_1", VIN: "VIN_B", SohAssessment: prev}}

	// Odometers are per vehicle, so an old log from VIN_A is still acceptable.
	inst, err := validateSohAssessment(b, validDetail(), "VIN_A")
	if err != nil || inst.VIN != "VIN_A" {
		t.Fatalf("log from previous vehicle rejected: %v", err)
	}

	eol := inUseBattery()
	eol.CurrentStatus = statusEndOfLife
	eol.Installations[0].EndKm, eol.Installations[0].EndReason = kmPtr(2000), endReasonScrap
	if _, err := validateSohAssessment(eol, validDetail(), ""); err != nil {
		t.Fatalf("end-of-life assessment rejected: %v", err)
	}
}
