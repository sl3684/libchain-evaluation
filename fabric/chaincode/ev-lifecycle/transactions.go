package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

func (s *SmartContract) RegisterBatteryManufacturer(ctx contractapi.TransactionContextInterface, externalID, universalID, companyCode, name, brand string) (string, error) {
	id, err := newID(ctx, prefixBatteryManufacturer)
	if err != nil {
		return "", err
	}
	now := txRFC3339(ctx)
	asset := BatteryManufacturer{
		ID: id, ExternalID: externalID, UniversalID: universalID, CompanyCode: companyCode,
		Name: name, Brand: brand, Type: "BATTERY_MANUFACTURER", DocType: "BatteryManufacturer",
		CreatedAt: now, UpdatedAt: now,
	}
	return id, putJSON(ctx, id, asset)
}

func (s *SmartContract) RegisterEVManufacturer(ctx contractapi.TransactionContextInterface, externalID, universalID, companyCode, name, brand string) (string, error) {
	id, err := newID(ctx, prefixEVManufacturer)
	if err != nil {
		return "", err
	}
	now := txRFC3339(ctx)
	asset := EVManufacturer{
		ID: id, ExternalID: externalID, UniversalID: universalID, CompanyCode: companyCode,
		Name: name, Brand: brand, Type: "EV_MANUFACTURER", DocType: "EVManufacturer",
		CreatedAt: now, UpdatedAt: now,
	}
	return id, putJSON(ctx, id, asset)
}

func (s *SmartContract) RegisterRecycler(ctx contractapi.TransactionContextInterface, externalID, universalID, companyCode, name, location string) (string, error) {
	id, err := newID(ctx, prefixRecycler)
	if err != nil {
		return "", err
	}
	now := txRFC3339(ctx)
	asset := Recycler{
		ID: id, ExternalID: externalID, UniversalID: universalID, CompanyCode: companyCode,
		Name: name, Location: location, RecyclerRole: "LICENSED", DocType: "Recycler",
		CreatedAt: now, UpdatedAt: now,
	}
	return id, putJSON(ctx, id, asset)
}

func (s *SmartContract) RegisterEVOwner(ctx contractapi.TransactionContextInterface, externalID, universalID, companyCode, name, address string) (string, error) {
	id, err := newID(ctx, prefixOwner)
	if err != nil {
		return "", err
	}
	now := txRFC3339(ctx)
	asset := EVOwner{
		ID: id, ExternalID: externalID, UniversalID: universalID, CompanyCode: companyCode,
		Name: name, Address: address, Type: "OWNER", DocType: "EVOwner",
		CreatedAt: now, UpdatedAt: now,
	}
	return id, putJSON(ctx, id, asset)
}

func (s *SmartContract) RegisterBatteryType(ctx contractapi.TransactionContextInterface, universalID, code, description, chemistry, capacityValue, voltageValue, manufacturerID string) (string, error) {
	if ok, err := exists(ctx, manufacturerID); err != nil || !ok {
		return "", fmt.Errorf("battery manufacturer %s does not exist", manufacturerID)
	}
	if strings.TrimSpace(code) == "" {
		return "", fmt.Errorf("code is required")
	}
	if strings.TrimSpace(universalID) == "" {
		universalID = code
	}
	if strings.TrimSpace(description) == "" {
		description = code
	}
	capacity, err := parseFloat(capacityValue, "capacity")
	if err != nil {
		return "", err
	}
	voltage, err := parseFloat(voltageValue, "voltage")
	if err != nil {
		return "", err
	}
	id, err := newID(ctx, prefixBatteryType)
	if err != nil {
		return "", err
	}
	asset := BatteryType{ID: id, UniversalID: universalID, Code: code, Description: description, Chemistry: chemistry, Capacity: capacity, Voltage: voltage, ManufacturerID: manufacturerID, DocType: "BatteryType"}
	if err := putJSON(ctx, id, asset); err != nil {
		return "", err
	}
	return id, addToIndex(ctx, "IDX_MANUFACTURER_"+manufacturerID+"_BATTERY_TYPES", id)
}

