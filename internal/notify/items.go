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

	return filterReminderItems(meds, time.Now()), nil
}

// snoozeWindow is how long a medication is suppressed from reminders after it
// has been marked as ordered, giving the delivery time to arrive.
const snoozeWindow = 7 * 24 * time.Hour

// filterReminderItems returns the medications that need a reorder reminder: those
// at or below their threshold, excluding any ordered within the snooze window.
// It is pure (takes now explicitly) so the snooze boundary and supply maths use
// the same instant and can be tested deterministically.
func filterReminderItems(meds []db.Medication, now time.Time) []ReminderItem {
	var items []ReminderItem

	for _, m := range meds {
		snoozed := m.OrderedAt.Valid && now.Sub(m.OrderedAt.Time) < snoozeWindow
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

	return items
}
