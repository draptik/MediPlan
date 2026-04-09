package notify

import (
	"context"
	"time"

	"github.com/draptik/mediplan/internal/db"
)

// BuildReminderItems queries all medications and returns those at or below their
// reorder threshold (excluding snoozed ones). The caller decides what to do with
// the result (send email, log, etc.).
func BuildReminderItems(ctx context.Context, queries *db.Queries) ([]ReminderItem, error) {
	meds, err := queries.ListMedications(ctx)
	if err != nil {
		return nil, err
	}

	var items []ReminderItem
	now := time.Now()

	for _, m := range meds {
		snoozed := m.OrderedAt.Valid && time.Since(m.OrderedAt.Time) < 7*24*time.Hour
		if snoozed {
			continue
		}

		units := unitsRemaining(m, now)
		dose, _ := m.DailyDose.Float64Value()
		days := daysFromUnits(units, int(dose.Float64))

		if days <= int(m.ReorderThresholdDays) {
			items = append(items, ReminderItem{
				Name:          m.Name,
				UnitsLeft:     units,
				DaysRemaining: days,
			})
		}
	}

	return items, nil
}

func unitsRemaining(m db.Medication, now time.Time) int {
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

func daysFromUnits(units, dailyDose int) int {
	if dailyDose == 0 {
		return 0
	}

	return units / dailyDose
}
