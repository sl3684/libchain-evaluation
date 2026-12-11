package main

import (
	"strings"
	"testing"
)

func TestInstallationsOfDerivesLegacyHistory(t *testing.T) {
	b := &Battery{
		BatteryID:         "BATT_1",
		VehicleProduction: &VehicleProduction{VIN: "VIN_A", EVManufacturerID: "EVMANU_1", VehicleManuDate: "2026-05-11"},
	}
	got := installationsOf(b)
	if len(got) != 1 || got[0].VIN != "VIN_A" || got[0].EVManufacturerID != "EVMANU_1" || !isOpen(&got[0]) {
		t.Fatalf("unexpected derived history: %+v", got)
	}

	b.ScrapRecords = []ScrapRecord{{BatteryRemovalDate: "2026-11-02"}}
	got = installationsOf(b)
	if isOpen(&got[0]) || got[0].EndReason != endReasonScrap || got[0].EndDate != "2026-11-02" || got[0].EndKm != nil {
		t.Fatalf("scrapped legacy battery should have a closed installation with unknown km: %+v", got[0])
	}

	if len(installationsOf(&Battery{})) != 0 {
		t.Fatal("battery never fitted should have no installations")
	}
}

func TestCloseInstallation(t *testing.T) {
	newBattery := func() *Battery {
		b := inUseBattery()
		b.Installations[0].StartKm = 1000
		return b
	}

	b := newBattery()
	if err := closeInstallation(b, "VIN_A", "2026-07-01", endReasonSwap, 4000); err != nil {
		t.Fatal(err)
	}
	inst := b.Installations[0]
	if isOpen(&inst) || *inst.EndKm != 4000 || inst.EndReason != endReasonSwap || b.CurrentVehicleVIN != "" {
		t.Fatalf("installation not closed: %+v, vin %q", inst, b.CurrentVehicleVIN)
	}
	if openInstallation(b) != nil {
		t.Fatal("battery should no longer be installed")
	}

	cases := map[string]struct {
		vin     string
		km      float64
		prep    func(b *Battery)
		wantErr string
	}{
		"wrong vehicle":   {vin: "VIN_B", km: 4000, wantErr: "not currently installed in vehicle VIN_B"},
		"below start":     {vin: "VIN_A", km: 500, wantErr: "below the 1000 km recorded when"},
		"already removed": {vin: "VIN_A", km: 4000, prep: func(b *Battery) { b.Installations[0].EndReason = endReasonSwap }, wantErr: "not currently installed"},
		"below recorded": {
			vin: "VIN_A", km: 3000,
			prep: func(b *Battery) {
				b.MaintenanceEvents = []MaintenanceEvent{{VIN: "VIN_A", OdometerKm: 3500}}
			},
			wantErr: "below the 3500 km already recorded",
		},
		"below legacy record without VIN": {
			vin: "VIN_A", km: 3000,
			prep: func(b *Battery) {
				b.MaintenanceEvents = []MaintenanceEvent{{SohAssessment: &SohAssessmentDetail{WindowEndKm: 3600}}}
			},
			wantErr: "below the 3600 km already recorded",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			b := newBattery()
			if tc.prep != nil {
				tc.prep(b)
			}
			err := closeInstallation(b, tc.vin, "2026-07-01", endReasonSwap, tc.km)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("want error containing %q, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestEventVIN(t *testing.T) {
	b := inUseBattery()
	if got := eventVIN(b, ""); got != "VIN_A" {
		t.Fatalf("legacy event on single-vehicle battery: got %q", got)
	}
	if got := eventVIN(b, "VIN_X"); got != "VIN_X" {
		t.Fatalf("explicit VIN should win: got %q", got)
	}
	b.Installations = append(b.Installations, Installation{VIN: "VIN_B"})
	if got := eventVIN(b, ""); got != "" {
		t.Fatalf("legacy event on multi-vehicle battery should stay unattributed: got %q", got)
	}
}

func TestVehicleOwnershipHistory(t *testing.T) {
	v := &Vehicle{VIN: "VIN_A"}
	v.setOwner("OWNER_1", "INDIVIDUAL", ownershipReasonSale, "2026-05-12")
	v.setOwner("OWNER_2", "INDIVIDUAL", ownershipReasonTransfer, "2027-01-01")
	if v.CurrentOwnerID != "OWNER_2" || len(v.OwnershipHistory) != 2 {
		t.Fatalf("unexpected owner state: %+v", v)
	}
	if v.OwnershipHistory[0].ToDate != "2027-01-01" || v.OwnershipHistory[1].ToDate != "" {
		t.Fatalf("previous ownership not closed: %+v", v.OwnershipHistory)
	}

	v.fitBattery("BATT_1")
	v.fitBattery("BATT_2")
	v.fitBattery("BATT_1")
	if v.CurrentBatteryID != "BATT_1" || len(v.BatteryIDs) != 2 {
		t.Fatalf("unexpected battery list: %+v", v)
	}
}
