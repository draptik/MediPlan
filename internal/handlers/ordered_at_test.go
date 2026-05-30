package handlers

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestParseOrderedAt(t *testing.T) {
	now := time.Date(2026, 5, 31, 14, 30, 0, 0, time.UTC)

	t.Run("blank clears the ordered date", func(t *testing.T) {
		got, err := parseOrderedAt("", now)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Valid {
			t.Errorf("Valid = true, want false for blank input")
		}
	})

	t.Run("whitespace is treated as blank", func(t *testing.T) {
		got, err := parseOrderedAt("   ", now)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Valid {
			t.Errorf("Valid = true, want false for whitespace input")
		}
	})

	t.Run("past date is stored at noon UTC", func(t *testing.T) {
		got, err := parseOrderedAt("2026-05-28", now)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !got.Valid {
			t.Fatal("Valid = false, want true for a past date")
		}
		want := time.Date(2026, 5, 28, 12, 0, 0, 0, time.UTC)
		if !got.Time.Equal(want) {
			t.Errorf("Time = %v, want %v", got.Time, want)
		}
		// Round-trips to the same calendar day when formatted.
		if s := got.Time.Format("2006-01-02"); s != "2026-05-28" {
			t.Errorf("formatted = %q, want 2026-05-28", s)
		}
	})

	t.Run("today is accepted", func(t *testing.T) {
		got, err := parseOrderedAt("2026-05-31", now)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !got.Valid {
			t.Error("Valid = false, want true for today's date")
		}
	})

	t.Run("future date is rejected", func(t *testing.T) {
		_, err := parseOrderedAt("2026-06-01", now)
		if err != errOrderedAtFuture {
			t.Errorf("err = %v, want errOrderedAtFuture", err)
		}
	})

	t.Run("malformed date is rejected", func(t *testing.T) {
		_, err := parseOrderedAt("not-a-date", now)
		if err != errOrderedAtInvalid {
			t.Errorf("err = %v, want errOrderedAtInvalid", err)
		}
	})
}

// TestEditFormData_SupplyPrefillPreservesDays guards the bug where editing the
// ordered date reset the dashboard's days-remaining: the Edit form must
// pre-fill the supply with the units remaining as of now (which toView shows),
// not the raw recorded supply. Saving re-anchors last_updated to now, so the
// two must agree for the displayed days to stay put.
func TestEditFormData_SupplyPrefillPreservesDays(t *testing.T) {
	now := time.Date(2026, 5, 31, 10, 0, 0, 0, time.UTC)

	// 30 units recorded 10 days ago, dose 1/day -> 20 remaining now.
	m := medication(30, 30, 1, 7, now.AddDate(0, 0, -10))

	data := editFormData(m, now)

	wantSupply := unitsRemaining(m, now)
	if wantSupply != 20 {
		t.Fatalf("precondition: unitsRemaining = %d, want 20", wantSupply)
	}

	if got := data["CurrentSupply"]; got != wantSupply {
		t.Errorf("CurrentSupply prefill = %v, want %d (remaining as of now, not raw 30)", got, wantSupply)
	}
}

func TestEditFormData_OrderedAtPrefill(t *testing.T) {
	now := time.Date(2026, 5, 31, 10, 0, 0, 0, time.UTC)

	t.Run("blank when never ordered", func(t *testing.T) {
		m := medication(30, 30, 1, 7, now)
		if got := editFormData(m, now)["OrderedAt"]; got != "" {
			t.Errorf("OrderedAt = %q, want empty", got)
		}
	})

	t.Run("formatted date when ordered", func(t *testing.T) {
		m := medication(30, 30, 1, 7, now)
		m.OrderedAt = pgtype.Timestamptz{Time: time.Date(2026, 5, 28, 12, 0, 0, 0, time.UTC), Valid: true}
		if got := editFormData(m, now)["OrderedAt"]; got != "2026-05-28" {
			t.Errorf("OrderedAt = %q, want 2026-05-28", got)
		}
	})
}
