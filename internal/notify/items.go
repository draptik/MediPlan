package notify

import (
	"context"
	"fmt"
	"time"

	"github.com/draptik/mediplan/internal/config"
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

// RunReminder emails a reorder reminder for every medication that needs one.
// It returns how many medications the reminder covered; 0 means nothing was due
// and no email was sent.
func RunReminder(ctx context.Context, cfg *config.Config, queries *db.Queries) (int, error) {
	items, err := BuildReminderItems(ctx, queries)
	if err != nil {
		return 0, fmt.Errorf("load medications: %w", err)
	}

	if len(items) == 0 {
		return 0, nil
	}

	if err := SendReminder(cfg, items); err != nil {
		return 0, fmt.Errorf("send email: %w", err)
	}

	return len(items), nil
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

		days := supply.DaysRemaining(m, now)
		if supply.MedicationStatus(days, m.ReorderThresholdDays) == supply.StatusOK {
			continue
		}

		items = append(items, ReminderItem{
			Name:          m.Name,
			UnitsLeft:     supply.UnitsRemaining(m, now),
			DaysRemaining: days,
		})
	}

	return items
}
