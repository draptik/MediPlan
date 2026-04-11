package notify

import (
	"context"
	"time"

	"github.com/draptik/mediplan/internal/db"
	"github.com/draptik/mediplan/internal/supply"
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

		units := supply.UnitsRemaining(m, now)
		dose, _ := m.DailyDose.Float64Value()
		days := supply.DaysFromUnits(units, int(dose.Float64))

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
