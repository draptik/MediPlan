package supply

import (
	"strconv"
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

func medication(supply, pkgSize, dose int, thresholdDays int32, lastUpdated time.Time) db.Medication {
	return db.Medication{
		CurrentSupply:        numericOf(supply),
		PackageSize:          numericOf(pkgSize),
		DailyDose:            numericOf(dose),
		ReorderThresholdDays: thresholdDays,
		LastUpdated:          timestampOf(lastUpdated),
	}
}

var baseTime = time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)

// daysAgo returns a time exactly N whole days before baseTime,
// with a different time-of-day to verify we only count whole days.
func daysAgo(n int) time.Time {
	return baseTime.AddDate(0, 0, -n).Add(3 * time.Hour) // +3h offset: should not affect day count
}

// --- UnitsRemaining ---

func TestUnitsRemaining(t *testing.T) {
	tests := []struct {
		name        string
		supply      int
		dose        int
		elapsedDays int
		want        int
	}{
		{"no time elapsed", 100, 1, 0, 100},
		{"one day elapsed, dose 1", 100, 1, 1, 99},
		{"one day elapsed, dose 2", 100, 2, 1, 98},
		{"two days elapsed, dose 3", 30, 3, 2, 24},
		{"exactly depleted", 7, 1, 7, 0},
		{"overdepleted floors at zero", 5, 1, 10, 0},
		{"zero dose returns zero", 100, 0, 0, 0},
		{"time-of-day offset does not affect day count", 30, 1, 1, 29},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := medication(tt.supply, tt.supply, tt.dose, 7, daysAgo(tt.elapsedDays))
			got := UnitsRemaining(m, baseTime)

			if got != tt.want {
				t.Errorf("UnitsRemaining = %d, want %d", got, tt.want)
			}
		})
	}
}

// A last_updated ahead of now (clock skew between database and app) must not
// project more units than were recorded.
func TestUnitsRemaining_LastUpdatedInFutureKeepsRecordedSupply(t *testing.T) {
	m := medication(30, 30, 1, 7, baseTime.AddDate(0, 0, 2))

	if got := UnitsRemaining(m, baseTime); got != 30 {
		t.Errorf("UnitsRemaining = %d, want 30", got)
	}
}

func TestUnitsRemaining_InvalidSupply(t *testing.T) {
	m := db.Medication{
		CurrentSupply: pgtype.Numeric{Valid: false},
		DailyDose:     numericOf(1),
		LastUpdated:   timestampOf(baseTime),
	}

	if got := UnitsRemaining(m, baseTime); got != 0 {
		t.Errorf("UnitsRemaining with invalid supply = %d, want 0", got)
	}
}

func TestUnitsRemaining_InvalidDose(t *testing.T) {
	m := db.Medication{
		CurrentSupply: numericOf(100),
		DailyDose:     pgtype.Numeric{Valid: false},
		LastUpdated:   timestampOf(baseTime),
	}

	if got := UnitsRemaining(m, baseTime); got != 0 {
		t.Errorf("UnitsRemaining with invalid dose = %d, want 0", got)
	}
}

// --- DaysFromUnits ---

func TestDaysFromUnits(t *testing.T) {
	tests := []struct {
		name      string
		units     int
		dailyDose int
		want      int
	}{
		{"dose 1", 30, 1, 30},
		{"dose 2", 30, 2, 15},
		{"dose 3, rounds down", 10, 3, 3},
		{"zero dose returns zero", 100, 0, 0},
		{"zero units", 0, 1, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DaysFromUnits(tt.units, tt.dailyDose)

			if got != tt.want {
				t.Errorf("DaysFromUnits(%d, %d) = %d, want %d", tt.units, tt.dailyDose, got, tt.want)
			}
		})
	}
}

// --- MedicationStatus ---

func TestMedicationStatus(t *testing.T) {
	tests := []struct {
		name      string
		days      int
		threshold int32
		want      Status
	}{
		{"well above threshold", 30, 7, "ok"},
		{"just above threshold", 8, 7, "ok"},
		{"at threshold", 7, 7, "warning"},
		{"below threshold", 3, 7, "warning"},
		{"zero days", 0, 7, "critical"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MedicationStatus(tt.days, tt.threshold)

			if got != tt.want {
				t.Errorf("MedicationStatus(%d, %d) = %q, want %q", tt.days, tt.threshold, got, tt.want)
			}
		})
	}
}

// --- combined ---

func TestSupplyCalculation(t *testing.T) {
	tests := []struct {
		name        string
		supply      int
		dose        int
		threshold   int32
		elapsedDays int
		wantUnits   int
		wantDays    int
		wantStatus  Status
	}{
		{
			name:   "fresh stock, no consumption",
			supply: 30, dose: 1, threshold: 7, elapsedDays: 0,
			wantUnits: 30, wantDays: 30, wantStatus: "ok",
		},
		{
			name:   "after one day",
			supply: 30, dose: 1, threshold: 7, elapsedDays: 1,
			wantUnits: 29, wantDays: 29, wantStatus: "ok",
		},
		{
			name:   "within warning threshold",
			supply: 10, dose: 1, threshold: 7, elapsedDays: 4,
			wantUnits: 6, wantDays: 6, wantStatus: "warning",
		},
		{
			name:   "exactly at threshold boundary",
			supply: 14, dose: 1, threshold: 7, elapsedDays: 7,
			wantUnits: 7, wantDays: 7, wantStatus: "warning",
		},
		{
			name:   "supply depleted",
			supply: 5, dose: 1, threshold: 7, elapsedDays: 5,
			wantUnits: 0, wantDays: 0, wantStatus: "critical",
		},
		{
			name:   "higher dose depletes faster",
			supply: 30, dose: 3, threshold: 7, elapsedDays: 10,
			wantUnits: 0, wantDays: 0, wantStatus: "critical",
		},
		{
			name:   "time-of-day shift must not change result",
			supply: 30, dose: 1, threshold: 7, elapsedDays: 1,
			wantUnits: 29, wantDays: 29, wantStatus: "ok",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := medication(tt.supply, tt.supply, tt.dose, tt.threshold, daysAgo(tt.elapsedDays))

			units := UnitsRemaining(m, baseTime)
			days := DaysFromUnits(units, tt.dose)
			status := MedicationStatus(days, tt.threshold)

			if units != tt.wantUnits {
				t.Errorf("units = %d, want %d", units, tt.wantUnits)
			}

			if days != tt.wantDays {
				t.Errorf("days = %d, want %d", days, tt.wantDays)
			}

			if status != tt.wantStatus {
				t.Errorf("status = %q, want %q", status, tt.wantStatus)
			}
		})
	}
}
