package notify

import (
	"strconv"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/draptik/mediplan/internal/db"
)

var nowRef = time.Date(2026, 5, 31, 8, 0, 0, 0, time.UTC)

func numericOf(v int) pgtype.Numeric {
	var n pgtype.Numeric
	if err := n.Scan(strconv.Itoa(v)); err != nil {
		panic(err)
	}

	return n
}

// med builds a medication whose supply was last recorded today (nowRef), so
// units == supply and days == supply/dose with no elapsed consumption. This
// keeps the threshold logic the focus of these tests.
func med(name string, supply, dose int, threshold int32) db.Medication {
	return db.Medication{
		Name:                 name,
		CurrentSupply:        numericOf(supply),
		DailyDose:            numericOf(dose),
		ReorderThresholdDays: threshold,
		LastUpdated:          pgtype.Timestamptz{Time: nowRef, Valid: true},
	}
}

func orderedAt(m db.Medication, t time.Time) db.Medication {
	m.OrderedAt = pgtype.Timestamptz{Time: t, Valid: true}
	return m
}

func names(items []ReminderItem) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.Name
	}

	return out
}

func TestFilterReminderItems_Threshold(t *testing.T) {
	tests := []struct {
		name    string
		med     db.Medication
		wantInc bool
	}{
		{"well above threshold is excluded", med("A", 30, 1, 7), false},
		{"just above threshold is excluded", med("B", 8, 1, 7), false},
		{"exactly at threshold is included", med("C", 7, 1, 7), true},
		{"below threshold is included", med("D", 3, 1, 7), true},
		{"out of stock is included", med("E", 0, 1, 7), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items := filterReminderItems([]db.Medication{tt.med}, nowRef)

			got := len(items) == 1
			if got != tt.wantInc {
				t.Errorf("included = %v, want %v (items: %v)", got, tt.wantInc, names(items))
			}
		})
	}
}

func TestFilterReminderItems_Snooze(t *testing.T) {
	low := med("Snoozable", 3, 1, 7) // below threshold, so only snooze can exclude it

	tests := []struct {
		name    string
		med     db.Medication
		wantInc bool
	}{
		{"ordered just now is snoozed", orderedAt(low, nowRef), false},
		{"ordered 3 days ago is snoozed", orderedAt(low, nowRef.AddDate(0, 0, -3)), false},
		{"ordered just under 7 days ago is snoozed", orderedAt(low, nowRef.Add(-snoozeWindow+time.Hour)), false},
		{"ordered exactly 7 days ago is no longer snoozed", orderedAt(low, nowRef.Add(-snoozeWindow)), true},
		{"ordered 8 days ago is not snoozed", orderedAt(low, nowRef.AddDate(0, 0, -8)), true},
		{"no ordered date is not snoozed", low, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items := filterReminderItems([]db.Medication{tt.med}, nowRef)

			got := len(items) == 1
			if got != tt.wantInc {
				t.Errorf("included = %v, want %v", got, tt.wantInc)
			}
		})
	}
}

func TestFilterReminderItems_ReportsUnitsAndDays(t *testing.T) {
	items := filterReminderItems([]db.Medication{med("Metformin", 6, 2, 7)}, nowRef)

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	if items[0].UnitsLeft != 6 {
		t.Errorf("UnitsLeft = %d, want 6", items[0].UnitsLeft)
	}

	if items[0].DaysRemaining != 3 { // 6 units / 2 per day
		t.Errorf("DaysRemaining = %d, want 3", items[0].DaysRemaining)
	}
}

func TestFilterReminderItems_MixedSet(t *testing.T) {
	meds := []db.Medication{
		med("Plenty", 90, 1, 7),                          // excluded: above threshold
		med("LowA", 4, 1, 7),                             // included
		orderedAt(med("LowButOrdered", 4, 1, 7), nowRef), // excluded: snoozed
		med("LowB", 0, 1, 7),                             // included: out of stock
	}

	got := names(filterReminderItems(meds, nowRef))
	want := []string{"LowA", "LowB"}

	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}

	for i := range want {
		if got[i] != want[i] {
			t.Errorf("item[%d] = %q, want %q (full: %v)", i, got[i], want[i], got)
		}
	}
}

func TestFilterReminderItems_EmptyInput(t *testing.T) {
	if items := filterReminderItems(nil, nowRef); items != nil {
		t.Errorf("expected nil for no medications, got %v", items)
	}
}
