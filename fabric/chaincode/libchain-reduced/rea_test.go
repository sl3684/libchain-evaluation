package main

import (
	"errors"
	"testing"
)

var (
	on  = Config{REAEnabled: true}
	off = Config{REAEnabled: false}
)

func battery(status string) *Battery { return &Battery{BatteryID: "B1", Status: status} }
func as(role string) Submitter       { return Submitter{Name: "tester", MSPID: "LibchainDevMSP", Role: role} }

func codeOf(err error) string {
	var ce *CodedError
	if errors.As(err, &ce) {
		return ce.Code
	}
	if err != nil {
		return "UNCODED"
	}
	return ""
}

// The full valid lifecycle is accepted with the checks on and off.
func TestValidSequenceAcceptedInBothConfigurations(t *testing.T) {
	steps := []struct {
		event, role, outcome string
	}{
		{EventRegistration, RoleBatteryManufacturer, ""},
		{EventVehicleBinding, RoleEVManufacturer, ""},
		{EventMaintenance, RoleMaintainer, ""},
		{EventMaintenance, RoleMaintainer, ""},
		{EventEolAssessment, RoleRecycler, OutcomeRecycling},
		{EventRecyclingClaim, RoleRecycler, ""},
	}
	for _, cfg := range []Config{on, off} {
		var b *Battery
		for i, s := range steps {
			if err := validateREA(cfg, s.event, b, as(s.role)); err != nil {
				t.Fatalf("reaEnabled=%v step %d (%s): unexpected rejection: %v", cfg.REAEnabled, i, s.event, err)
			}
			if b == nil {
				b = battery("")
			}
			b.Status = statusAfter(s.event, b.Status, s.outcome)
		}
		if b.Status != StatusRecycled {
			t.Fatalf("reaEnabled=%v: final status %s, want %s", cfg.REAEnabled, b.Status, StatusRecycled)
		}
	}
}

// Each injected error is rejected with the expected code when the checks are on (C2)
// and accepted when they are off (C1).
func TestInjectedErrors(t *testing.T) {
	cases := []struct {
		name   string
		event  string
		status string // "" means the battery does not exist yet
		role   string
		want   string
	}{
		// E1: recycling claim without an end-of-life assessment.
		{"E1 claim while in service", EventRecyclingClaim, StatusInService, RoleRecycler, CodeREAState},
		{"E1 claim before vehicle binding", EventRecyclingClaim, StatusRegistered, RoleRecycler, CodeREAState},
		// E2: conflicting end-of-life pathway.
		{"E2 claim after second-life assessment", EventRecyclingClaim, StatusAssessedForSecondLife, RoleRecycler, CodeREAPathway},
		{"E2 maintenance after recycling claim", EventMaintenance, StatusRecycled, RoleMaintainer, CodeREAPathway},
		{"E2 assessment after recycling claim", EventEolAssessment, StatusRecycled, RoleRecycler, CodeREAPathway},
		{"E2 second recycling claim", EventRecyclingClaim, StatusRecycled, RoleRecycler, CodeREAPathway},
		{"E2 vehicle binding after recycling claim", EventVehicleBinding, StatusRecycled, RoleEVManufacturer, CodeREAPathway},
		{"E2 second assessment", EventEolAssessment, StatusAssessedForRecycling, RoleRecycler, CodeREAPathway},
		// E3: agent role mismatch.
		{"E3 recycler registers a battery", EventRegistration, "", RoleRecycler, CodeREARole},
		{"E3 recycler submits maintenance", EventMaintenance, StatusInService, RoleRecycler, CodeREARole},
		{"E3 maintainer submits assessment", EventEolAssessment, StatusInService, RoleMaintainer, CodeREARole},
		{"E3 identity without a role", EventMaintenance, StatusInService, "", CodeREARole},
		// Other out-of-order events.
		{"maintenance before vehicle binding", EventMaintenance, StatusRegistered, RoleMaintainer, CodeREAState},
		{"assessment before vehicle binding", EventEolAssessment, StatusRegistered, RoleRecycler, CodeREAState},
		{"second vehicle binding", EventVehicleBinding, StatusInService, RoleEVManufacturer, CodeREAState},
		{"maintenance after assessment", EventMaintenance, StatusAssessedForRecycling, RoleMaintainer, CodeREAState},
	}
	for _, c := range cases {
		var b *Battery
		if c.status != "" {
			b = battery(c.status)
		}
		if got := codeOf(validateREA(on, c.event, b, as(c.role))); got != c.want {
			t.Errorf("C2 %s: got %q, want %q", c.name, got, c.want)
		}
		if err := validateREA(off, c.event, b, as(c.role)); err != nil {
			t.Errorf("C1 %s: expected acceptance, got %v", c.name, err)
		}
	}
}

