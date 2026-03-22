package handlers

import (
	"strconv"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/draptik/mediplan/internal/db"
)

func numericOf(v float64) pgtype.Numeric {
	var n pgtype.Numeric
	_ = n.Scan("0")

	if err := n.Scan(floatToString(v)); err != nil {
		panic(err)
	}

	return n
}

func floatToString(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func medicationWith(supply, dose float64, updatedSecsAgo int, thresholdDays int32) db.Medication {
	return db.Medication{
		CurrentSupply:        numericOf(supply),
		DailyDose:            numericOf(dose),
		LastUpdated:          pgtype.Timestamptz{Time: time.Now().Add(-time.Duration(updatedSecsAgo) * time.Second), Valid: true},
		ReorderThresholdDays: thresholdDays,
	}
}

func TestDaysFromUnits(t *testing.T) {
	tests := []struct {
		name      string
		units     float64
		dailyDose float64
		want      float64
	}{
		{"standard", 100, 1, 100},
		{"half dose per day", 100, 0.5, 200},
		{"two per day", 100, 2, 50},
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

func TestMedicationStatus(t *testing.T) {
	tests := []struct {
		name      string
		days      float64
		threshold int32
		want      string
	}{
		{"ok: well above threshold", 30, 7, "ok"},
		{"warning: at threshold", 7, 7, "warning"},
		{"warning: below threshold", 3, 7, "warning"},
		{"critical: zero days", 0, 7, "critical"},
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

func TestUnitsRemaining(t *testing.T) {
	tests := []struct {
		name           string
		supply         float64
		dose           float64
		elapsedSeconds int
		wantApprox     float64
	}{
		{"just updated, no elapsed time", 100, 1, 0, 100},
		{"half day elapsed, 2/day dose", 100, 2, 43200, 99}, // 43200s = 12h = 0.5 day → used 1 unit
		{"supply fully consumed", 7, 1, 7*24*3600, 0},       // 7 days elapsed, 7 units → 0
		{"supply overconsumption floors at zero", 5, 1, 10*24*3600, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := medicationWith(tt.supply, tt.dose, tt.elapsedSeconds, 7)
			got := unitsRemaining(m)

			// Allow 0.01 tolerance for floating point / time precision
			diff := got - tt.wantApprox
			if diff < -0.01 || diff > 0.1 {
				t.Errorf("unitsRemaining() = %v, want ~%v", got, tt.wantApprox)
			}
		})
	}
}