func (s *SmartContract) RegisterEVType(ctx contractapi.TransactionContextInterface, universalID, code, description, model, year, manufacturerID string) (string, error) {
	if ok, err := exists(ctx, manufacturerID); err != nil || !ok {
		return "", fmt.Errorf("EV manufacturer %s does not exist", manufacturerID)
	}
	if strings.TrimSpace(code) == "" {
		return "", fmt.Errorf("code is required")
	}
	if strings.TrimSpace(universalID) == "" {
		universalID = code
	}
	if strings.TrimSpace(description) == "" {
		description = code
	}
	id, err := newID(ctx, prefixEVType)
	if err != nil {
		return "", err
	}
	asset := EVType{ID: id, UniversalID: universalID, Code: code, Description: description, Model: model, Year: year, ManufacturerID: manufacturerID, DocType: "EVType"}
	if err := putJSON(ctx, id, asset); err != nil {
		return "", err
	}
	return id, addToIndex(ctx, "IDX_MANUFACTURER_"+manufacturerID+"_EV_TYPES", id)
}

func (s *SmartContract) ManufactureBattery(ctx contractapi.TransactionContextInterface, externalID, universalID, batteryTypeID, manufacturerID, createdAt string) (string, error) {
	if strings.HasPrefix(strings.ToUpper(strings.TrimSpace(batteryTypeID)), "BATT_") {
		return "", fmt.Errorf(
			"batteryTypeId %q looks like a pack id (BATT_…); use a battery type id (BTYPE_…) from RegisterBatteryType",
			batteryTypeID,
		)
	}
	batteryType, err := getJSON[BatteryType](ctx, batteryTypeID)
	if err != nil {
		return "", fmt.Errorf("battery type %q not found on ledger (register BTYPE_… first): %v", batteryTypeID, err)
	}
	if ok, err := exists(ctx, manufacturerID); err != nil || !ok {
		return "", fmt.Errorf("battery manufacturer %s does not exist", manufacturerID)
	}
	id, err := newID(ctx, prefixBattery)
	if err != nil {
		return "", err
	}
	_ = universalID // parameter kept for API compatibility; the business key is externalCode / production.batchNumber
	if strings.TrimSpace(createdAt) == "" {
		createdAt = txRFC3339(ctx)
	}
	energyKWh := batteryType.Capacity * batteryType.Voltage / 1000
	if energyKWh <= 0 && batteryType.Capacity > 0 {
		energyKWh = batteryType.Capacity
	}
	asset := Battery{
		DocType:        "Battery",
		BatteryID:      id,
		ExternalCode:   externalID,
		ManufacturerID: manufacturerID,
		CurrentStatus:  statusManufactured,
		Production: BatteryProduction{
			BatteryCode:       externalID,
			BatchNumber:       batteryTypeID,
			ChemicalSystem:    batteryType.Chemistry,
			NominalCapacityAh: batteryType.Capacity,
			NominalVoltageV:   batteryType.Voltage,
			EnergyCapacityKWh: energyKWh,
			ProductionDate:    createdAt,
			QAStatus:          "PENDING",
		},
		CreatedAt: createdAt,
		UpdatedAt: createdAt,
		CreatedBy: manufacturerID,
		UpdatedBy: manufacturerID,
	}
	if err := putJSON(ctx, id, asset); err != nil {
		return "", err
	}
	return id, addBatteryToManufacturerIndex(ctx, manufacturerID, id)
}

func (s *SmartContract) TestBattery(ctx contractapi.TransactionContextInterface, batteryID, testerID, result, date string) (string, error) {
	battery, err := getJSON[Battery](ctx, batteryID)
	if err != nil {
		return "", err
	}
	if err := requireManufacturedPreVehicle(battery); err != nil {
		return "", err
	}
	id, err := newID(ctx, prefixTest)
	if err != nil {
		return "", err
	}
	asset := TestResult{BatteryID: batteryID, TesterID: testerID, Result: result, Date: date, DocType: "TestResult"}
	return id, putJSON(ctx, id, asset)
}

func (s *SmartContract) RecycleBattery(ctx contractapi.TransactionContextInterface, batteryID, recyclerID, updatedAt string) error {
	battery, err := getJSON[Battery](ctx, batteryID)
	if err != nil {
		return err
	}
	if err := forbidIfRecycledOrSecondLife(battery); err != nil {
		return err
	}
	if err := forbidSecondLifeBranch(battery); err != nil {
		return err
	}
	if err := requireScrapBeforeEoLProcessing(battery); err != nil {
		return err
	}
	if ok, err := exists(ctx, recyclerID); err != nil || !ok {
		return fmt.Errorf("recycler %s does not exist", recyclerID)
	}
	battery.CurrentStatus = statusRecycled
	battery.UpdatedAt = updatedAt
	battery.UpdatedBy = recyclerID
	return putJSON(ctx, batteryID, battery)
}

