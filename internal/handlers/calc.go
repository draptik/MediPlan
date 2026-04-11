package handlers

import (
	"time"

	"github.com/draptik/mediplan/internal/db"
	"github.com/draptik/mediplan/internal/supply"
)

func unitsRemaining(m db.Medication, now time.Time) int {
	return supply.UnitsRemaining(m, now)
}

func daysFromUnits(units, dailyDose int) int {
	return supply.DaysFromUnits(units, dailyDose)
}

func medicationStatus(daysLeft int, thresholdDays int32) string {
	return supply.MedicationStatus(daysLeft, thresholdDays)
}
