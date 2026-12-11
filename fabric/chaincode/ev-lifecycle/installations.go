package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

const (
	prefixVehicle = "VEH"

	installReasonProduction = "VEHICLE_PRODUCTION"
	installReasonSwap       = "SWAP"
	endReasonSwap           = "SWAP"
	endReasonScrap          = "SCRAP"

	ownershipReasonSale     = "SALE"
	ownershipReasonTransfer = "TRANSFER"
)

func vehicleKey(vin string) string {
	return prefixVehicle + "_" + vin
}

// installationsOf returns the battery's installation history. Batteries written before
// installations existed get one derived from their vehicle production / scrap records.
func installationsOf(b *Battery) []Installation {
	if len(b.Installations) > 0 || b.VehicleProduction == nil {
		return b.Installations
	}
	vp := b.VehicleProduction
	inst := Installation{
		VIN:              vp.VIN,
		EVManufacturerID: vp.EVManufacturerID,
		Reason:           installReasonProduction,
		StartDate:        vp.VehicleManuDate,
	}
	if len(b.ScrapRecords) > 0 {
		sr := b.ScrapRecords[0]
		inst.EndReason = endReasonScrap
		inst.EndDate = firstNonEmpty(sr.BatteryRemovalDate, sr.ScrapDecisionDate)
	}
	return []Installation{inst}
}

// materializeInstallations persists a derived history onto the battery before it is changed.
func materializeInstallations(b *Battery) {
	if len(b.Installations) == 0 {
		b.Installations = installationsOf(b)
	}
}

func isOpen(inst *Installation) bool {
	return inst.EndReason == ""
}

// openInstallation returns the installation the battery is currently fitted under, if any.
func openInstallation(b *Battery) *Installation {
	if n := len(b.Installations); n > 0 && isOpen(&b.Installations[n-1]) {
		return &b.Installations[n-1]
	}
	return nil
}

// latestInstallationOn returns the most recent installation of the battery in the given vehicle.
func latestInstallationOn(b *Battery, vin string) *Installation {
	for i := len(b.Installations) - 1; i >= 0; i-- {
		if b.Installations[i].VIN == vin {
			return &b.Installations[i]
		}
	}
	return nil
}

// eventVIN is the vehicle a maintenance event belongs to. Events written before chaincode 1.2
// may have no VIN; they are attributed to the vehicle when the battery was only ever in one.
func eventVIN(b *Battery, vin string) string {
	if vin != "" {
		return vin
	}
	installs := installationsOf(b)
	if len(installs) == 0 {
		return ""
	}
	for _, inst := range installs[1:] {
		if inst.VIN != installs[0].VIN {
			return ""
		}
	}
	return installs[0].VIN
}

// maxRecordedKm is the highest odometer reading this battery has on record for one vehicle.
func maxRecordedKm(b *Battery, vin string) float64 {
	max := 0.0
	for _, e := range b.MaintenanceEvents {
		if eventVIN(b, e.VIN) != vin {
			continue
		}
		if e.OdometerKm > max {
			max = e.OdometerKm
		}
		if e.SohAssessment != nil && e.SohAssessment.WindowEndKm > max {
			max = e.SohAssessment.WindowEndKm
		}
	}
	return max
}

// closeInstallation ends the battery's open installation at the given odometer reading.
func closeInstallation(b *Battery, vin, date, reason string, odometerKm float64) error {
	open := openInstallation(b)
	if open == nil || open.VIN != vin {
		return fmt.Errorf("battery %s is not currently installed in vehicle %s", b.BatteryID, vin)
	}
	if odometerKm < open.StartKm {
		return fmt.Errorf("odometer %v km is below the %v km recorded when battery %s was installed", odometerKm, open.StartKm, b.BatteryID)
	}
	if recorded := maxRecordedKm(b, vin); odometerKm < recorded {
		return fmt.Errorf("odometer %v km is below the %v km already recorded for battery %s in this vehicle", odometerKm, recorded, b.BatteryID)
	}
	km := odometerKm
	open.EndDate = date
	open.EndKm = &km
	open.EndReason = reason
	b.CurrentVehicleVIN = ""
	return nil
}