func (s *SmartContract) CreateEV(ctx contractapi.TransactionContextInterface, batteryID, externalID, universalID, manufacturerID, createdAt string) (string, error) {
	battery, err := getJSON[Battery](ctx, batteryID)
	if err != nil {
		return "", err
	}
	if err := requireManufacturedPreVehicle(battery); err != nil {
		return "", err
	}
	if ok, err := exists(ctx, manufacturerID); err != nil || !ok {
		return "", fmt.Errorf("EV manufacturer %s does not exist", manufacturerID)
	}
	id, err := newID(ctx, prefixEV)
	if err != nil {
		return "", err
	}
	ev := EV{ID: id, ExternalID: externalID, UniversalID: universalID, ManufacturerID: manufacturerID, BatteryID: batteryID, OwnerID: "", Status: "Created", CreatedAt: createdAt, UpdatedAt: createdAt, DocType: "EV"}
	if err := putJSON(ctx, id, ev); err != nil {
		return "", err
	}
	battery.CurrentStatus = statusInVehicle
	battery.UpdatedAt = createdAt
	battery.UpdatedBy = manufacturerID
	if err := s.putBattery(ctx, battery); err != nil {
		return "", err
	}
	return id, addToIndex(ctx, "IDX_MANUFACTURER_"+manufacturerID+"_EVS", id)
}

func (s *SmartContract) BindBatteryToEV(ctx contractapi.TransactionContextInterface, batteryID, evExternalID, evUniversalID, evTypeID, evManufacturerID, createdAt string) (string, error) {
	evType, err := getJSON[EVType](ctx, evTypeID)
	if err != nil {
		return "", err
	}
	id, err := s.CreateEV(ctx, batteryID, evExternalID, evUniversalID, evManufacturerID, createdAt)
	if err != nil {
		return "", err
	}
	ev, err := getJSON[EV](ctx, id)
	if err != nil {
		return "", err
	}
	ev.TypeID = evType.ID
	return id, putJSON(ctx, id, ev)
}

func (s *SmartContract) TransferEVToOwner(ctx contractapi.TransactionContextInterface, evID, newOwnerID, updatedAt string) error {
	ev, err := getJSON[EV](ctx, evID)
	if err != nil {
		return err
	}
	if ok, err := exists(ctx, newOwnerID); err != nil || !ok {
		return fmt.Errorf("EV owner %s does not exist", newOwnerID)
	}
	if ev.OwnerID != "" {
		return fmt.Errorf("EV %s is already owned by %s", evID, ev.OwnerID)
	}
	ev.OwnerID = newOwnerID
	ev.Status = "Sold"
	ev.UpdatedAt = updatedAt
	if err := putJSON(ctx, evID, ev); err != nil {
		return err
	}
	_ = removeFromIndex(ctx, "IDX_MANUFACTURER_"+ev.ManufacturerID+"_EVS", evID)
	return addToIndex(ctx, "IDX_OWNER_"+newOwnerID+"_EVS", evID)
}

func (s *SmartContract) getBattery(ctx contractapi.TransactionContextInterface, batteryID string) (*Battery, error) {
	return getJSON[Battery](ctx, batteryID)
}

func (s *SmartContract) putBattery(ctx contractapi.TransactionContextInterface, battery *Battery) error {
	if battery == nil || battery.BatteryID == "" {
		return fmt.Errorf("invalid battery object")
	}
	return putJSON(ctx, battery.BatteryID, battery)
}

func (s *SmartContract) RecordVehicleProduction(ctx contractapi.TransactionContextInterface, batteryID, vin, evManufacturerID, vehicleType, vehicleBrand, vehicleModel, vehicleName, vehicleManuDate, assemblyPlantCode, assemblyCountry, assemblyRegion, updatedBy, updatedAt string) error {
	battery, err := s.getBattery(ctx, batteryID)
	if err != nil {
		return err
	}
	if err := requireManufacturedPreVehicle(battery); err != nil {
		return err
	}
	if battery.VehicleProduction != nil {
		return fmt.Errorf("vehicle production already recorded for battery %s", batteryID)
	}
	if strings.TrimSpace(vin) == "" {
		return fmt.Errorf("vin is required")
	}
	vehicle, err := loadOrNewVehicle(ctx, vin, evManufacturerID, updatedAt)
	if err != nil {
		return err
	}
	if vehicle.CurrentBatteryID != "" {
		return fmt.Errorf("vehicle %s already has battery %s installed", vin, vehicle.CurrentBatteryID)
	}
	vehicle.fitBattery(batteryID)
	if err := putVehicle(ctx, vehicle, updatedAt); err != nil {
		return err
	}
	battery.Installations = append(battery.Installations, Installation{
		VIN:              vin,
		EVManufacturerID: evManufacturerID,
		Reason:           installReasonProduction,
		StartDate:        firstNonEmpty(vehicleManuDate, updatedAt),
	})
	battery.VehicleProduction = &VehicleProduction{
		VIN:               vin,
		EVManufacturerID:  evManufacturerID,
		VehicleType:       vehicleType,
		VehicleBrand:      vehicleBrand,
		VehicleModel:      vehicleModel,
		VehicleName:       vehicleName,
		VehicleManuDate:   vehicleManuDate,
		AssemblyPlantCode: assemblyPlantCode,
		AssemblyCountry:   assemblyCountry,
		AssemblyRegion:    assemblyRegion,
	}
	battery.CurrentVehicleVIN = vin
	battery.CurrentStatus = statusInVehicle
	battery.UpdatedAt = updatedAt
	battery.UpdatedBy = updatedBy
	return s.putBattery(ctx, battery)
}

