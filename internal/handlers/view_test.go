package handlers

import (
	"bytes"
	"html/template"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/draptik/mediplan/internal/db"
)

var viewBaseTime = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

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

func TestToView_DaysAndStatus(t *testing.T) {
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
			lastUpdated := viewBaseTime.AddDate(0, 0, -tt.daysAgo)
			m := medication(tt.supply, tt.supply, tt.dose, tt.threshold, lastUpdated)

			v := toView(m, viewBaseTime)

			if v.DaysRemaining != tt.wantDays {
				t.Errorf("DaysRemaining = %d, want %d", v.DaysRemaining, tt.wantDays)
			}

			if v.Status != tt.wantStatus {
				t.Errorf("Status = %q, want %q", v.Status, tt.wantStatus)
			}
		})
	}
}

func TestToView_UnitsAndPackageSize(t *testing.T) {
	m := medication(30, 90, 1, 7, viewBaseTime)

	v := toView(m, viewBaseTime)

	if v.UnitsRemaining != 30 {
		t.Errorf("UnitsRemaining = %d, want 30", v.UnitsRemaining)
	}

	if v.PackageSize != 90 {
		t.Errorf("PackageSize = %d, want 90", v.PackageSize)
	}
}

func TestToView_Dates(t *testing.T) {
	t.Run("expiration date is now plus days remaining", func(t *testing.T) {
		// 30 units, dose 1/day, last updated today → 30 days remaining
		m := medication(30, 30, 1, 7, viewBaseTime)

		v := toView(m, viewBaseTime)

		want := viewBaseTime.AddDate(0, 0, 30)
		if !v.ExpirationDate.Equal(want) {
			t.Errorf("ExpirationDate = %v, want %v", v.ExpirationDate, want)
		}
	})

	t.Run("threshold date is expiration minus reorder threshold", func(t *testing.T) {
		// 30 days remaining, threshold 7 → threshold date = now + 23 days
		m := medication(30, 30, 1, 7, viewBaseTime)

		v := toView(m, viewBaseTime)

		want := viewBaseTime.AddDate(0, 0, 23)
		if !v.ThresholdDate.Equal(want) {
			t.Errorf("ThresholdDate = %v, want %v", v.ThresholdDate, want)
		}
	})

	t.Run("expiration date in the past when already depleted", func(t *testing.T) {
		// 3 units, dose 1/day, last updated 3 days ago → 0 days remaining
		m := medication(3, 3, 1, 7, viewBaseTime.AddDate(0, 0, -3))

		v := toView(m, viewBaseTime)

		// 0 days remaining → expiration is today
		want := viewBaseTime.AddDate(0, 0, 0)
		if !v.ExpirationDate.Equal(want) {
			t.Errorf("ExpirationDate = %v, want %v", v.ExpirationDate, want)
		}
	})

	t.Run("threshold date in the past when already at warning", func(t *testing.T) {
		// 10 units, dose 1/day, last updated 3 days ago → 7 days remaining, threshold 7
		m := medication(10, 10, 1, 7, viewBaseTime.AddDate(0, 0, -3))

		v := toView(m, viewBaseTime)

		// 7 days remaining, threshold 7 → threshold date = now + 0 days = today
		want := viewBaseTime.AddDate(0, 0, 0)
		if !v.ThresholdDate.Equal(want) {
			t.Errorf("ThresholdDate = %v, want %v", v.ThresholdDate, want)
		}
	})
}

