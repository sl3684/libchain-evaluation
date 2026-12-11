package main

import "fmt"

// Error codes. Every error returned by the chaincode starts with "<CODE>: " so that
// the gateway and the test scripts can classify a rejection without parsing prose.
const (
	// REA checks: enforced in C3, bypassed in C2.
	CodeREAState   = "REA_STATE"   // the battery is not in the state the event requires (E1)
	CodeREAPathway = "REA_PATHWAY" // the event conflicts with the battery's end-of-life pathway (E2)
	CodeREARole    = "REA_ROLE"    // the submitter's role may not submit this event type (E3)

	// Basic validation: enforced in every configuration.
	CodeBadRequest    = "BAD_REQUEST"
	CodeNotFound      = "NOT_FOUND"
	CodeDuplicate     = "DUPLICATE"
	CodeConfigMissing = "CONFIG_MISSING"
)

// CodedError is an error with a machine-readable code.
type CodedError struct {
	Code    string
	Message string
}

func (e *CodedError) Error() string { return e.Code + ": " + e.Message }

func coded(code, format string, args ...any) *CodedError {
	return &CodedError{Code: code, Message: fmt.Sprintf(format, args...)}
}

// requiredStatus is the state a battery must be in before each event (the Resource side of REA).
// Registration creates the battery and therefore has no prior state.
var requiredStatus = map[string]string{
	EventVehicleBinding: StatusRegistered,
	EventMaintenance:    StatusInService,
	EventEolAssessment:  StatusInService,
	EventRecyclingClaim: StatusAssessedForRecycling,
}

// allowedRole is the agent role that may submit each event type (the Agent side of REA).
var allowedRole = map[string]string{
	EventRegistration:   RoleBatteryManufacturer,
	EventVehicleBinding: RoleEVManufacturer,
	EventMaintenance:    RoleMaintainer,
	EventEolAssessment:  RoleRecycler,
	EventRecyclingClaim: RoleRecycler,
}

// validateREA is the single entry point for all REA checks. Every write transaction calls it
// once, after basic validation and before changing the ledger. With the checks disabled (C2)
// it accepts everything; with them enabled (C3) it runs the pathway, state and role checks in
// that order and returns the first violation. battery is nil for a registration.
func validateREA(cfg Config, event string, battery *Battery, submitter Submitter) error {
	if !cfg.REAEnabled {
		return nil
	}
	if err := checkPathway(event, battery); err != nil {
		return err
	}
	if err := checkState(event, battery); err != nil {
		return err
	}
	return checkRole(event, submitter)
}

// checkPathway enforces one end-of-life pathway per battery: nothing follows a recycling claim,
// a battery is assessed only once, and a battery assessed for second life cannot be claimed
// for recycling.
func checkPathway(event string, battery *Battery) error {
	if battery == nil {
		return nil
	}
	assessed := battery.Status == StatusAssessedForRecycling || battery.Status == StatusAssessedForSecondLife
	switch {
	case battery.Status == StatusRecycled:
		return coded(CodeREAPathway, "battery %s is already recycled; no further events are accepted", battery.BatteryID)
	case event == EventEolAssessment && assessed:
		return coded(CodeREAPathway, "battery %s already has an end-of-life assessment (%s)", battery.BatteryID, battery.Status)
	case event == EventRecyclingClaim && battery.Status == StatusAssessedForSecondLife:
		return coded(CodeREAPathway, "battery %s was assessed for second life and cannot be claimed for recycling", battery.BatteryID)
	}
	return nil
}

// checkState enforces the order of lifecycle events.
func checkState(event string, battery *Battery) error {
	want, ok := requiredStatus[event]
	if !ok || battery == nil {
		return nil
	}
	if battery.Status != want {
		return coded(CodeREAState, "%s requires battery %s to be %s, but it is %s", event, battery.BatteryID, want, battery.Status)
	}
	return nil
}

// checkRole enforces that the submitter's certificate role matches the event type.
func checkRole(event string, submitter Submitter) error {
	want := allowedRole[event]
	if submitter.Role != want {
		role := submitter.Role
		if role == "" {
			role = "(none)"
		}
		return coded(CodeREARole, "%s must be submitted by role %s, but the submitter's role is %s", event, want, role)
	}
	return nil
}

// statusAfter is the state a battery moves to once an event is recorded. Maintenance leaves the
// state unchanged. The transition is applied in every configuration, so with the checks disabled
// an out-of-order event still moves the battery (for example straight to RECYCLED).
func statusAfter(event, current, outcome string) string {
	switch event {
	case EventRegistration:
		return StatusRegistered
	case EventVehicleBinding:
		return StatusInService
	case EventEolAssessment:
		if outcome == OutcomeSecondLife {
			return StatusAssessedForSecondLife
		}
		return StatusAssessedForRecycling
	case EventRecyclingClaim:
		return StatusRecycled
	}
	return current
}

// hasRecord reports whether any record of the battery already uses recordID.
func hasRecord(b *Battery, recordID string) bool {
	if b.Registration.RecordID == recordID {
		return true
	}
	for _, r := range b.VehicleBindings {
		if r.RecordID == recordID {
			return true
		}
	}
	for _, r := range b.Maintenance {
		if r.RecordID == recordID {
			return true
		}
	}
	for _, r := range b.EolAssessments {
		if r.RecordID == recordID {
			return true
		}
	}
	for _, r := range b.RecyclingClaims {
		if r.RecordID == recordID {
			return true
		}
	}
	return false
}
