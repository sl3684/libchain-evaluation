package main

import "fmt"

const (
	statusManufactured = "MANUFACTURED"
	statusInVehicle      = "IN_VEHICLE"
	statusInUse          = "IN_USE"
	statusEndOfLife      = "END_OF_LIFE"
	statusRecycled       = "RECYCLED"
	statusSecondLife     = "SECOND_LIFE"
)

func batteryStatus(b *Battery) string {
	if b == nil {
		return ""
	}
	return b.CurrentStatus
}

func requireStatus(b *Battery, allowed ...string) error {
	st := batteryStatus(b)
	for _, a := range allowed {
		if st == a {
			return nil
		}
	}
	return fmt.Errorf("invalid lifecycle state %q for battery %s (allowed: %v)", st, b.BatteryID, allowed)
}

func requireManufacturedPreVehicle(b *Battery) error {
	if err := requireStatus(b, statusManufactured); err != nil {
		return err
	}
	if b.VehicleProduction != nil {
		return fmt.Errorf("battery %s already has vehicle production", b.BatteryID)
	}
	return nil
}

func requireInVehicleForSales(b *Battery) error {
	if err := requireStatus(b, statusInVehicle); err != nil {
		return err
	}
	if b.VehicleProduction == nil {
		return fmt.Errorf("battery %s has no vehicle production before sales", b.BatteryID)
	}
	if b.VehicleSales != nil {
		return fmt.Errorf("vehicle sales already recorded for battery %s", b.BatteryID)
	}
	return nil
}

func requireInUseForUsageEvents(b *Battery) error {
	if err := requireStatus(b, statusInUse); err != nil {
		return fmt.Errorf("usage events require IN_USE (vehicle sold); battery %s is %q", b.BatteryID, batteryStatus(b))
	}
	if b.VehicleSales == nil && len(b.Installations) == 0 {
		return fmt.Errorf("battery %s has no vehicle sales record", b.BatteryID)
	}
	return nil
}

func requireInUseOrEndOfLifeForScrap(b *Battery) error {
	if err := requireStatus(b, statusInUse, statusEndOfLife); err != nil {
		return fmt.Errorf("scrap requires prior vehicle use (IN_USE); battery %s is %q", b.BatteryID, batteryStatus(b))
	}
	if b.VehicleSales == nil && len(b.Installations) == 0 {
		return fmt.Errorf("battery %s cannot be scrapped without vehicle sales", b.BatteryID)
	}
	return nil
}

func requireScrapBeforeEoLProcessing(b *Battery) error {
	if len(b.ScrapRecords) == 0 {
		return fmt.Errorf("battery %s requires scrap record before recycling/regeneration/second-life", b.BatteryID)
	}
	return nil
}

func forbidIfRecycledOrSecondLife(b *Battery) error {
	if batteryStatus(b) == statusRecycled {
		return fmt.Errorf("battery %s is already RECYCLED", b.BatteryID)
	}
	if batteryStatus(b) == statusSecondLife {
		return fmt.Errorf("battery %s is already in SECOND_LIFE", b.BatteryID)
	}
	return nil
}

func forbidMaterialRecycleBranch(b *Battery) error {
	if len(b.RecyclingRecords) > 0 || len(b.RegenerationRecords) > 0 || batteryStatus(b) == statusRecycled {
		return fmt.Errorf("battery %s is on material recycling path; cannot add second-life", b.BatteryID)
	}
	return nil
}

func forbidSecondLifeBranch(b *Battery) error {
	if len(b.SecondLifeRecords) > 0 || batteryStatus(b) == statusSecondLife {
		return fmt.Errorf("battery %s is on second-life path; cannot add material recycling", b.BatteryID)
	}
	return nil
}