func parseOdometer(value string) (float64, error) {
	km, err := parseFloat(strings.TrimSpace(value), "odometerKm")
	if err != nil {
		return 0, err
	}
	if km < 0 {
		return 0, fmt.Errorf("odometerKm must not be negative")
	}
	return km, nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func getVehicle(ctx contractapi.TransactionContextInterface, vin string) (*Vehicle, error) {
	bytes, err := ctx.GetStub().GetState(vehicleKey(vin))
	if err != nil || bytes == nil {
		return nil, err
	}
	var v Vehicle
	if err := json.Unmarshal(bytes, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// loadOrNewVehicle returns the stored vehicle or a new, unsaved one.
func loadOrNewVehicle(ctx contractapi.TransactionContextInterface, vin, evManufacturerID, now string) (*Vehicle, error) {
	v, err := getVehicle(ctx, vin)
	if err != nil {
		return nil, err
	}
	if v == nil {
		v = &Vehicle{DocType: "Vehicle", VIN: vin, BatteryIDs: []string{}, CreatedAt: now}
	}
	if v.EVManufacturerID == "" {
		v.EVManufacturerID = evManufacturerID
	}
	return v, nil
}

func (v *Vehicle) fitBattery(batteryID string) {
	v.CurrentBatteryID = batteryID
	for _, id := range v.BatteryIDs {
		if id == batteryID {
			return
		}
	}
	v.BatteryIDs = append(v.BatteryIDs, batteryID)
}

func (v *Vehicle) setOwner(ownerID, ownerType, reason, date string) {
	if n := len(v.OwnershipHistory); n > 0 && v.OwnershipHistory[n-1].ToDate == "" {
		v.OwnershipHistory[n-1].ToDate = date
	}
	v.OwnershipHistory = append(v.OwnershipHistory, OwnershipPeriod{OwnerID: ownerID, OwnerType: ownerType, Reason: reason, FromDate: date})
	v.CurrentOwnerID = ownerID
	v.CurrentOwnerType = ownerType
}

func putVehicle(ctx contractapi.TransactionContextInterface, v *Vehicle, updatedAt string) error {
	v.UpdatedAt = updatedAt
	return putJSON(ctx, vehicleKey(v.VIN), v)
}

// AddSwapEvent replaces the battery fitted to a vehicle. The outgoing battery must be the one
// currently installed; the incoming one may be any battery that is not fitted to a vehicle and
// has not reached end of life. The incoming battery takes over the vehicle's owner.
func (s *SmartContract) AddSwapEvent(ctx contractapi.TransactionContextInterface, vin, swapTime, oldBatteryID, newBatteryID, swapStationID, swapStationName, operatorID, odometerKmStr, updatedBy, updatedAt string) (string, error) {
	if oldBatteryID == newBatteryID {
		return "", fmt.Errorf("old and new battery must differ")
	}
	odometer, err := parseOdometer(odometerKmStr)
	if err != nil {
		return "", err
	}
	oldB, err := s.getBattery(ctx, oldBatteryID)
	if err != nil {
		return "", err
	}
	newB, err := s.getBattery(ctx, newBatteryID)
	if err != nil {
		return "", err
	}
	if err := requireInUseForUsageEvents(oldB); err != nil {
		return "", err
	}
	if err := requireStatus(newB, statusManufactured, statusInUse); err != nil {
		return "", fmt.Errorf("incoming battery: %w", err)
	}
	materializeInstallations(oldB)
	materializeInstallations(newB)
	if openInstallation(newB) != nil {
		return "", fmt.Errorf("incoming battery %s is still installed in vehicle %s", newBatteryID, openInstallation(newB).VIN)
	}
	evManufacturerID := ""
	if open := openInstallation(oldB); open != nil {
		evManufacturerID = open.EVManufacturerID
	}
	if err := closeInstallation(oldB, vin, swapTime, endReasonSwap, odometer); err != nil {
		return "", err
	}

	vehicle, err := loadOrNewVehicle(ctx, vin, evManufacturerID, updatedAt)
	if err != nil {
		return "", err
	}
	ownerID, ownerType := firstNonEmpty(vehicle.CurrentOwnerID, oldB.CurrentOwnerID), firstNonEmpty(vehicle.CurrentOwnerType, oldB.CurrentOwnerType)
	oldB.CurrentOwnerID, oldB.CurrentOwnerType = "", ""

	newB.Installations = append(newB.Installations, Installation{
		VIN:              vin,
		EVManufacturerID: vehicle.EVManufacturerID,
		Reason:           installReasonSwap,
		StartDate:        swapTime,
		StartKm:          odometer,
	})
	newB.CurrentVehicleVIN = vin
	newB.CurrentStatus = statusInUse
	newB.CurrentOwnerID, newB.CurrentOwnerType = ownerID, ownerType

	eventID, err := newID(ctx, "SWEV")
	if err != nil {
		return "", err
	}
	event := SwapEvent{
		EventID:         eventID,
		VIN:             vin,
		SwapTime:        swapTime,
		OldBatteryID:    oldBatteryID,
		NewBatteryID:    newBatteryID,
		SwapStationID:   swapStationID,
		SwapStationName: swapStationName,
		OperatorID:      operatorID,
		OdometerKm:      odometer,
	}
	for _, b := range []*Battery{oldB, newB} {
		b.SwapEvents = append(b.SwapEvents, event)
		b.UpdatedAt = updatedAt
		b.UpdatedBy = updatedBy
		if err := s.putBattery(ctx, b); err != nil {
			return "", err
		}
	}
	vehicle.fitBattery(newBatteryID)
	return eventID, putVehicle(ctx, vehicle, updatedAt)
}

// TransferVehicleOwnership records a resale; the battery currently fitted follows the vehicle.
func (s *SmartContract) TransferVehicleOwnership(ctx contractapi.TransactionContextInterface, vin, newOwnerID, newOwnerType, transferDate, updatedBy, updatedAt string) error {
	vehicle, err := getVehicle(ctx, vin)
	if err != nil {
		return err
	}
	if vehicle == nil {
		return fmt.Errorf("vehicle %s does not exist", vin)
	}
	if vehicle.CurrentOwnerID == "" {
		return fmt.Errorf("vehicle %s has not been sold yet", vin)
	}
	if vehicle.DeregisteredAt != "" {
		return fmt.Errorf("vehicle %s was deregistered on %s", vin, vehicle.DeregisteredAt)
	}
	if strings.TrimSpace(newOwnerID) == "" || newOwnerID == vehicle.CurrentOwnerID {
		return fmt.Errorf("new owner must be set and differ from the current owner")
	}
	if ok, err := exists(ctx, newOwnerID); err != nil || !ok {
		return fmt.Errorf("EV owner %s does not exist", newOwnerID)
	}
	vehicle.setOwner(newOwnerID, newOwnerType, ownershipReasonTransfer, transferDate)
	if vehicle.CurrentBatteryID != "" {
		b, err := s.getBattery(ctx, vehicle.CurrentBatteryID)
		if err != nil {
			return err
		}
		b.CurrentOwnerID, b.CurrentOwnerType = newOwnerID, newOwnerType
		b.UpdatedAt, b.UpdatedBy = updatedAt, updatedBy
		if err := s.putBattery(ctx, b); err != nil {
			return err
		}
	}
	return putVehicle(ctx, vehicle, updatedAt)
}

func (s *SmartContract) QueryVehicle(ctx contractapi.TransactionContextInterface, vin string) (string, error) {
	v, err := getVehicle(ctx, vin)
	if err != nil {
		return "", err
	}
	if v == nil {
		return "", fmt.Errorf("vehicle %s does not exist", vin)
	}
	return marshalQueryOne(v)
}

// BackfillInstallations stores derived installations and vehicle records for batteries written
// before they existed. It is idempotent.
func (s *SmartContract) BackfillInstallations(ctx contractapi.TransactionContextInterface, updatedAt string) (string, error) {
	batteries, err := queryAllByPrefix[Battery](ctx, prefixBattery)
	if err != nil {
		return "", err
	}
	updated, vehicles := 0, map[string]*Vehicle{}
	for _, b := range batteries {
		if b.BatteryID == "" || b.VehicleProduction == nil {
			continue
		}
		if len(b.Installations) == 0 {
			materializeInstallations(b)
			if err := s.putBattery(ctx, b); err != nil {
				return "", err
			}
			updated++
		}
		for _, inst := range b.Installations {
			v, ok := vehicles[inst.VIN]
			if !ok {
				if v, err = loadOrNewVehicle(ctx, inst.VIN, inst.EVManufacturerID, updatedAt); err != nil {
					return "", err
				}
				vehicles[inst.VIN] = v
			}
			if isOpen(&inst) {
				v.fitBattery(b.BatteryID)
			} else if !contains(v.BatteryIDs, b.BatteryID) {
				v.BatteryIDs = append(v.BatteryIDs, b.BatteryID)
			}
		}
		if open := openInstallation(b); open != nil && b.CurrentOwnerID != "" {
			v := vehicles[open.VIN]
			if v.CurrentOwnerID == "" {
				saleDate := ""
				if b.VehicleSales != nil {
					saleDate = b.VehicleSales.SaleDate
				}
				v.setOwner(b.CurrentOwnerID, b.CurrentOwnerType, ownershipReasonSale, saleDate)
			}
		}
	}
	for _, v := range vehicles {
		if err := putVehicle(ctx, v, updatedAt); err != nil {
			return "", err
		}
	}
	return fmt.Sprintf(`{"batteriesUpdated":%d,"vehicles":%d}`, updated, len(vehicles)), nil
}

func contains(list []string, value string) bool {
	for _, v := range list {
		if v == value {
			return true
		}
	}
	return false
}
