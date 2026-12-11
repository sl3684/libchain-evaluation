package main

// Battery — on-chain aggregate root (matches the Phase 2 EVBattery contract/types.go)
type Battery struct {
	DocType           string `json:"docType"`
	BatteryID         string `json:"batteryId"`
	ExternalCode      string `json:"externalCode"`
	ManufacturerID    string `json:"manufacturerId"`
	CurrentStatus     string `json:"currentStatus"`
	CurrentVehicleVIN string `json:"currentVehicleVin,omitempty"`
	CurrentOwnerID    string `json:"currentOwnerId,omitempty"`
	CurrentOwnerType  string `json:"currentOwnerType,omitempty"`

	Production        BatteryProduction  `json:"production"`
	VehicleProduction *VehicleProduction `json:"vehicleProduction,omitempty"`
	VehicleSales      *VehicleSales      `json:"vehicleSales,omitempty"`

	Installations     []Installation     `json:"installations,omitempty"`
	MaintenanceEvents []MaintenanceEvent `json:"maintenanceEvents,omitempty"`
	SwapEvents        []SwapEvent        `json:"swapEvents,omitempty"`

	ScrapRecords        []ScrapRecord        `json:"scrapRecords,omitempty"`
	RecyclingRecords    []RecyclingRecord    `json:"recyclingRecords,omitempty"`
	SecondLifeRecords   []SecondLifeRecord   `json:"secondLifeRecords,omitempty"`
	RegenerationRecords []RegenerationRecord `json:"regenerationRecords,omitempty"`

	CarbonFootprint *CarbonFootprint `json:"carbonFootprint,omitempty"`
	Circularity     *Circularity     `json:"circularity,omitempty"`
	SupplyChain     *SupplyChain     `json:"supplyChain,omitempty"`

	CreatedAt string `json:"createdAt,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
	CreatedBy string `json:"createdBy,omitempty"`
	UpdatedBy string `json:"updatedBy,omitempty"`
}

type BatteryProduction struct {
	BatteryCode          string  `json:"batteryCode,omitempty"`
	BatchNumber          string  `json:"batchNumber,omitempty"`
	ChemicalSystem       string  `json:"chemicalSystem,omitempty"`
	NominalCapacityAh    float64 `json:"nominalCapacityAh,omitempty"`
	NominalVoltageV      float64 `json:"nominalVoltageV,omitempty"`
	EnergyCapacityKWh    float64 `json:"energyCapacityKWh,omitempty"`
	EnergyDensityWhPerKg float64 `json:"energyDensityWhPerKg,omitempty"`
	EnergyDensityWhPerL  float64 `json:"energyDensityWhPerL,omitempty"`

	ProductionDate     string `json:"productionDate,omitempty"`
	AssemblyDate       string `json:"assemblyDate,omitempty"`
	FactoryCode        string `json:"factoryCode,omitempty"`
	AssemblyLocation   string `json:"assemblyLocation,omitempty"`
	ProductionLineCode string `json:"productionLineCode,omitempty"`

	OperatorIdentifier      string `json:"operatorIdentifier,omitempty"`
	KeyMaterialSupplierCode string `json:"keyMaterialSupplierCode,omitempty"`

	QAStatus        string `json:"qaStatus,omitempty"`
	QAReportID      string `json:"qaReportId,omitempty"`
	QAResultSummary string `json:"qaResultSummary,omitempty"`
}

type VehicleProduction struct {
	VIN               string `json:"vin"`
	EVManufacturerID  string `json:"evManufacturerId,omitempty"`
	VehicleType       string `json:"vehicleType,omitempty"`
	VehicleBrand      string `json:"vehicleBrand,omitempty"`
	VehicleModel      string `json:"vehicleModel,omitempty"`
	VehicleName       string `json:"vehicleName,omitempty"`
	VehicleManuDate   string `json:"vehicleManuDate,omitempty"`
	AssemblyPlantCode string `json:"assemblyPlantCode,omitempty"`
	AssemblyCountry   string `json:"assemblyCountry,omitempty"`
	AssemblyRegion    string `json:"assemblyRegion,omitempty"`
}

type VehicleSales struct {
	VIN                string `json:"vin"`
	SaleDate           string `json:"saleDate,omitempty"`
	SaleRegion         string `json:"saleRegion,omitempty"`
	LicensePlateNumber string `json:"licensePlateNumber,omitempty"`
	DealerName         string `json:"dealerName,omitempty"`
	DealerCode         string `json:"dealerCode,omitempty"`
	FirstOwnerType     string `json:"firstOwnerType,omitempty"`
	FleetName          string `json:"fleetName,omitempty"`
	FleetOrgCode       string `json:"fleetOrgCode,omitempty"`
	IndName            string `json:"indName,omitempty"`
	IndIDNumber        string `json:"indIdNumber,omitempty"`
}

type MaintenanceEvent struct {
	EventID            string               `json:"eventId"`
	VIN                string               `json:"vin,omitempty"`
	BatteryID          string               `json:"batteryId,omitempty"`
	EventDate          string               `json:"eventDate,omitempty"`
	EventType          string               `json:"eventType,omitempty"`
	ServiceCompanyID   string               `json:"serviceCompanyId,omitempty"`
	ServiceCompanyName string               `json:"serviceCompanyName,omitempty"`
	OdometerKm         float64              `json:"odometerKm,omitempty"`
	StateOfHealthPct   float64              `json:"stateOfHealthPct,omitempty"`
	Notes              string               `json:"notes,omitempty"`
	AssessorRole       string               `json:"assessorRole,omitempty"`
	SohAssessment      *SohAssessmentDetail `json:"sohAssessment,omitempty"`
}

// Installation is one period during which a battery was fitted to a vehicle.
// Odometer values are the vehicle's, so they are only comparable within one VIN.
type Installation struct {
	VIN              string   `json:"vin"`
	EVManufacturerID string   `json:"evManufacturerId,omitempty"`
	Reason           string   `json:"reason"`
	StartDate        string   `json:"startDate,omitempty"`
	StartKm          float64  `json:"startKm"`
	EndDate          string   `json:"endDate,omitempty"`
	EndKm            *float64 `json:"endKm,omitempty"`
	EndReason        string   `json:"endReason,omitempty"`
}

// Vehicle is keyed by VIN and links a vehicle to every battery it has carried and to its owners.
type Vehicle struct {
	DocType          string            `json:"docType"`
	VIN              string            `json:"vin"`
	EVManufacturerID string            `json:"evManufacturerId,omitempty"`
	CurrentBatteryID string            `json:"currentBatteryId,omitempty"`
	BatteryIDs       []string          `json:"batteryIds"`
	CurrentOwnerID   string            `json:"currentOwnerId,omitempty"`
	CurrentOwnerType string            `json:"currentOwnerType,omitempty"`
	OwnershipHistory []OwnershipPeriod `json:"ownershipHistory,omitempty"`
	DeregisteredAt   string            `json:"deregisteredAt,omitempty"`
	CreatedAt        string            `json:"createdAt,omitempty"`
	UpdatedAt        string            `json:"updatedAt,omitempty"`
}

type OwnershipPeriod struct {
	OwnerID   string `json:"ownerId"`
	OwnerType string `json:"ownerType,omitempty"`
	Reason    string `json:"reason"`
	FromDate  string `json:"fromDate,omitempty"`
	ToDate    string `json:"toDate,omitempty"`
}

// SohAssessmentDetail records how a model-based SoH estimate was produced so it can be reproduced.
type SohAssessmentDetail struct {
	SohPct          float64  `json:"sohPct"`
	DataSha256      string   `json:"dataSha256"`
	DataBytes       int64    `json:"dataBytes,omitempty"`
	ModelName       string   `json:"modelName"`
	ModelVersion    string   `json:"modelVersion"`
	Protocol        string   `json:"protocol,omitempty"`
	WindowStartKm   float64  `json:"windowStartKm"`
	WindowEndKm     float64  `json:"windowEndKm"`
	WindowStartTime float64  `json:"windowStartTime,omitempty"`
	WindowEndTime   float64  `json:"windowEndTime,omitempty"`
	Warnings        []string `json:"warnings,omitempty"`
}

type SwapEvent struct {
	EventID         string  `json:"eventId"`
	VIN             string  `json:"vin,omitempty"`
	SwapTime        string  `json:"swapTime,omitempty"`
	OldBatteryID    string  `json:"oldBatteryId,omitempty"`
	NewBatteryID    string  `json:"newBatteryId,omitempty"`
	SwapStationID   string  `json:"swapStationId,omitempty"`
	SwapStationName string  `json:"swapStationName,omitempty"`
	OperatorID      string  `json:"operatorId,omitempty"`
	OdometerKm      float64 `json:"odometerKm,omitempty"`
}

type ScrapRecord struct {
	RecordID                    string  `json:"recordId"`
	VIN                         string  `json:"vin,omitempty"`
	BatteryID                   string  `json:"batteryId,omitempty"`
	ScrapDecisionDate           string  `json:"scrapDecisionDate,omitempty"`
	VehicleDeregistrationDate   string  `json:"vehicleDeregistrationDate,omitempty"`
	BatteryRemovalDate          string  `json:"batteryRemovalDate,omitempty"`
	DismantlerCompanyID         string  `json:"dismantlerCompanyId,omitempty"`
	DismantlerCompanyName       string  `json:"dismantlerCompanyName,omitempty"`
	ReceivingBatteryCompanyID   string  `json:"receivingBatteryCompanyId,omitempty"`
	ReceivingBatteryCompanyName string  `json:"receivingBatteryCompanyName,omitempty"`
	OdometerKm                  float64 `json:"odometerKm,omitempty"`
}

type RecyclingRecord struct {
	RecordID                 string  `json:"recordId"`
	BatteryID                string  `json:"batteryId,omitempty"`
	SourceVIN                string  `json:"sourceVin,omitempty"`
	RecyclingCompanyID       string  `json:"recyclingCompanyId,omitempty"`
	RecyclingCompanyName     string  `json:"recyclingCompanyName,omitempty"`
	RecyclingActivityType    string  `json:"recyclingActivityType,omitempty"`
	ProductForm              string  `json:"productForm,omitempty"`
	ChemicalSystem           string  `json:"chemicalSystem,omitempty"`
	ReceivedMassKg           float64 `json:"receivedMassKg,omitempty"`
	ReceivedDate             string  `json:"receivedDate,omitempty"`
	ProcessingDate           string  `json:"processingDate,omitempty"`
	DownstreamEnterpriseID   string  `json:"downstreamEnterpriseId,omitempty"`
	DownstreamEnterpriseName string  `json:"downstreamEnterpriseName,omitempty"`
	ScrapBatteryMassKg       float64 `json:"scrapBatteryMassKg,omitempty"`
	RecyclingRatePct         float64 `json:"recyclingRatePct,omitempty"`
	RecycledMaterialName     string  `json:"recycledMaterialName,omitempty"`
	RecycledMaterialMassKg   float64 `json:"recycledMaterialMassKg,omitempty"`
}

type SecondLifeRecord struct {
	RecordID                   string  `json:"recordId"`
	OriginalBatteryID          string  `json:"originalBatteryId,omitempty"`
	SecondLifeBatteryID        string  `json:"secondLifeBatteryId,omitempty"`
	RepurposingMode            string  `json:"repurposingMode,omitempty"`
	ApplicationDomain          string  `json:"applicationDomain,omitempty"`
	RemanufacturingCompanyID   string  `json:"remanufacturingCompanyId,omitempty"`
	RemanufacturingCompanyName string  `json:"remanufacturingCompanyName,omitempty"`
	SecondLifeUser             string  `json:"secondLifeUser,omitempty"`
	SecondLifeUserType         string  `json:"secondLifeUserType,omitempty"`
	CommissioningDate          string  `json:"commissioningDate,omitempty"`
	DecommissioningDate        string  `json:"decommissioningDate,omitempty"`
	RatedPowerKW               float64 `json:"ratedPowerKw,omitempty"`
	NominalEnergyKWh           float64 `json:"nominalEnergyKWh,omitempty"`
}

type RegenerationRecord struct {
	RecordID               string  `json:"recordId"`
	RegenerationBatchID    string  `json:"regenerationBatchId,omitempty"`
	ProcessorCompanyID     string  `json:"processorCompanyId,omitempty"`
	ProcessorCompanyName   string  `json:"processorCompanyName,omitempty"`
	ScrapBatteryMassKg     float64 `json:"scrapBatteryMassKg,omitempty"`
	RecyclingRatePct       float64 `json:"recyclingRatePct,omitempty"`
	RecycledMaterialName   string  `json:"recycledMaterialName,omitempty"`
	RecycledMaterialMassKg float64 `json:"recycledMaterialMassKg,omitempty"`
	ProcessingStartDate    string  `json:"processingStartDate,omitempty"`
	ProcessingEndDate      string  `json:"processingEndDate,omitempty"`
	RecoveredNickelPct     float64 `json:"recoveredNickelPct,omitempty"`
	RecoveredCobaltPct     float64 `json:"recoveredCobaltPct,omitempty"`
	RecoveredLithiumPct    float64 `json:"recoveredLithiumPct,omitempty"`
}

type CarbonFootprint struct {
	BatteryCarbonFootprintKgPerKWh float64 `json:"batteryCarbonFootprintKgPerKWh,omitempty"`
	AbsoluteCarbonFootprintKg      float64 `json:"absoluteCarbonFootprintKg,omitempty"`
	CarbonFootprintClass           string  `json:"carbonFootprintClass,omitempty"`
	StudyReference                 string  `json:"studyReference,omitempty"`
	ThirdPartyVerifier             string  `json:"thirdPartyVerifier,omitempty"`
	VerificationDate               string  `json:"verificationDate,omitempty"`
	Methodology                    string  `json:"methodology,omitempty"`
	SystemBoundary                 string  `json:"systemBoundary,omitempty"`
	DataQualityRating              string  `json:"dataQualityRating,omitempty"`
}

type Circularity struct {
	RecycledContentPreConsumerPct  float64 `json:"recycledContentPreConsumerPct,omitempty"`
	RecycledContentPostConsumerPct float64 `json:"recycledContentPostConsumerPct,omitempty"`
	RenewableMaterialContentPct    float64 `json:"renewableMaterialContentPct,omitempty"`
	RecyclingRatePct               float64 `json:"recyclingRatePct,omitempty"`
	DismantlingInfoURL             string  `json:"dismantlingInfoUrl,omitempty"`
	SafetyInstructionsURL          string  `json:"safetyInstructionsUrl,omitempty"`
	EndOfLifeGuidanceURL           string  `json:"endOfLifeGuidanceUrl,omitempty"`
}

type SupplyChain struct {
	DueDiligenceReportURL string  `json:"dueDiligenceReportUrl,omitempty"`
	ThirdPartyAssurance   string  `json:"thirdPartyAssurance,omitempty"`
	SupplyChainRiskIndex  float64 `json:"supplyChainRiskIndex,omitempty"`
	AssessmentDate        string  `json:"assessmentDate,omitempty"`
	AssessedBy            string  `json:"assessedBy,omitempty"`
}

type BatteryType struct {
	ID             string  `json:"id"`
	UniversalID    string  `json:"universalId,omitempty"`
	Code           string  `json:"code,omitempty"`
	Description    string  `json:"description,omitempty"`
	Chemistry      string  `json:"chemistry,omitempty"`
	Capacity       float64 `json:"capacity,omitempty"`
	Voltage        float64 `json:"voltage,omitempty"`
	ManufacturerID string  `json:"manufacturerId,omitempty"`
	DocType        string  `json:"docType,omitempty"`
}

type TestResult struct {
	BatteryID string `json:"batteryId"`
	TesterID  string `json:"testerId"`
	Result    string `json:"result"`
	Date      string `json:"date"`
	DocType   string `json:"docType,omitempty"`
}

type BatteryManufacturer struct {
	ID          string `json:"id"`
	ExternalID  string `json:"externalId,omitempty"`
	UniversalID string `json:"universalId,omitempty"`
	CompanyCode string `json:"companyCode,omitempty"`
	Name        string `json:"name,omitempty"`
	Brand       string `json:"brand,omitempty"`
	Type        string `json:"type,omitempty"`
	DocType     string `json:"docType,omitempty"`
	CreatedAt   string `json:"createdAt,omitempty"`
	UpdatedAt   string `json:"updatedAt,omitempty"`
}

type EVManufacturer struct {
	ID          string `json:"id"`
	ExternalID  string `json:"externalId,omitempty"`
	UniversalID string `json:"universalId,omitempty"`
	CompanyCode string `json:"companyCode,omitempty"`
	Name        string `json:"name,omitempty"`
	Brand       string `json:"brand,omitempty"`
	Type        string `json:"type,omitempty"`
	DocType     string `json:"docType,omitempty"`
	CreatedAt   string `json:"createdAt,omitempty"`
	UpdatedAt   string `json:"updatedAt,omitempty"`
}

type Recycler struct {
	ID           string `json:"id"`
	ExternalID   string `json:"externalId,omitempty"`
	UniversalID  string `json:"universalId,omitempty"`
	CompanyCode  string `json:"companyCode,omitempty"`
	Name         string `json:"name,omitempty"`
	RecyclerRole string `json:"recyclerRole,omitempty"`
	Location     string `json:"location,omitempty"`
	DocType      string `json:"docType,omitempty"`
	CreatedAt    string `json:"createdAt,omitempty"`
	UpdatedAt    string `json:"updatedAt,omitempty"`
}

type EVOwner struct {
	ID          string `json:"id"`
	ExternalID  string `json:"externalId,omitempty"`
	UniversalID string `json:"universalId,omitempty"`
	CompanyCode string `json:"companyCode,omitempty"`
	Name        string `json:"name,omitempty"`
	Address     string `json:"address,omitempty"`
	Type        string `json:"type,omitempty"`
	DocType     string `json:"docType,omitempty"`
	CreatedAt   string `json:"createdAt,omitempty"`
	UpdatedAt   string `json:"updatedAt,omitempty"`
}
