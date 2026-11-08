package view

import (
	"strconv"
	"time"

	"github.com/draptik/mediplan/internal/db"
	"github.com/draptik/mediplan/internal/supply"
)

const defaultThresholdDays = 7

// MedicationFormView is the data for the add/edit medication form template.
// Numeric fields are strings so an empty value renders as a blank input (on
// add) and submitted values survive a validation error unchanged.
type MedicationFormView struct {
	Title         string
	ID            int64 // 0 on the add form
	Name          string
	PackageSize   string
	DailyDose     string
	Threshold     string
	Notes         string
	CurrentSupply string
	OrderedAt     string // "2006-01-02" or "" when not ordered
	Today         string
	Error         string
}

// MedicationFormInput holds the raw, unparsed form fields as submitted, used to
// re-render a form (preserving the user's entries) after a validation error.
type MedicationFormInput struct {
	Name          string
	PackageSize   string
	DailyDose     string
	Threshold     string
	Notes         string
	CurrentSupply string
	OrderedAt     string
}

// NewMedicationForm returns an empty form for adding a medication, with the
// default reorder threshold pre-filled.
func NewMedicationForm() MedicationFormView {
	return MedicationFormView{
		Title:     "Add Medication",
		Threshold: strconv.Itoa(defaultThresholdDays),
	}
}

// EditMedicationForm returns a form pre-filled from med for editing.
//
// CurrentSupply is the units remaining as of now, not the raw recorded value:
// saving the form re-anchors last_updated to now (via UpdateMedication), so using
// the remaining count keeps the dashboard's days-remaining unchanged when other
// fields (e.g. the ordered date) are edited without touching the supply.
func EditMedicationForm(med db.Medication, now time.Time) MedicationFormView {
	pkgSize, _ := med.PackageSize.Float64Value()
	dose, _ := med.DailyDose.Float64Value()

	orderedAt := ""
	if med.OrderedAt.Valid {
		orderedAt = med.OrderedAt.Time.Format(dateLayout)
	}

	return MedicationFormView{
		Title:         "Edit Medication",
		ID:            med.ID,
		Name:          med.Name,
		PackageSize:   strconv.Itoa(int(pkgSize.Float64)),
		DailyDose:     strconv.Itoa(int(dose.Float64)),
		Threshold:     strconv.Itoa(int(med.ReorderThresholdDays)),
		Notes:         med.Notes,
		CurrentSupply: strconv.Itoa(supply.UnitsRemaining(med, now)),
		OrderedAt:     orderedAt,
		Today:         now.Format(dateLayout),
	}
}

// AddFormFromInput re-renders the add form preserving the submitted values.
func AddFormFromInput(in MedicationFormInput, now time.Time) MedicationFormView {
	return formFromInput("Add Medication", 0, in, now)
}

// EditFormFromInput re-renders the edit form preserving the submitted values.
func EditFormFromInput(id int64, in MedicationFormInput, now time.Time) MedicationFormView {
	return formFromInput("Edit Medication", id, in, now)
}

func formFromInput(title string, id int64, in MedicationFormInput, now time.Time) MedicationFormView {
	return MedicationFormView{
		Title:         title,
		ID:            id,
		Name:          in.Name,
		PackageSize:   in.PackageSize,
		DailyDose:     in.DailyDose,
		Threshold:     in.Threshold,
		Notes:         in.Notes,
		CurrentSupply: in.CurrentSupply,
		OrderedAt:     in.OrderedAt,
		Today:         now.Format(dateLayout),
	}
}

// WithError returns a copy of the form with the error message set.
func (f MedicationFormView) WithError(msg string) MedicationFormView {
	f.Error = msg
	return f
}
