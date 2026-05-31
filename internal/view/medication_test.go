package view

import (
	"strconv"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/draptik/mediplan/internal/db"
)

var baseTime = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

// numericOf converts an int to a valid pgtype.Numeric.
func numericOf(v int) pgtype.Numeric {
	var n pgtype.Numeric
	if err := n.Scan(strconv.Itoa(v)); err != nil {
		panic(err)
	}

	return n
}

// medication builds a db.Medication with the given fields for use in tests.
func medication(supply, pkgSize, dose int, thresholdDays int32, lastUpdated time.Time) db.Medication {
	return db.Medication{
		CurrentSupply:        numericOf(supply),
		PackageSize:          numericOf(pkgSize),
		DailyDose:            numericOf(dose),
		ReorderThresholdDays: thresholdDays,
		LastUpdated:          pgtype.Timestamptz{Time: lastUpdated, Valid: true},
	}
}

// orderedAt returns a Timestamptz set to the given time.
func orderedAt(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

func TestBuildMedicationView_DaysAndStatus(t *testing.T) {
	tests := []struct {
		name       string
		supply     int
		dose       int
		threshold  int32
		daysAgo    int
		wantDays   int
		wantStatus string
	}{
		{
			name:   "ok: plenty of supply",
			supply: 30, dose: 1, threshold: 7, daysAgo: 0,
			wantDays: 30, wantStatus: "ok",
		},
		{
			name:   "warning: at threshold",
			supply: 10, dose: 1, threshold: 7, daysAgo: 3,
			wantDays: 7, wantStatus: "warning",
		},
		{
			name:   "critical: supply depleted",
			supply: 3, dose: 1, threshold: 7, daysAgo: 3,
			wantDays: 0, wantStatus: "critical",
		},
		{
			name:   "higher dose depletes faster",
			supply: 20, dose: 2, threshold: 7, daysAgo: 5,
			wantDays: 5, wantStatus: "warning",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lastUpdated := baseTime.AddDate(0, 0, -tt.daysAgo)
			m := medication(tt.supply, tt.supply, tt.dose, tt.threshold, lastUpdated)

			v := BuildMedicationView(m, baseTime)

			if v.DaysRemaining != tt.wantDays {
				t.Errorf("DaysRemaining = %d, want %d", v.DaysRemaining, tt.wantDays)
			}

			if v.Status != tt.wantStatus {
				t.Errorf("Status = %q, want %q", v.Status, tt.wantStatus)
			}
		})
	}
}

func TestBuildMedicationView_StatusLabel(t *testing.T) {
	tests := []struct {
		supply, dose int
		daysAgo      int
		wantLabel    string
	}{
		{supply: 30, dose: 1, daysAgo: 0, wantLabel: "🟢 OK"},
		{supply: 10, dose: 1, daysAgo: 3, wantLabel: "🟡 Reorder"},
		{supply: 3, dose: 1, daysAgo: 3, wantLabel: "🔴 Out"},
	}

	for _, tt := range tests {
		t.Run(tt.wantLabel, func(t *testing.T) {
			m := medication(tt.supply, tt.supply, tt.dose, 7, baseTime.AddDate(0, 0, -tt.daysAgo))
			if got := BuildMedicationView(m, baseTime).StatusLabel; got != tt.wantLabel {
				t.Errorf("StatusLabel = %q, want %q", got, tt.wantLabel)
			}
		})
	}
}

func TestBuildMedicationView_OrderButton(t *testing.T) {
	t.Run("not ordered: cart, Order, mark tooltip, no class", func(t *testing.T) {
		m := medication(30, 30, 1, 7, baseTime)
		b := BuildMedicationView(m, baseTime).OrderButton

		if b.Icon != "#icon-cart" {
			t.Errorf("Icon = %q, want #icon-cart", b.Icon)
		}
		if b.Label != "Order" {
			t.Errorf("Label = %q, want Order", b.Label)
		}
		if b.Tooltip != "Mark as ordered" {
			t.Errorf("Tooltip = %q, want 'Mark as ordered'", b.Tooltip)
		}
		if b.Class != "" {
			t.Errorf("Class = %q, want empty", b.Class)
		}
	})

	t.Run("ordered: hourglass, Ordered, dated tooltip, ordered class", func(t *testing.T) {
		m := medication(30, 30, 1, 7, baseTime)
		m.OrderedAt = orderedAt(time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC).Add(-24 * time.Hour))
		b := BuildMedicationView(m, baseTime).OrderButton

		if b.Icon != "#icon-hourglass" {
			t.Errorf("Icon = %q, want #icon-hourglass", b.Icon)
		}
		if b.Label != "Ordered ⏳" {
			t.Errorf("Label = %q, want 'Ordered ⏳'", b.Label)
		}
		if b.Tooltip != "Ordered 2025-12-31 — waiting for delivery" {
			t.Errorf("Tooltip = %q, want dated tooltip", b.Tooltip)
		}
		if b.Class != "action-btn-ordered" {
			t.Errorf("Class = %q, want action-btn-ordered", b.Class)
		}
	})
}

