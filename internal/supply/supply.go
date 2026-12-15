// Package supply implements medication supply calculations shared across packages.
package supply

import (
	"time"

	"github.com/draptik/mediplan/internal/db"
)

// Status is a medication's urgency. Its value doubles as a CSS class suffix.
type Status string

const (
	StatusOK       Status = "ok"
	StatusWarning  Status = "warning"
	StatusCritical Status = "critical"
)

// UnitsRemaining returns the projected units left at the given point in time,
// based on supply recorded at last_updated and whole days consumed since then.
func UnitsRemaining(m db.Medication, now time.Time) int {
	supply := db.NumericToInt(m.CurrentSupply)
	dose := db.NumericToInt(m.DailyDose)

	if dose == 0 {
		return 0
	}

	// Count whole calendar days (UTC): measuring from the start of the
	// last_updated day means an update at 23:00 counts as a full day consumed by
	// 00:00. The clamp keeps a last_updated ahead of now (clock skew between
	// database and app) from adding supply.
	lastDate := m.LastUpdated.Time.UTC().Truncate(24 * time.Hour)
	elapsedDays := max(int(now.Sub(lastDate).Hours()/24), 0)

	return max(supply-elapsedDays*dose, 0)
}

// DaysRemaining returns the projected whole days of supply left at now.
func DaysRemaining(m db.Medication, now time.Time) int {
	return DaysFromUnits(UnitsRemaining(m, now), db.NumericToInt(m.DailyDose))
}

// DaysFromUnits converts units remaining to days remaining given a daily dose.
func DaysFromUnits(units, dailyDose int) int {
	if dailyDose == 0 {
		return 0
	}

	return units / dailyDose
}

// MedicationStatus classifies days remaining against the reorder threshold.
func MedicationStatus(daysLeft int, thresholdDays int32) Status {
	switch {
	case daysLeft <= 0:
		return StatusCritical
	case daysLeft <= int(thresholdDays):
		return StatusWarning
	default:
		return StatusOK
	}
}
