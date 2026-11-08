// Package handlers contains the HTTP handler functions for MediPlan.
package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/draptik/mediplan/internal/db"
	"github.com/draptik/mediplan/internal/supply"
	"github.com/draptik/mediplan/internal/view"
)

var (
	errOrderedAtInvalid   = errors.New("ordered date must be a valid date")
	errOrderedAtFuture    = errors.New("ordered date cannot be in the future")
	errPackageSizeInvalid = errors.New("package size must be a whole number of at least 1")
	errDailyDoseInvalid   = errors.New("daily dose must be a whole number of at least 1")
	errThresholdInvalid   = errors.New("reorder threshold must be a whole number of at least 1 day")
	errSupplyInvalid      = errors.New("current supply must be a whole number of 0 or more")
)

type MedicationHandler struct {
	queries   *db.Queries
	debugMode bool
}

func NewMedicationHandler(queries *db.Queries, debugMode bool) *MedicationHandler {
	return &MedicationHandler{queries: queries, debugMode: debugMode}
}

func (h *MedicationHandler) Dashboard(w http.ResponseWriter, r *http.Request) {
	meds, err := h.queries.ListMedications(r.Context())
	if err != nil {
		http.Error(w, "failed to load medications", http.StatusInternalServerError)
		return
	}

	now := time.Now()
	views := make([]view.MedicationView, len(meds))
	for i, m := range meds {
		views[i] = view.BuildMedicationView(m, now)
	}

	view.SortMedicationViews(views)

	render(w, "dashboard", map[string]any{
		"Medications": views,
		"DebugMode":   h.debugMode,
	})
}

func (h *MedicationHandler) AddPage(w http.ResponseWriter, r *http.Request) {
	render(w, "medication_form", view.NewMedicationForm())
}

func (h *MedicationHandler) Add(w http.ResponseWriter, r *http.Request) {
	params, err := parseMedicationEditForm(r)
	if err != nil {
		render(w, "medication_form", view.AddFormFromInput(medicationFormInput(r), time.Now()).WithError(err.Error()))
		return
	}

	if _, err := h.queries.CreateMedication(r.Context(), params); err != nil {
		http.Error(w, "failed to create medication", http.StatusInternalServerError)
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

	med, err := h.queries.GetMedication(r.Context(), id)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	render(w, "medication_form", view.EditMedicationForm(med, time.Now()))
}

func (h *MedicationHandler) Edit(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	params, err := parseMedicationEditForm(r)
	if err != nil {
		render(w, "medication_form", view.EditFormFromInput(id, medicationFormInput(r), time.Now()).WithError(err.Error()))
		return
	}

	orderedAt, err := parseOrderedAt(r.FormValue("ordered_at"), time.Now())
	if err != nil {
		render(w, "medication_form", view.EditFormFromInput(id, medicationFormInput(r), time.Now()).WithError(err.Error()))
		return
	}

	if _, err := h.queries.UpdateMedication(r.Context(), db.UpdateMedicationParams{
		ID:                   id,
		Name:                 params.Name,
		PackageSize:          params.PackageSize,
		DailyDose:            params.DailyDose,
		ReorderThresholdDays: params.ReorderThresholdDays,
		Notes:                params.Notes,
		CurrentSupply:        params.CurrentSupply,
		OrderedAt:            orderedAt,
	}); err != nil {
		http.Error(w, "failed to update medication", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusFound)
}

// medicationFormInput collects the raw form fields for re-rendering a form
// (preserving the user's entries) after a validation error.
func medicationFormInput(r *http.Request) view.MedicationFormInput {
	return view.MedicationFormInput{
		Name:          r.FormValue("name"),
		PackageSize:   r.FormValue("package_size"),
		DailyDose:     r.FormValue("dose"),
		Threshold:     r.FormValue("threshold"),
		Notes:         r.FormValue("notes"),
		CurrentSupply: r.FormValue("current_supply"),
		OrderedAt:     r.FormValue("ordered_at"),
	}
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

	med, err := h.queries.GetMedication(r.Context(), id)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	pkgSize, _ := med.PackageSize.Float64Value()
	newSupply := supply.UnitsRemaining(med, time.Now()) + int(pkgSize.Float64)

	var pg pgtype.Numeric
	if err := pg.Scan(strconv.Itoa(newSupply)); err != nil {
		http.Error(w, "failed to compute supply", http.StatusInternalServerError)
		return
	}

	if _, err := h.queries.RefillSupply(r.Context(), db.RefillSupplyParams{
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

	if _, err := h.queries.MarkOrdered(r.Context(), id); err != nil {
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

	if err := h.queries.DeleteMedication(r.Context(), id); err != nil {
		http.Error(w, "failed to delete medication", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusFound)
}

func parseMedicationEditForm(r *http.Request) (db.CreateMedicationParams, error) {
	params, err := parseMedicationForm(r)
	if err != nil {
		return db.CreateMedicationParams{}, err
	}

	count, err := parseIntField(r, "current_supply", 0, errSupplyInvalid)
	if err != nil {
		return db.CreateMedicationParams{}, err
	}

	if err := params.CurrentSupply.Scan(strconv.Itoa(count)); err != nil {
		return db.CreateMedicationParams{}, err
	}

	return params, nil
}

func parseMedicationForm(r *http.Request) (db.CreateMedicationParams, error) {
	pkgSize, err := parseIntField(r, "package_size", 1, errPackageSizeInvalid)
	if err != nil {
		return db.CreateMedicationParams{}, err
	}

	dose, err := parseIntField(r, "dose", 1, errDailyDoseInvalid)
	if err != nil {
		return db.CreateMedicationParams{}, err
	}

	threshold, err := parseIntField(r, "threshold", 1, errThresholdInvalid)
	if err != nil {
		return db.CreateMedicationParams{}, err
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

// parseIntField parses a whole-number form field that must be at least minValue,
// returning invalidErr (a user-facing message naming the field) otherwise.
func parseIntField(r *http.Request, field string, minValue int, invalidErr error) (int, error) {
	n, err := strconv.Atoi(r.FormValue(field))
	if err != nil || n < minValue {
		return 0, invalidErr
	}

	return n, nil
}
