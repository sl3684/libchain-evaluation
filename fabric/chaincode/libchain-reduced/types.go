package main

// Reduced prototype for the ablation study (manuscript Section 6.4).
// It covers five record types: battery registration, vehicle binding, maintenance,
// end-of-life assessment and recycling claim. Configurations C1 and C2 deploy this
// same chaincode; they differ only in whether the REA checks in rea.go are enforced.

// Lifecycle states of a battery.
const (
	StatusRegistered            = "REGISTERED"
	StatusInService             = "IN_SERVICE"
	StatusAssessedForRecycling  = "ASSESSED_FOR_RECYCLING"
	StatusAssessedForSecondLife = "ASSESSED_FOR_SECOND_LIFE"
	StatusRecycled              = "RECYCLED"
)

// Event types, one per write transaction.
const (
	EventRegistration   = "REGISTRATION"
	EventVehicleBinding = "VEHICLE_BINDING"
	EventMaintenance    = "MAINTENANCE"
	EventEolAssessment  = "EOL_ASSESSMENT"
	EventRecyclingClaim = "RECYCLING_CLAIM"
)

// Outcomes of an end-of-life assessment.
const (
	OutcomeRecycling  = "RECYCLING"
	OutcomeSecondLife = "SECOND_LIFE"
)

// Agent roles, carried in the "role" attribute of the submitter's certificate.
const (
	RoleBatteryManufacturer = "battery-manufacturer"
	RoleEVManufacturer      = "ev-manufacturer"
	RoleMaintainer          = "maintainer"
	RoleRecycler            = "recycler"
)

// RecordMeta is common to every record. RecordID and EventDate come from the client;
// the remaining fields are set by the chaincode and cannot be supplied by the caller.
type RecordMeta struct {
	RecordID      string `json:"recordId"`
	EventDate     string `json:"eventDate,omitempty"`
	SubmittedBy   string `json:"submittedBy"`
	SubmitterMSP  string `json:"submitterMsp"`
	SubmitterRole string `json:"submitterRole"`
	TxID          string `json:"txId"`
	TxTimestamp   string `json:"txTimestamp"`
}

type Registration struct {
	RecordMeta
	ManufacturerID    string  `json:"manufacturerId,omitempty"`
	BatchNumber       string  `json:"batchNumber,omitempty"`
	ChemicalSystem    string  `json:"chemicalSystem,omitempty"`
	NominalCapacityAh float64 `json:"nominalCapacityAh,omitempty"`
	NominalVoltageV   float64 `json:"nominalVoltageV,omitempty"`
}

type VehicleBinding struct {
	RecordMeta
	VIN              string `json:"vin"`
	EVManufacturerID string `json:"evManufacturerId,omitempty"`
}

type MaintenanceRecord struct {
	RecordMeta
	EventType        string  `json:"eventType,omitempty"`
	ServiceCompanyID string  `json:"serviceCompanyId,omitempty"`
	OdometerKm       float64 `json:"odometerKm,omitempty"`
	StateOfHealthPct float64 `json:"stateOfHealthPct,omitempty"`
	Notes            string  `json:"notes,omitempty"`
}

type EolAssessment struct {
	RecordMeta
	AssessorCompanyID string  `json:"assessorCompanyId,omitempty"`
	StateOfHealthPct  float64 `json:"stateOfHealthPct,omitempty"`
	Outcome           string  `json:"outcome"`
	ReportSha256      string  `json:"reportSha256,omitempty"`
	Notes             string  `json:"notes,omitempty"`
}

type RecyclingClaim struct {
	RecordMeta
	RecyclingCompanyID    string `json:"recyclingCompanyId,omitempty"`
	RecyclingActivityType string `json:"recyclingActivityType,omitempty"`
	Notes                 string `json:"notes,omitempty"`
}

// Battery is the single ledger document per battery; every record is embedded in it.
// Records are kept in arrays so that nothing is overwritten when the REA checks are off.
type Battery struct {
	DocType         string              `json:"docType"`
	BatteryID       string              `json:"batteryId"`
	Status          string              `json:"status"`
	Registration    Registration        `json:"registration"`
	VehicleBindings []VehicleBinding    `json:"vehicleBindings"`
	Maintenance     []MaintenanceRecord `json:"maintenance"`
	EolAssessments  []EolAssessment     `json:"eolAssessments"`
	RecyclingClaims []RecyclingClaim    `json:"recyclingClaims"`
	CreatedAt       string              `json:"createdAt"`
	UpdatedAt       string              `json:"updatedAt"`
}

// Submitter is the identity of the transaction submitter, read from its certificate.
type Submitter struct {
	Name  string
	MSPID string
	Role  string
}

// Config is written once when the chaincode is initialised and cannot be changed afterwards.
type Config struct {
	REAEnabled    bool   `json:"reaEnabled"`
	InitialisedAt string `json:"initialisedAt"`
	InitialisedBy string `json:"initialisedBy"`
}