// When one record breaks several rules, the pathway check is reported first, then state, then role.
func TestCheckOrder(t *testing.T) {
	if got := codeOf(validateREA(on, EventMaintenance, battery(StatusRecycled), as(RoleRecycler))); got != CodeREAPathway {
		t.Errorf("pathway should win over role: got %q", got)
	}
	if got := codeOf(validateREA(on, EventRecyclingClaim, battery(StatusInService), as(RoleMaintainer))); got != CodeREAState {
		t.Errorf("state should win over role: got %q", got)
	}
}

func TestStatusAfter(t *testing.T) {
	cases := []struct{ event, current, outcome, want string }{
		{EventRegistration, "", "", StatusRegistered},
		{EventVehicleBinding, StatusRegistered, "", StatusInService},
		{EventMaintenance, StatusInService, "", StatusInService},
		{EventMaintenance, StatusRecycled, "", StatusRecycled},
		{EventEolAssessment, StatusInService, OutcomeRecycling, StatusAssessedForRecycling},
		{EventEolAssessment, StatusInService, OutcomeSecondLife, StatusAssessedForSecondLife},
		{EventRecyclingClaim, StatusAssessedForRecycling, "", StatusRecycled},
		{EventRecyclingClaim, StatusInService, "", StatusRecycled},
	}
	for _, c := range cases {
		if got := statusAfter(c.event, c.current, c.outcome); got != c.want {
			t.Errorf("statusAfter(%s, %s, %s) = %s, want %s", c.event, c.current, c.outcome, got, c.want)
		}
	}
}

func TestHasRecord(t *testing.T) {
	b := &Battery{
		Registration:    Registration{RecordMeta: RecordMeta{RecordID: "r0"}},
		VehicleBindings: []VehicleBinding{{RecordMeta: RecordMeta{RecordID: "r1"}}},
		Maintenance:     []MaintenanceRecord{{RecordMeta: RecordMeta{RecordID: "r2"}}},
		EolAssessments:  []EolAssessment{{RecordMeta: RecordMeta{RecordID: "r3"}}},
		RecyclingClaims: []RecyclingClaim{{RecordMeta: RecordMeta{RecordID: "r4"}}},
	}
	for _, id := range []string{"r0", "r1", "r2", "r3", "r4"} {
		if !hasRecord(b, id) {
			t.Errorf("hasRecord(%s) = false, want true", id)
		}
	}
	if hasRecord(b, "r5") {
		t.Error("hasRecord(r5) = true, want false")
	}
}

func TestParseRecord(t *testing.T) {
	var rec MaintenanceRecord
	if got := codeOf(parseRecord("{not json", &rec, &rec.RecordMeta)); got != CodeBadRequest {
		t.Errorf("invalid JSON: got %q", got)
	}
	if got := codeOf(parseRecord(`{"eventType":"inspection"}`, &rec, &rec.RecordMeta)); got != CodeBadRequest {
		t.Errorf("missing recordId: got %q", got)
	}
	if err := parseRecord(`{"recordId":" m1 ","stateOfHealthPct":91.5}`, &rec, &rec.RecordMeta); err != nil {
		t.Fatalf("valid record rejected: %v", err)
	}
	if rec.RecordID != "m1" || rec.StateOfHealthPct != 91.5 {
		t.Errorf("parsed %+v", rec)
	}
}