func view(name, status string, days int) MedicationView {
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
				view("OkMed", "ok", 30),
				view("WarnMed", "warning", 5),
				view("CritMed", "critical", 0),
			},
			want: []string{"CritMed", "WarnMed", "OkMed"},
		},
		{
			name: "same status sorted by days ascending",
			input: []MedicationView{
				view("Med30", "warning", 30),
				view("Med5", "warning", 5),
				view("Med10", "warning", 10),
			},
			want: []string{"Med5", "Med10", "Med30"},
		},
		{
			name: "same status and days sorted by name",
			input: []MedicationView{
				view("Zinc", "ok", 20),
				view("Aspirin", "ok", 20),
				view("Melatonin", "ok", 20),
			},
			want: []string{"Aspirin", "Melatonin", "Zinc"},
		},
		{
			name: "status beats days — critical with many days comes before ok with few days",
			input: []MedicationView{
				view("OkLow", "ok", 1),
				view("CritHigh", "critical", 100),
			},
			want: []string{"CritHigh", "OkLow"},
		},
		{
			name: "stable sort preserves original order for equal entries",
			input: []MedicationView{
				view("Alpha", "ok", 10),
				view("Alpha", "ok", 10),
			},
			want: []string{"Alpha", "Alpha"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sortMedicationViews(tt.input)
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

func TestToView_Snoozed(t *testing.T) {
	t.Run("not snoozed when OrderedAt is zero", func(t *testing.T) {
		m := medication(30, 30, 1, 7, viewBaseTime)
		// OrderedAt is zero value (Valid: false)

		v := toView(m, viewBaseTime)

		if v.Snoozed {
			t.Error("Snoozed = true, want false when OrderedAt not set")
		}
	})

	t.Run("snoozed when ordered 1 day ago", func(t *testing.T) {
		m := medication(30, 30, 1, 7, viewBaseTime)
		m.OrderedAt = orderedAt(viewBaseTime.Add(-24 * time.Hour))

		v := toView(m, viewBaseTime)

		if !v.Snoozed {
			t.Error("Snoozed = false, want true when ordered 1 day ago")
		}
	})

	t.Run("not snoozed when ordered 8 days ago", func(t *testing.T) {
		m := medication(30, 30, 1, 7, viewBaseTime)
		m.OrderedAt = orderedAt(viewBaseTime.Add(-8 * 24 * time.Hour))

		v := toView(m, viewBaseTime)

		if v.Snoozed {
			t.Error("Snoozed = true, want false when ordered 8 days ago")
		}
	})

	t.Run("snoozed exactly at 7-day boundary", func(t *testing.T) {
		m := medication(30, 30, 1, 7, viewBaseTime)
		m.OrderedAt = orderedAt(viewBaseTime.Add(-7 * 24 * time.Hour))

		v := toView(m, viewBaseTime)

		if v.Snoozed {
			t.Error("Snoozed = true, want false at exactly 7 days (boundary is exclusive)")
		}
	})
}

func renderDashboard(t *testing.T, views []MedicationView) string {
	t.Helper()
	t.Chdir("../..")
	tmpl, err := template.ParseFiles("templates/base.html", "templates/dashboard.html")
	if err != nil {
		t.Fatalf("parse templates: %v", err)
	}
	data := struct {
		Medications []MedicationView
		DebugMode   bool
	}{Medications: views}
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "base.html", data); err != nil {
		t.Fatalf("execute template: %v", err)
	}
	return buf.String()
}

func TestDashboard_OrderedButtonRendering(t *testing.T) {
	base := medication(30, 30, 1, 7, viewBaseTime)

	t.Run("not snoozed: shows cart icon and Order button on mobile", func(t *testing.T) {
		v := toView(base, viewBaseTime)
		html := renderDashboard(t, []MedicationView{v})

		if !strings.Contains(html, `href="#icon-cart"`) {
			t.Error("expected #icon-cart use when not snoozed")
		}
		if strings.Contains(html, `href="#icon-hourglass"`) {
			t.Error("unexpected #icon-hourglass use when not snoozed")
		}
		if !strings.Contains(html, ">Order<") {
			t.Error("expected mobile button text 'Order' when not snoozed")
		}
		if !strings.Contains(html, "visibility:hidden") {
			t.Error("expected '— ordered' text to be hidden when not snoozed")
		}
		if strings.Contains(html, "Ordered 20") {
			t.Error("expected ordered date not to appear in tooltip when not snoozed")
		}
	})

	t.Run("snoozed: shows hourglass icon and Ordered button on mobile", func(t *testing.T) {
		m := base
		m.OrderedAt = orderedAt(viewBaseTime.Add(-24 * time.Hour))
		v := toView(m, viewBaseTime)
		html := renderDashboard(t, []MedicationView{v})

		if !strings.Contains(html, `href="#icon-hourglass"`) {
			t.Error("expected #icon-hourglass use when snoozed")
		}
		if strings.Contains(html, `href="#icon-cart"`) {
			t.Error("unexpected #icon-cart use when snoozed")
		}
		if !strings.Contains(html, "Ordered ⏳") {
			t.Error("expected mobile button text 'Ordered ⏳' when snoozed")
		}
		if strings.Contains(html, "visibility:hidden") {
			t.Error("expected '— ordered' text to be visible when snoozed")
		}
		if !strings.Contains(html, "Ordered 20") {
			t.Error("expected ordered date in tooltip when snoozed")
		}
	})
}