func (s *SmartContract) RecordVehicleSales(ctx contractapi.TransactionContextInterface, batteryID, vin, saleDate, saleRegion, licensePlateNumber, dealerName, dealerCode, firstOwnerType, fleetName, fleetOrgCode, indName, indIDNumber, updatedBy, updatedAt string) error {
	battery, err := s.getBattery(ctx, batteryID)
	if err != nil {
		return err
	}
	if err := requireInVehicleForSales(battery); err != nil {
		return err
	}
	if battery.VehicleSales != nil {
		return fmt.Errorf("vehicle sales already recorded for battery %s", batteryID)
	}
	if battery.CurrentVehicleVIN != "" && vin != battery.CurrentVehicleVIN {
		return fmt.Errorf("battery %s is installed in vehicle %s, not %s", batteryID, battery.CurrentVehicleVIN, vin)
	}
	materializeInstallations(battery)
	ownerID := indIDNumber
	if firstOwnerType == "ENTERPRISE" {
		ownerID = fleetOrgCode
	}
	evManufacturerID := ""
	if battery.VehicleProduction != nil {
		evManufacturerID = battery.VehicleProduction.EVManufacturerID
	}
	vehicle, err := loadOrNewVehicle(ctx, vin, evManufacturerID, updatedAt)
	if err != nil {
		return err
	}
	vehicle.fitBattery(batteryID)
	vehicle.setOwner(ownerID, firstOwnerType, ownershipReasonSale, saleDate)
	if err := putVehicle(ctx, vehicle, updatedAt); err != nil {
		return err
	}
	battery.VehicleSales = &VehicleSales{
		VIN:                vin,
		SaleDate:           saleDate,
		SaleRegion:         saleRegion,
		LicensePlateNumber: licensePlateNumber,
		DealerName:         dealerName,
		DealerCode:         dealerCode,
		FirstOwnerType:     firstOwnerType,
		FleetName:          fleetName,
		FleetOrgCode:       fleetOrgCode,
		IndName:            indName,
		IndIDNumber:        indIDNumber,
	}
	battery.CurrentVehicleVIN = vin
	battery.CurrentOwnerType = firstOwnerType
	battery.CurrentOwnerID = ownerID
	battery.CurrentStatus = statusInUse
	battery.UpdatedAt = updatedAt
	battery.UpdatedBy = updatedBy
	return s.putBattery(ctx, battery)
}

func (s *SmartContract) AddMaintenanceEvent(ctx contractapi.TransactionContextInterface, batteryID, vin, eventDate, eventType, serviceCompanyID, serviceCompanyName, odometerKmStr, sohPctStr, notes, updatedBy, updatedAt string) error {
	battery, err := s.getBattery(ctx, batteryID)
	if err != nil {
		return err
	}
	if err := requireInUseForUsageEvents(battery); err != nil {
		return err
	}
	if err := forbidIfRecycledOrSecondLife(battery); err != nil {
		return err
	}
	eventID, err := newID(ctx, "MEVT")
	if err != nil {
		return err
	}
	odometer, _ := strconv.ParseFloat(odometerKmStr, 64)
	soh, _ := strconv.ParseFloat(sohPctStr, 64)
	battery.MaintenanceEvents = append(battery.MaintenanceEvents, MaintenanceEvent{
		EventID:            eventID,
		VIN:                vin,
		BatteryID:          batteryID,
		EventDate:          eventDate,
		EventType:          eventType,
		ServiceCompanyID:   serviceCompanyID,
		ServiceCompanyName: serviceCompanyName,
		OdometerKm:         odometer,
		StateOfHealthPct:   soh,
		Notes:              notes,
	})
	battery.UpdatedAt = updatedAt
	battery.UpdatedBy = updatedBy
	return s.putBattery(ctx, battery)
}
