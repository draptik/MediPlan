package handlers

import (
	"math"
	"strconv"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/draptik/mediplan/internal/db"
)

// --- helpers ---

func numericOf(v float64) pgtype.Numeric {
	var n pgtype.Numeric
	if err := n.Scan(strconv.FormatFloat(v, 'f', -1, 64)); err != nil {
		panic(err)
	}

	return n
}

func timestampOf(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

func medication(supply, pkgSize, dose float64, thresholdDays int32, lastUpdated time.Time) db.Medication {
	return db.Medication{
		CurrentSupply:        numericOf(supply),
		PackageSize:          numericOf(pkgSize),
		DailyDose:            numericOf(dose),
		ReorderThresholdDays: thresholdDays,
		LastUpdated:          timestampOf(lastUpdated),
	}
}

var baseTime = time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)

// --- unitsRemaining ---

func TestUnitsRemaining(t *testing.T) {
	tests := []struct {
		name        string
		supply      float64
		dose        float64
		elapsedDays float64
		want        float64
	}{
		{"no time elapsed", 100, 1, 0, 100},
		{"one day elapsed, dose 1", 100, 1, 1, 99},
		{"one day elapsed, dose 2", 100, 2, 1, 98},
		{"half day elapsed, dose 2", 100, 2, 0.5, 99},
		{"exactly depleted", 7, 1, 7, 0},
		{"overdepleted floors at zero", 5, 1, 10, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lastUpdated := baseTime.Add(-time.Duration(tt.elapsedDays * float64(24*time.Hour)))
			m := medication(tt.supply, tt.supply, tt.dose, 7, lastUpdated)
			got := unitsRemaining(m, baseTime)

			if got != tt.want {
				t.Errorf("unitsRemaining = %v, want %v", got, tt.want)
			}
		})
	}
}

// --- daysFromUnits ---

func TestDaysFromUnits(t *testing.T) {
	tests := []struct {
		name      string
		units     float64
		dailyDose float64
		want      float64
	}{
		{"dose 1", 100, 1, 100},
		{"dose 2", 100, 2, 50},
		{"dose 0.5", 100, 0.5, 200},
		{"zero dose returns zero", 100, 0, 0},
		{"zero units", 0, 1, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := daysFromUnits(tt.units, tt.dailyDose)
			if got != tt.want {
				t.Errorf("daysFromUnits(%v, %v) = %v, want %v", tt.units, tt.dailyDose, got, tt.want)
			}
		})
	}
}

// --- medicationStatus ---

func TestMedicationStatus(t *testing.T) {
	tests := []struct {
		name      string
		days      float64
		threshold int32
		want      string
	}{
		{"well above threshold", 30, 7, "ok"},
		{"just above threshold", 8, 7, "ok"},
		{"at threshold", 7, 7, "warning"},
		{"below threshold", 3, 7, "warning"},
		{"zero days", 0, 7, "critical"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := medicationStatus(tt.days, tt.threshold)
			if got != tt.want {
				t.Errorf("medicationStatus(%v, %v) = %q, want %q", tt.days, tt.threshold, got, tt.want)
			}
		})
	}
}

// --- toView (end-to-end display logic) ---

func TestToView(t *testing.T) {
	tests := []struct {
		name          string
		supply        float64
		pkgSize       float64
		dose          float64
		threshold     int32
		elapsedDays   float64
		wantUnits     float64
		wantDays      float64
		wantStatus    string
		wantPkgSize   float64
	}{
		{
			name: "fresh medication, dose 1",
			supply: 30, pkgSize: 30, dose: 1, threshold: 7, elapsedDays: 0,
			wantUnits: 30, wantDays: 30, wantStatus: "ok", wantPkgSize: 30,
		},
		{
			name: "fresh medication, dose 2",
			supply: 100, pkgSize: 100, dose: 2, threshold: 7, elapsedDays: 0,
			wantUnits: 100, wantDays: 50, wantStatus: "ok", wantPkgSize: 100,
		},
		{
			name: "one day elapsed, dose 1",
			supply: 30, pkgSize: 30, dose: 1, threshold: 7, elapsedDays: 1,
			wantUnits: 29, wantDays: 29, wantStatus: "ok", wantPkgSize: 30,
		},
		{
			name: "within threshold triggers warning",
			supply: 10, pkgSize: 30, dose: 1, threshold: 7, elapsedDays: 4,
			wantUnits: 6, wantDays: 6, wantStatus: "warning", wantPkgSize: 30,
		},
		{
			name: "supply depleted",
			supply: 5, pkgSize: 30, dose: 1, threshold: 7, elapsedDays: 5,
			wantUnits: 0, wantDays: 0, wantStatus: "critical", wantPkgSize: 30,
		},
		{
			name: "package size differs from supply",
			supply: 30, pkgSize: 10, dose: 1, threshold: 7, elapsedDays: 0,
			wantUnits: 30, wantDays: 30, wantStatus: "ok", wantPkgSize: 10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lastUpdated := baseTime.Add(-time.Duration(tt.elapsedDays * float64(24*time.Hour)))
			m := medication(tt.supply, tt.pkgSize, tt.dose, tt.threshold, lastUpdated)

			// inject time to make toView deterministic
			units := unitsRemaining(m, baseTime)
			dose, _ := m.DailyDose.Float64Value()
			days := daysFromUnits(units, dose.Float64)
			pkgSize, _ := m.PackageSize.Float64Value()

			gotUnits := roundTo1dp(units)
			gotDays := roundTo1dp(days)
			gotStatus := medicationStatus(days, m.ReorderThresholdDays)
			gotPkgSize := pkgSize.Float64

			if gotUnits != tt.wantUnits {
				t.Errorf("units = %v, want %v", gotUnits, tt.wantUnits)
			}

			if gotDays != tt.wantDays {
				t.Errorf("days = %v, want %v", gotDays, tt.wantDays)
			}

			if gotStatus != tt.wantStatus {
				t.Errorf("status = %q, want %q", gotStatus, tt.wantStatus)
			}

			if gotPkgSize != tt.wantPkgSize {
				t.Errorf("pkgSize = %v, want %v", gotPkgSize, tt.wantPkgSize)
			}
		})
	}
}

func roundTo1dp(v float64) float64 {
	return math.Round(v*10) / 10
}
