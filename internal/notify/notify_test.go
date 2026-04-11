package notify

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/draptik/mediplan/internal/db"
)

// --- helpers ---

func numericOf(v int) pgtype.Numeric {
	var n pgtype.Numeric
	if err := n.Scan(strconv.Itoa(v)); err != nil {
		panic(err)
	}

	return n
}

func timestampOf(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

func medication(supply, dose int, lastUpdated time.Time) db.Medication {
	return db.Medication{
		CurrentSupply: numericOf(supply),
		DailyDose:     numericOf(dose),
		LastUpdated:   timestampOf(lastUpdated),
	}
}

var baseTime = time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)

// daysAgo returns a time exactly N whole days before baseTime,
// with a different time-of-day to verify we only count whole days.
func daysAgo(n int) time.Time {
	return baseTime.AddDate(0, 0, -n).Add(3 * time.Hour) // +3h offset: should not affect day count
}

// --- unitsRemaining ---

func TestUnitsRemaining(t *testing.T) {
	tests := []struct {
		name        string
		supply      int
		dose        int
		elapsedDays int
		want        int
	}{
		{"no time elapsed", 100, 1, 0, 100},
		{"one day elapsed", 100, 1, 1, 99},
		{"two days elapsed, dose 3", 30, 3, 2, 24},
		{"exactly depleted", 7, 1, 7, 0},
		{"overdepleted floors at zero", 5, 1, 10, 0},
		{"zero dose returns zero", 100, 0, 0, 0},
		{"time-of-day offset does not affect day count", 30, 1, 1, 29},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := medication(tt.supply, tt.dose, daysAgo(tt.elapsedDays))
			got := unitsRemaining(m, baseTime)

			if got != tt.want {
				t.Errorf("unitsRemaining = %d, want %d", got, tt.want)
			}
		})
	}
}

// --- daysFromUnits ---

func TestDaysFromUnits(t *testing.T) {
	tests := []struct {
		name      string
		units     int
		dailyDose int
		want      int
	}{
		{"dose 1", 30, 1, 30},
		{"dose 2", 30, 2, 15},
		{"rounds down", 10, 3, 3},
		{"zero dose returns zero", 100, 0, 0},
		{"zero units", 0, 1, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := daysFromUnits(tt.units, tt.dailyDose)

			if got != tt.want {
				t.Errorf("daysFromUnits(%d, %d) = %d, want %d", tt.units, tt.dailyDose, got, tt.want)
			}
		})
	}
}

// --- hasUrgent ---

func TestHasUrgent(t *testing.T) {
	tests := []struct {
		name  string
		items []ReminderItem
		want  bool
	}{
		{"empty list", []ReminderItem{}, false},
		{"all above zero", []ReminderItem{{DaysRemaining: 5}, {DaysRemaining: 3}}, false},
		{"one at zero", []ReminderItem{{DaysRemaining: 5}, {DaysRemaining: 0}}, true},
		{"negative days", []ReminderItem{{DaysRemaining: -1}}, true},
		{"all zero", []ReminderItem{{DaysRemaining: 0}, {DaysRemaining: 0}}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := hasUrgent(tt.items)

			if got != tt.want {
				t.Errorf("hasUrgent = %v, want %v", got, tt.want)
			}
		})
	}
}

// --- buildBody ---

func TestBuildBody(t *testing.T) {
	t.Run("out of stock item shows warning marker and units", func(t *testing.T) {
		items := []ReminderItem{{Name: "Aspirin", UnitsLeft: 2, DaysRemaining: 0}}
		body := buildBody(items, "http://example.com")

		if !strings.Contains(body, "OUT OF STOCK") {
			t.Errorf("expected OUT OF STOCK in body, got:\n%s", body)
		}

		if !strings.Contains(body, "Aspirin") {
			t.Errorf("expected medication name in body, got:\n%s", body)
		}

		if !strings.Contains(body, "2") {
			t.Errorf("expected units count in body, got:\n%s", body)
		}
	})

	t.Run("normal item shows days remaining and units", func(t *testing.T) {
		items := []ReminderItem{{Name: "Metformin", UnitsLeft: 10, DaysRemaining: 5}}
		body := buildBody(items, "http://example.com")

		if !strings.Contains(body, "5 days remaining") {
			t.Errorf("expected '5 days remaining' in body, got:\n%s", body)
		}

		if !strings.Contains(body, "10 units") {
			t.Errorf("expected '10 units' in body, got:\n%s", body)
		}
	})

	t.Run("appURL appears in body", func(t *testing.T) {
		items := []ReminderItem{{Name: "X", DaysRemaining: 1}}
		body := buildBody(items, "http://mediplan.example.com")

		if !strings.Contains(body, "http://mediplan.example.com") {
			t.Errorf("expected appURL in body, got:\n%s", body)
		}
	})

	t.Run("multiple items all appear", func(t *testing.T) {
		items := []ReminderItem{
			{Name: "Med A", UnitsLeft: 3, DaysRemaining: 0},
			{Name: "Med B", UnitsLeft: 14, DaysRemaining: 7},
		}
		body := buildBody(items, "http://example.com")

		if !strings.Contains(body, "Med A") {
			t.Errorf("expected Med A in body, got:\n%s", body)
		}

		if !strings.Contains(body, "Med B") {
			t.Errorf("expected Med B in body, got:\n%s", body)
		}
	})
}
