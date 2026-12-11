package main

import (
	"strconv"
	"strings"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

func parseFloatOrZero(s string) float64 {
	if s == "" {
		return 0
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return v
}

// AddScrapRecord appends a scrapping/dismantling record. If the battery is still fitted to a vehicle, odometerKmStr is required and closes that installation period.
func (s *SmartContract) AddScrapRecord(ctx contractapi.TransactionContextInterface, batteryID, vin, scrapDecisionDate, vehicleDeregistrationDate, batteryRemovalDate, dismantlerCompanyID, dismantlerCompanyName, receivingBatteryCompanyID, receivingBatteryCompanyName, odometerKmStr, updatedBy, updatedAt string) error {
	battery, err := s.getBattery(ctx, batteryID)
	if err != nil {
		return err
	}
	if err := requireInUseOrEndOfLifeForScrap(battery); err != nil {
		return err
	}
	if err := forbidIfRecycledOrSecondLife(battery); err != nil {
		return err
	}
	materializeInstallations(battery)
	odometer := 0.0
	if open := openInstallation(battery); open != nil {
		if odometer, err = parseOdometer(odometerKmStr); err != nil {
			return err
		}
		installedVIN := open.VIN
		if err := closeInstallation(battery, installedVIN, firstNonEmpty(batteryRemovalDate, scrapDecisionDate), endReasonScrap, odometer); err != nil {
			return err
		}
		vehicle, err := getVehicle(ctx, installedVIN)
		if err != nil {
			return err
		}
		if vehicle != nil {
			if vehicle.CurrentBatteryID == batteryID {
				vehicle.CurrentBatteryID = ""
			}
			if vehicleDeregistrationDate != "" {
				vehicle.DeregisteredAt = vehicleDeregistrationDate
			}
			if err := putVehicle(ctx, vehicle, updatedAt); err != nil {
				return err
			}
		}
	}
	recordID, err := newID(ctx, "SCRAP")
	if err != nil {
		return err
	}
	battery.ScrapRecords = append(battery.ScrapRecords, ScrapRecord{
		RecordID:                    recordID,
		VIN:                         vin,
		BatteryID:                   batteryID,
		ScrapDecisionDate:           scrapDecisionDate,
		VehicleDeregistrationDate:   vehicleDeregistrationDate,
		BatteryRemovalDate:          batteryRemovalDate,
		DismantlerCompanyID:         dismantlerCompanyID,
		DismantlerCompanyName:       dismantlerCompanyName,
		ReceivingBatteryCompanyID:   receivingBatteryCompanyID,
		ReceivingBatteryCompanyName: receivingBatteryCompanyName,
		OdometerKm:                  odometer,
	})
	battery.CurrentStatus = statusEndOfLife
	battery.UpdatedAt = updatedAt
	battery.UpdatedBy = updatedBy
	return s.putBattery(ctx, battery)
}

// AddRecyclingRecord appends a recycling record (complements the RecycleBattery status flag).
func (s *SmartContract) AddRecyclingRecord(ctx contractapi.TransactionContextInterface, batteryID, sourceVIN, recyclingCompanyID, recyclingCompanyName, recyclingActivityType, productForm, chemicalSystem, receivedMassKgStr, receivedDate, processingDate, downstreamEnterpriseID, downstreamEnterpriseName, scrapBatteryMassKgStr, recyclingRatePctStr, recycledMaterialName, recycledMaterialMassKgStr, updatedBy, updatedAt string) error {
	battery, err := s.getBattery(ctx, batteryID)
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
	recordID, err := newID(ctx, "RCREC")
	if err != nil {
		return err
	}
	battery.RecyclingRecords = append(battery.RecyclingRecords, RecyclingRecord{
		RecordID:                 recordID,
		BatteryID:                batteryID,
		SourceVIN:                sourceVIN,
		RecyclingCompanyID:       recyclingCompanyID,
		RecyclingCompanyName:     recyclingCompanyName,
		RecyclingActivityType:    recyclingActivityType,
		ProductForm:              productForm,
		ChemicalSystem:           chemicalSystem,
		ReceivedMassKg:           parseFloatOrZero(receivedMassKgStr),
		ReceivedDate:             receivedDate,
		ProcessingDate:           processingDate,
		DownstreamEnterpriseID:   downstreamEnterpriseID,
		DownstreamEnterpriseName: downstreamEnterpriseName,
		ScrapBatteryMassKg:       parseFloatOrZero(scrapBatteryMassKgStr),
		RecyclingRatePct:         parseFloatOrZero(recyclingRatePctStr),
		RecycledMaterialName:     recycledMaterialName,
		RecycledMaterialMassKg:   parseFloatOrZero(recycledMaterialMassKgStr),
	})
	battery.UpdatedAt = updatedAt
	battery.UpdatedBy = updatedBy
	return s.putBattery(ctx, battery)
}

// AddSecondLifeRecord appends a second-life (repurposing) record.
func (s *SmartContract) AddSecondLifeRecord(ctx contractapi.TransactionContextInterface, batteryID, originalBatteryID, secondLifeBatteryID, repurposingMode, applicationDomain, remanufacturingCompanyID, remanufacturingCompanyName, secondLifeUser, secondLifeUserType, commissioningDate, decommissioningDate, ratedPowerKwStr, nominalEnergyKWhStr, updatedBy, updatedAt string) error {
	battery, err := s.getBattery(ctx, batteryID)
	if err != nil {
		return err
	}
	if err := forbidIfRecycledOrSecondLife(battery); err != nil {
		return err
	}
	if err := forbidMaterialRecycleBranch(battery); err != nil {
		return err
	}
	if err := requireScrapBeforeEoLProcessing(battery); err != nil {
		return err
	}
	recordID, err := newID(ctx, "SLREC")
	if err != nil {
		return err
	}
	battery.SecondLifeRecords = append(battery.SecondLifeRecords, SecondLifeRecord{
		RecordID:                   recordID,
		OriginalBatteryID:          originalBatteryID,
		SecondLifeBatteryID:        secondLifeBatteryID,
		RepurposingMode:            repurposingMode,
		ApplicationDomain:          applicationDomain,
		RemanufacturingCompanyID:   remanufacturingCompanyID,
		RemanufacturingCompanyName: remanufacturingCompanyName,
		SecondLifeUser:             secondLifeUser,
		SecondLifeUserType:         secondLifeUserType,
		CommissioningDate:          commissioningDate,
		DecommissioningDate:        decommissioningDate,
		RatedPowerKW:               parseFloatOrZero(ratedPowerKwStr),
		NominalEnergyKWh:           parseFloatOrZero(nominalEnergyKWhStr),
	})
	battery.CurrentStatus = statusSecondLife
	battery.UpdatedAt = updatedAt
	battery.UpdatedBy = updatedBy
	return s.putBattery(ctx, battery)
}

// AddRegenerationRecord appends a material recovery record (e.g. hydrometallurgy).
func (s *SmartContract) AddRegenerationRecord(ctx contractapi.TransactionContextInterface, batteryID, regenerationBatchID, processorCompanyID, processorCompanyName, scrapBatteryMassKgStr, recyclingRatePctStr, recycledMaterialName, recycledMaterialMassKgStr, processingStartDate, processingEndDate, recoveredNickelPctStr, recoveredCobaltPctStr, recoveredLithiumPctStr, updatedBy, updatedAt string) error {
	battery, err := s.getBattery(ctx, batteryID)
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
	recordID, err := newID(ctx, "RGREC")
	if err != nil {
		return err
	}
	battery.RegenerationRecords = append(battery.RegenerationRecords, RegenerationRecord{
		RecordID:               recordID,
		RegenerationBatchID:    regenerationBatchID,
		ProcessorCompanyID:     processorCompanyID,
		ProcessorCompanyName:   processorCompanyName,
		ScrapBatteryMassKg:     parseFloatOrZero(scrapBatteryMassKgStr),
		RecyclingRatePct:       parseFloatOrZero(recyclingRatePctStr),
		RecycledMaterialName:   recycledMaterialName,
		RecycledMaterialMassKg: parseFloatOrZero(recycledMaterialMassKgStr),
		ProcessingStartDate:    processingStartDate,
		ProcessingEndDate:      processingEndDate,
		RecoveredNickelPct:     parseFloatOrZero(recoveredNickelPctStr),
		RecoveredCobaltPct:     parseFloatOrZero(recoveredCobaltPctStr),
		RecoveredLithiumPct:    parseFloatOrZero(recoveredLithiumPctStr),
	})
	battery.UpdatedAt = updatedAt
	battery.UpdatedBy = updatedBy
	return s.putBattery(ctx, battery)
}

// SetBatteryProduction adds or updates manufacturing-stage production data (BatteryProduction in types.go).
func (s *SmartContract) SetBatteryProduction(
	ctx contractapi.TransactionContextInterface,
	batteryID,
	batteryCode, batchNumber, chemicalSystem,
	nominalCapacityAhStr, nominalVoltageVStr, energyCapacityKWhStr,
	energyDensityWhPerKgStr, energyDensityWhPerLStr,
	productionDate, assemblyDate, factoryCode, assemblyLocation, productionLineCode,
	operatorIdentifier, keyMaterialSupplierCode,
	qaStatus, qaReportID, qaResultSummary,
	updatedBy, updatedAt string,
) error {
	battery, err := s.getBattery(ctx, batteryID)
	if err != nil {
		return err
	}
	if err := requireManufacturedPreVehicle(battery); err != nil {
		return err
	}
	p := battery.Production
	if v := strings.TrimSpace(batteryCode); v != "" {
		p.BatteryCode = v
	}
	if v := strings.TrimSpace(batchNumber); v != "" {
		p.BatchNumber = v
	}
	if v := strings.TrimSpace(chemicalSystem); v != "" {
		p.ChemicalSystem = v
	}
	p.NominalCapacityAh = setFloatIfProvided(p.NominalCapacityAh, nominalCapacityAhStr)
	p.NominalVoltageV = setFloatIfProvided(p.NominalVoltageV, nominalVoltageVStr)
	p.EnergyCapacityKWh = setFloatIfProvided(p.EnergyCapacityKWh, energyCapacityKWhStr)
	p.EnergyDensityWhPerKg = setFloatIfProvided(p.EnergyDensityWhPerKg, energyDensityWhPerKgStr)
	p.EnergyDensityWhPerL = setFloatIfProvided(p.EnergyDensityWhPerL, energyDensityWhPerLStr)
	if v := strings.TrimSpace(productionDate); v != "" {
		p.ProductionDate = v
	}
	if v := strings.TrimSpace(assemblyDate); v != "" {
		p.AssemblyDate = v
	}
	if v := strings.TrimSpace(factoryCode); v != "" {
		p.FactoryCode = v
	}
	if v := strings.TrimSpace(assemblyLocation); v != "" {
		p.AssemblyLocation = v
	}
	if v := strings.TrimSpace(productionLineCode); v != "" {
		p.ProductionLineCode = v
	}
	if v := strings.TrimSpace(operatorIdentifier); v != "" {
		p.OperatorIdentifier = v
	}
	if v := strings.TrimSpace(keyMaterialSupplierCode); v != "" {
		p.KeyMaterialSupplierCode = v
	}
	if v := strings.TrimSpace(qaStatus); v != "" {
		p.QAStatus = v
	}
	if v := strings.TrimSpace(qaReportID); v != "" {
		p.QAReportID = v
	}
	if v := strings.TrimSpace(qaResultSummary); v != "" {
		p.QAResultSummary = v
	}
	battery.Production = p
	battery.UpdatedAt = updatedAt
	battery.UpdatedBy = updatedBy
	return s.putBattery(ctx, battery)
}

func setFloatIfProvided(current float64, s string) float64 {
	if strings.TrimSpace(s) == "" {
		return current
	}
	return parseFloatOrZero(s)
}

// SetBatteryCarbonFootprint writes or replaces the battery carbon footprint summary (whole-object replacement, demo use).
func (s *SmartContract) SetBatteryCarbonFootprint(ctx contractapi.TransactionContextInterface, batteryID, batteryCarbonFootprintKgPerKWhStr, absoluteCarbonFootprintKgStr, carbonFootprintClass, studyReference, thirdPartyVerifier, verificationDate, methodology, systemBoundary, dataQualityRating, updatedBy, updatedAt string) error {
	battery, err := s.getBattery(ctx, batteryID)
	if err != nil {
		return err
	}
	if err := requireManufacturedPreVehicle(battery); err != nil {
		return err
	}
	battery.CarbonFootprint = &CarbonFootprint{
		BatteryCarbonFootprintKgPerKWh: parseFloatOrZero(batteryCarbonFootprintKgPerKWhStr),
		AbsoluteCarbonFootprintKg:      parseFloatOrZero(absoluteCarbonFootprintKgStr),
		CarbonFootprintClass:           carbonFootprintClass,
		StudyReference:                 studyReference,
		ThirdPartyVerifier:             thirdPartyVerifier,
		VerificationDate:               verificationDate,
		Methodology:                    methodology,
		SystemBoundary:                 systemBoundary,
		DataQualityRating:              dataQualityRating,
	}
	battery.UpdatedAt = updatedAt
	battery.UpdatedBy = updatedBy
	return s.putBattery(ctx, battery)
}

// SetBatteryCircularity writes or replaces circularity indicators and links.
func (s *SmartContract) SetBatteryCircularity(ctx contractapi.TransactionContextInterface, batteryID, recycledContentPreConsumerPctStr, recycledContentPostConsumerPctStr, renewableMaterialContentPctStr, recyclingRatePctStr, dismantlingInfoURL, safetyInstructionsURL, endOfLifeGuidanceURL, updatedBy, updatedAt string) error {
	battery, err := s.getBattery(ctx, batteryID)
	if err != nil {
		return err
	}
	if err := requireManufacturedPreVehicle(battery); err != nil {
		return err
	}
	battery.Circularity = &Circularity{
		RecycledContentPreConsumerPct:  parseFloatOrZero(recycledContentPreConsumerPctStr),
		RecycledContentPostConsumerPct: parseFloatOrZero(recycledContentPostConsumerPctStr),
		RenewableMaterialContentPct:    parseFloatOrZero(renewableMaterialContentPctStr),
		RecyclingRatePct:               parseFloatOrZero(recyclingRatePctStr),
		DismantlingInfoURL:             dismantlingInfoURL,
		SafetyInstructionsURL:          safetyInstructionsURL,
		EndOfLifeGuidanceURL:           endOfLifeGuidanceURL,
	}
	battery.UpdatedAt = updatedAt
	battery.UpdatedBy = updatedBy
	return s.putBattery(ctx, battery)
}

// SetBatterySupplyChain writes or replaces the supply-chain due-diligence summary.
func (s *SmartContract) SetBatterySupplyChain(ctx contractapi.TransactionContextInterface, batteryID, dueDiligenceReportURL, thirdPartyAssurance, supplyChainRiskIndexStr, assessmentDate, assessedBy, updatedBy, updatedAt string) error {
	battery, err := s.getBattery(ctx, batteryID)
	if err != nil {
		return err
	}
	if err := requireManufacturedPreVehicle(battery); err != nil {
		return err
	}
	battery.SupplyChain = &SupplyChain{
		DueDiligenceReportURL: dueDiligenceReportURL,
		ThirdPartyAssurance:   thirdPartyAssurance,
		SupplyChainRiskIndex:  parseFloatOrZero(supplyChainRiskIndexStr),
		AssessmentDate:        assessmentDate,
		AssessedBy:            assessedBy,
	}
	battery.UpdatedAt = updatedAt
	battery.UpdatedBy = updatedBy
	return s.putBattery(ctx, battery)
}
