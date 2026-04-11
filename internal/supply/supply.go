// Package supply implements medication supply calculations shared across packages.
package supply

import (
	"time"

	"github.com/draptik/mediplan/internal/db"
)

// UnitsRemaining returns the projected units left at the given point in time,
// based on supply recorded at last_updated and whole days consumed since then.
func UnitsRemaining(m db.Medication, now time.Time) int {
	supply, _ := m.CurrentSupply.Float64Value()
	dose, _ := m.DailyDose.Float64Value()

	if !supply.Valid || !dose.Valid || dose.Float64 == 0 {
		return 0
	}

	nowDate := now.UTC().Truncate(24 * time.Hour)
	lastDate := m.LastUpdated.Time.UTC().Truncate(24 * time.Hour)
	elapsedDays := int(nowDate.Sub(lastDate).Hours() / 24)
	remaining := int(supply.Float64) - elapsedDays*int(dose.Float64)

	if remaining < 0 {
		return 0
	}

	return remaining
}

// DaysFromUnits converts units remaining to days remaining given a daily dose.
func DaysFromUnits(units, dailyDose int) int {
	if dailyDose == 0 {
		return 0
	}

	return units / dailyDose
}

// MedicationStatus returns "ok", "warning", or "critical" based on days remaining vs threshold.
func MedicationStatus(daysLeft int, thresholdDays int32) string {
	switch {
	case daysLeft <= 0:
		return "critical"
	case daysLeft <= int(thresholdDays):
		return "warning"
	default:
		return "ok"
	}
}
