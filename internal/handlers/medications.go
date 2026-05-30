// Package handlers contains the HTTP handler functions for MediPlan.
package handlers

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/draptik/mediplan/internal/db"
)

var statusOrder = map[string]int{"critical": 0, "warning": 1, "ok": 2}

var (
	errOrderedAtInvalid = errors.New("ordered date must be a valid date")
	errOrderedAtFuture  = errors.New("ordered date cannot be in the future")
)

func sortMedicationViews(views []MedicationView) {
	slices.SortStableFunc(views, func(a, b MedicationView) int {
		if d := statusOrder[a.Status] - statusOrder[b.Status]; d != 0 {
			return d
		}
		if d := a.DaysRemaining - b.DaysRemaining; d != 0 {
			return d
		}
		if a.Name < b.Name {
			return -1
		}
		if a.Name > b.Name {
			return 1
		}
		return 0
	})
}

type MedicationHandler struct {
	queries   *db.Queries
	debugMode bool
}

func NewMedicationHandler(queries *db.Queries, debugMode bool) *MedicationHandler {
	return &MedicationHandler{queries: queries, debugMode: debugMode}
}

type MedicationView struct {
	db.Medication
	DaysRemaining      int
	UnitsRemaining     int
	PackageSize        int    // shadows db.Medication.PackageSize
	CurrentSupply      int    // shadows db.Medication.CurrentSupply
	Status             string // "ok", "warning", "critical"
	Snoozed            bool
	ExpirationDate     time.Time
	ThresholdDate      time.Time
	OrderedAtFormatted string // empty when not ordered
}

func toView(m db.Medication, now time.Time) MedicationView {
	units := unitsRemaining(m, now)
	dose, _ := m.DailyDose.Float64Value()
	days := daysFromUnits(units, int(dose.Float64))
	pkgSize, _ := m.PackageSize.Float64Value()
	supply, _ := m.CurrentSupply.Float64Value()

	snoozed := m.OrderedAt.Valid &&
		now.Sub(m.OrderedAt.Time) < 7*24*time.Hour

	orderedAtFormatted := ""
	if m.OrderedAt.Valid {
		orderedAtFormatted = m.OrderedAt.Time.Format("2006-01-02")
	}

	return MedicationView{
		Medication:         m,
		DaysRemaining:      days,
		UnitsRemaining:     units,
		PackageSize:        int(pkgSize.Float64),
		CurrentSupply:      int(supply.Float64),
		Status:             medicationStatus(days, m.ReorderThresholdDays),
		Snoozed:            snoozed,
		ExpirationDate:     now.AddDate(0, 0, days),
		ThresholdDate:      now.AddDate(0, 0, days-int(m.ReorderThresholdDays)),
		OrderedAtFormatted: orderedAtFormatted,
	}
}

func (h *MedicationHandler) Dashboard(w http.ResponseWriter, r *http.Request) {
	meds, err := h.queries.ListMedications(context.Background())
	if err != nil {
		http.Error(w, "failed to load medications", http.StatusInternalServerError)
		return
	}

	now := time.Now()
	views := make([]MedicationView, len(meds))
	for i, m := range meds {
		views[i] = toView(m, now)
	}

	sortMedicationViews(views)

	render(w, "dashboard", map[string]any{
		"Medications": views,
		"DebugMode":   h.debugMode,
	})
}

func (h *MedicationHandler) AddPage(w http.ResponseWriter, r *http.Request) {
	render(w, "medication_form", map[string]any{
		"Title": "Add Medication",
	})
}

