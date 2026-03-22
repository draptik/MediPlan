package handlers

import (
	"math"
	"time"

	"github.com/draptik/mediplan/internal/db"
)

// unitsRemaining returns the projected units left at the given point in time,
// based on supply recorded at last_updated and daily consumption since then.
func unitsRemaining(m db.Medication, now time.Time) float64 {
	supply, _ := m.CurrentSupply.Float64Value()
	dose, _ := m.DailyDose.Float64Value()

	if !supply.Valid || !dose.Valid || dose.Float64 == 0 {
		return 0
	}

	elapsed := now.Sub(m.LastUpdated.Time).Hours() / 24
	remaining := supply.Float64 - (elapsed * dose.Float64)

	return math.Max(0, remaining)
}

// daysFromUnits converts units remaining to days remaining given a daily dose.
func daysFromUnits(units, dailyDose float64) float64 {
	if dailyDose == 0 {
		return 0
	}

	return units / dailyDose
}

// medicationStatus returns "ok", "warning", or "critical" based on days remaining vs threshold.
func medicationStatus(daysLeft float64, thresholdDays int32) string {
	switch {
	case daysLeft <= 0:
		return "critical"
	case daysLeft <= float64(thresholdDays):
		return "warning"
	default:
		return "ok"
	}
}