func TestBuildMedicationView_LabelsAndDates(t *testing.T) {
	// 30 units, dose 1/day, last updated today -> 30 days remaining.
	m := medication(30, 90, 1, 7, baseTime)

	v := BuildMedicationView(m, baseTime)

	if v.UnitsRemaining != 30 {
		t.Errorf("UnitsRemaining = %d, want 30", v.UnitsRemaining)
	}
	if v.PackageSize != 90 {
		t.Errorf("PackageSize = %d, want 90", v.PackageSize)
	}
	if v.RefillLabel != "Refill (+90 units)" {
		t.Errorf("RefillLabel = %q, want 'Refill (+90 units)'", v.RefillLabel)
	}
	if v.ExpirationDateLabel != "2026-01-31" {
		t.Errorf("ExpirationDateLabel = %q, want 2026-01-31", v.ExpirationDateLabel)
	}
	if v.ThresholdDateLabel != "2026-01-24" {
		t.Errorf("ThresholdDateLabel = %q, want 2026-01-24", v.ThresholdDateLabel)
	}
}

func TestBuildMedicationView_Dates(t *testing.T) {
	t.Run("expiration date is now plus days remaining", func(t *testing.T) {
		m := medication(30, 30, 1, 7, baseTime)

		v := BuildMedicationView(m, baseTime)

		want := baseTime.AddDate(0, 0, 30)
		if !v.ExpirationDate.Equal(want) {
			t.Errorf("ExpirationDate = %v, want %v", v.ExpirationDate, want)
		}
	})

	t.Run("threshold date is expiration minus reorder threshold", func(t *testing.T) {
		m := medication(30, 30, 1, 7, baseTime)

		v := BuildMedicationView(m, baseTime)

		want := baseTime.AddDate(0, 0, 23)
		if !v.ThresholdDate.Equal(want) {
			t.Errorf("ThresholdDate = %v, want %v", v.ThresholdDate, want)
		}
	})
}

func TestBuildMedicationView_Snoozed(t *testing.T) {
	t.Run("not snoozed when OrderedAt is zero", func(t *testing.T) {
		m := medication(30, 30, 1, 7, baseTime)

		if BuildMedicationView(m, baseTime).Snoozed {
			t.Error("Snoozed = true, want false when OrderedAt not set")
		}
	})

	t.Run("snoozed when ordered 1 day ago", func(t *testing.T) {
		m := medication(30, 30, 1, 7, baseTime)
		m.OrderedAt = orderedAt(baseTime.Add(-24 * time.Hour))

		if !BuildMedicationView(m, baseTime).Snoozed {
			t.Error("Snoozed = false, want true when ordered 1 day ago")
		}
	})

	t.Run("not snoozed when ordered 8 days ago", func(t *testing.T) {
		m := medication(30, 30, 1, 7, baseTime)
		m.OrderedAt = orderedAt(baseTime.Add(-8 * 24 * time.Hour))

		if BuildMedicationView(m, baseTime).Snoozed {
			t.Error("Snoozed = true, want false when ordered 8 days ago")
		}
	})

	t.Run("not snoozed exactly at 7-day boundary", func(t *testing.T) {
		m := medication(30, 30, 1, 7, baseTime)
		m.OrderedAt = orderedAt(baseTime.Add(-7 * 24 * time.Hour))

		if BuildMedicationView(m, baseTime).Snoozed {
			t.Error("Snoozed = true, want false at exactly 7 days (boundary is exclusive)")
		}
	})
}

func mkView(name, status string, days int) MedicationView {
	return MedicationView{
		Medication:    db.Medication{Name: name},
		Status:        status,
		DaysRemaining: days,
	}
}

func names(views []MedicationView) []string {
	out := make([]string, len(views))
	for i, v := range views {
		out[i] = v.Name
	}
	return out
}

func TestSortMedicationViews(t *testing.T) {
	tests := []struct {
		name  string
		input []MedicationView
		want  []string
	}{
		{
			name: "critical before warning before ok",
			input: []MedicationView{
				mkView("OkMed", "ok", 30),
				mkView("WarnMed", "warning", 5),
				mkView("CritMed", "critical", 0),
			},
			want: []string{"CritMed", "WarnMed", "OkMed"},
		},
		{
			name: "same status sorted by days ascending",
			input: []MedicationView{
				mkView("Med30", "warning", 30),
				mkView("Med5", "warning", 5),
				mkView("Med10", "warning", 10),
			},
			want: []string{"Med5", "Med10", "Med30"},
		},
		{
			name: "same status and days sorted by name",
			input: []MedicationView{
				mkView("Zinc", "ok", 20),
				mkView("Aspirin", "ok", 20),
				mkView("Melatonin", "ok", 20),
			},
			want: []string{"Aspirin", "Melatonin", "Zinc"},
		},
		{
			name: "status beats days — critical with many days comes before ok with few days",
			input: []MedicationView{
				mkView("OkLow", "ok", 1),
				mkView("CritHigh", "critical", 100),
			},
			want: []string{"CritHigh", "OkLow"},
		},
		{
			name: "stable sort preserves original order for equal entries",
			input: []MedicationView{
				mkView("Alpha", "ok", 10),
				mkView("Alpha", "ok", 10),
			},
			want: []string{"Alpha", "Alpha"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			SortMedicationViews(tt.input)
			got := names(tt.input)

			if len(got) != len(tt.want) {
				t.Fatalf("len = %d, want %d", len(got), len(tt.want))
			}

			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("position %d: got %q, want %q (full order: %v)", i, got[i], tt.want[i], got)
					break
				}
			}
		})
	}
}