func (h *MedicationHandler) Add(w http.ResponseWriter, r *http.Request) {
	params, supplyVal, err := parseMedicationEditForm(r)
	if err != nil {
		render(w, "medication_form", map[string]any{
			"Title": "Add Medication",
			"Error": err.Error(),
		})

		return
	}

	med, err := h.queries.CreateMedication(context.Background(), params)
	if err != nil {
		http.Error(w, "failed to create medication", http.StatusInternalServerError)
		return
	}

	if _, err := h.queries.UpdateSupply(context.Background(), db.UpdateSupplyParams{
		ID:            med.ID,
		CurrentSupply: supplyVal,
	}); err != nil {
		http.Error(w, "failed to set initial supply", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusFound)
}

func (h *MedicationHandler) EditPage(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	med, err := h.queries.GetMedication(context.Background(), id)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	render(w, "medication_form", editFormData(med, time.Now()))
}

// editFormData builds the template data for the Edit form, pre-filled from med.
//
// CurrentSupply is the units remaining as of now, not the raw recorded value.
// Saving the form re-anchors last_updated to now (via UpdateSupply), so using
// the remaining count keeps the dashboard's days-remaining unchanged when the
// user edits other fields (e.g. the ordered date) without touching the supply.
func editFormData(med db.Medication, now time.Time) map[string]any {
	pkgSize, _ := med.PackageSize.Float64Value()
	dose, _ := med.DailyDose.Float64Value()

	orderedAt := ""
	if med.OrderedAt.Valid {
		orderedAt = med.OrderedAt.Time.Format("2006-01-02")
	}

	return map[string]any{
		"Title":         "Edit Medication",
		"ID":            med.ID,
		"Name":          med.Name,
		"PackageSize":   int(pkgSize.Float64),
		"DailyDose":     int(dose.Float64),
		"Threshold":     med.ReorderThresholdDays,
		"Notes":         med.Notes,
		"CurrentSupply": unitsRemaining(med, now),
		"OrderedAt":     orderedAt,
		"Today":         now.Format("2006-01-02"),
	}
}

func (h *MedicationHandler) Edit(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	params, supplyVal, err := parseMedicationEditForm(r)
	if err != nil {
		renderEditError(w, id, r, err)
		return
	}

	orderedAt, err := parseOrderedAt(r.FormValue("ordered_at"), time.Now())
	if err != nil {
		renderEditError(w, id, r, err)
		return
	}

	if _, err := h.queries.UpdateMedication(context.Background(), db.UpdateMedicationParams{
		ID:                   id,
		Name:                 params.Name,
		PackageSize:          params.PackageSize,
		DailyDose:            params.DailyDose,
		ReorderThresholdDays: params.ReorderThresholdDays,
		Notes:                params.Notes,
	}); err != nil {
		http.Error(w, "failed to update medication", http.StatusInternalServerError)
		return
	}

	// UpdateSupply nulls ordered_at, so the edited ordered date is written afterwards.
	if _, err := h.queries.UpdateSupply(context.Background(), db.UpdateSupplyParams{
		ID:            id,
		CurrentSupply: supplyVal,
	}); err != nil {
		http.Error(w, "failed to update supply", http.StatusInternalServerError)
		return
	}

	if _, err := h.queries.SetOrderedAt(context.Background(), db.SetOrderedAtParams{
		ID:        id,
		OrderedAt: orderedAt,
	}); err != nil {
		http.Error(w, "failed to update ordered date", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusFound)
}

// renderEditError re-renders the Edit form with an error, preserving the
// values the user submitted so they are not lost on a validation failure.
func renderEditError(w http.ResponseWriter, id int64, r *http.Request, err error) {
	render(w, "medication_form", map[string]any{
		"Title":         "Edit Medication",
		"ID":            id,
		"Error":         err.Error(),
		"Name":          r.FormValue("name"),
		"PackageSize":   r.FormValue("package_size"),
		"DailyDose":     r.FormValue("dose"),
		"Threshold":     r.FormValue("threshold"),
		"Notes":         r.FormValue("notes"),
		"CurrentSupply": r.FormValue("current_supply"),
		"OrderedAt":     r.FormValue("ordered_at"),
		"Today":         time.Now().Format("2006-01-02"),
	})
}

// parseOrderedAt parses the ordered-date form field. An empty value clears the
// snooze (NULL). A date is stored at noon UTC so it round-trips to the same
// calendar day when displayed. Dates after today are rejected.
func parseOrderedAt(v string, now time.Time) (pgtype.Timestamptz, error) {
	if strings.TrimSpace(v) == "" {
		return pgtype.Timestamptz{Valid: false}, nil
	}

	d, err := time.ParseInLocation("2006-01-02", v, now.Location())
	if err != nil {
		return pgtype.Timestamptz{}, errOrderedAtInvalid
	}

	if d.After(now) {
		return pgtype.Timestamptz{}, errOrderedAtFuture
	}

	noon := time.Date(d.Year(), d.Month(), d.Day(), 12, 0, 0, 0, time.UTC)

	return pgtype.Timestamptz{Time: noon, Valid: true}, nil
}

func (h *MedicationHandler) UpdateSupply(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	med, err := h.queries.GetMedication(context.Background(), id)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	pkgSize, _ := med.PackageSize.Float64Value()
	newSupply := unitsRemaining(med, time.Now()) + int(pkgSize.Float64)

	var pg pgtype.Numeric
	if err := pg.Scan(strconv.Itoa(newSupply)); err != nil {
		http.Error(w, "failed to compute supply", http.StatusInternalServerError)
		return
	}

	if _, err := h.queries.UpdateSupply(context.Background(), db.UpdateSupplyParams{
		ID:            id,
		CurrentSupply: pg,
	}); err != nil {
		http.Error(w, "failed to update supply", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusFound)
}

func (h *MedicationHandler) MarkOrdered(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	if _, err := h.queries.MarkOrdered(context.Background(), id); err != nil {
		http.Error(w, "failed to mark as ordered", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusFound)
}

func (h *MedicationHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	if err := h.queries.DeleteMedication(context.Background(), id); err != nil {
		http.Error(w, "failed to delete medication", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusFound)
}

func parseMedicationEditForm(r *http.Request) (db.CreateMedicationParams, pgtype.Numeric, error) {
	params, err := parseMedicationForm(r)
	if err != nil {
		return db.CreateMedicationParams{}, pgtype.Numeric{}, err
	}

	supply, err := strconv.Atoi(r.FormValue("current_supply"))
	if err != nil || supply < 0 {
		return db.CreateMedicationParams{}, pgtype.Numeric{}, strconv.ErrSyntax
	}

	var pgSupply pgtype.Numeric
	if err := pgSupply.Scan(strconv.Itoa(supply)); err != nil {
		return db.CreateMedicationParams{}, pgtype.Numeric{}, err
	}

	return params, pgSupply, nil
}

func parseMedicationForm(r *http.Request) (db.CreateMedicationParams, error) {
	pkgSize, err := strconv.Atoi(r.FormValue("package_size"))
	if err != nil || pkgSize <= 0 {
		return db.CreateMedicationParams{}, strconv.ErrSyntax
	}

	dose, err := strconv.Atoi(r.FormValue("dose"))
	if err != nil || dose <= 0 {
		return db.CreateMedicationParams{}, strconv.ErrSyntax
	}

	threshold, err := strconv.Atoi(r.FormValue("threshold"))
	if err != nil || threshold <= 0 {
		return db.CreateMedicationParams{}, strconv.ErrSyntax
	}

	var pgPkgSize, pgDose pgtype.Numeric

	if err := pgPkgSize.Scan(strconv.Itoa(pkgSize)); err != nil {
		return db.CreateMedicationParams{}, err
	}

	if err := pgDose.Scan(strconv.Itoa(dose)); err != nil {
		return db.CreateMedicationParams{}, err
	}

	return db.CreateMedicationParams{
		Name:                 r.FormValue("name"),
		PackageSize:          pgPkgSize,
		DailyDose:            pgDose,
		ReorderThresholdDays: int32(threshold),
		Notes:                r.FormValue("notes"),
	}, nil
}
