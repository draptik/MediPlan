package handlers

import (
	"testing"
	"time"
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
