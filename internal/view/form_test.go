package view

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestNewMedicationForm(t *testing.T) {
	f := NewMedicationForm()

	if f.Title != "Add Medication" {
		t.Errorf("Title = %q, want 'Add Medication'", f.Title)
	}
	if f.Threshold != "7" {
		t.Errorf("Threshold = %q, want default '7'", f.Threshold)
	}
	if f.ID != 0 {
		t.Errorf("ID = %d, want 0 (add form)", f.ID)
	}
	if f.Name != "" || f.PackageSize != "" || f.CurrentSupply != "" {
		t.Errorf("expected blank fields, got Name=%q PackageSize=%q CurrentSupply=%q", f.Name, f.PackageSize, f.CurrentSupply)
	}
}

// TestEditMedicationForm_SupplyPrefillIsRemaining guards the bug where editing
// reset the dashboard's days-remaining: the supply field must be pre-filled
// with units remaining as of now, not the raw recorded value.
func TestEditMedicationForm_SupplyPrefillIsRemaining(t *testing.T) {
	now := time.Date(2026, 5, 31, 10, 0, 0, 0, time.UTC)

	// 30 units recorded 10 days ago, dose 1/day -> 20 remaining now.
	m := medication(30, 30, 1, 7, now.AddDate(0, 0, -10))

	f := EditMedicationForm(m, now)

	if f.Title != "Edit Medication" {
		t.Errorf("Title = %q, want 'Edit Medication'", f.Title)
	}
	if f.CurrentSupply != "20" {
		t.Errorf("CurrentSupply = %q, want '20' (remaining, not raw 30)", f.CurrentSupply)
	}
	if f.PackageSize != "30" {
		t.Errorf("PackageSize = %q, want '30'", f.PackageSize)
	}
	if f.Threshold != "7" {
		t.Errorf("Threshold = %q, want '7'", f.Threshold)
	}
}

func TestEditMedicationForm_OrderedAtPrefill(t *testing.T) {
	now := time.Date(2026, 5, 31, 10, 0, 0, 0, time.UTC)

	t.Run("blank when never ordered", func(t *testing.T) {
		m := medication(30, 30, 1, 7, now)
		if got := EditMedicationForm(m, now).OrderedAt; got != "" {
			t.Errorf("OrderedAt = %q, want empty", got)
		}
	})

	t.Run("formatted date when ordered", func(t *testing.T) {
		m := medication(30, 30, 1, 7, now)
		m.OrderedAt = pgtype.Timestamptz{Time: time.Date(2026, 5, 28, 12, 0, 0, 0, time.UTC), Valid: true}
		if got := EditMedicationForm(m, now).OrderedAt; got != "2026-05-28" {
			t.Errorf("OrderedAt = %q, want 2026-05-28", got)
		}
	})
}

func TestFormFromInput_PreservesValuesAndError(t *testing.T) {
	now := time.Date(2026, 5, 31, 10, 0, 0, 0, time.UTC)
	in := MedicationFormInput{
		Name:          "MedA",
		PackageSize:   "abc", // invalid on purpose; must survive unchanged
		DailyDose:     "1",
		Threshold:     "7",
		Notes:         "n",
		CurrentSupply: "5",
		OrderedAt:     "2026-05-30",
	}

	edit := EditFormFromInput(42, in, now).WithError("bad input")

	if edit.Title != "Edit Medication" || edit.ID != 42 {
		t.Errorf("Title/ID = %q/%d, want 'Edit Medication'/42", edit.Title, edit.ID)
	}
	if edit.PackageSize != "abc" || edit.CurrentSupply != "5" || edit.OrderedAt != "2026-05-30" {
		t.Errorf("submitted values not preserved: %+v", edit)
	}
	if edit.Error != "bad input" {
		t.Errorf("Error = %q, want 'bad input'", edit.Error)
	}
	if edit.Today != "2026-05-31" {
		t.Errorf("Today = %q, want 2026-05-31", edit.Today)
	}

	add := AddFormFromInput(in, now)
	if add.Title != "Add Medication" || add.ID != 0 {
		t.Errorf("add Title/ID = %q/%d, want 'Add Medication'/0", add.Title, add.ID)
	}
}
