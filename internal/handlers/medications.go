package handlers

import (
	"context"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/draptik/mediplan/internal/db"
)


type MedicationHandler struct {
	queries *db.Queries
}

func NewMedicationHandler(queries *db.Queries) *MedicationHandler {
	return &MedicationHandler{queries: queries}
}

type MedicationView struct {
	db.Medication
	DaysRemaining      float64
	UnitsRemaining     float64
	PackageSizeFloat   float64
	CurrentSupplyFloat float64
	Status             string // "ok", "warning", "critical"
	Snoozed            bool
}


func toView(m db.Medication) MedicationView {
	units := unitsRemaining(m, time.Now())
	dose, _ := m.DailyDose.Float64Value()
	days := daysFromUnits(units, dose.Float64)
	pkgSize, _ := m.PackageSize.Float64Value()
	currentSupply, _ := m.CurrentSupply.Float64Value()

	snoozed := m.OrderedAt.Valid &&
		time.Since(m.OrderedAt.Time) < 7*24*time.Hour

	return MedicationView{
		Medication:         m,
		DaysRemaining:      math.Round(days*10) / 10,
		UnitsRemaining:     math.Round(units*10) / 10,
		PackageSizeFloat:   pkgSize.Float64,
		CurrentSupplyFloat: currentSupply.Float64,
		Status:             medicationStatus(days, m.ReorderThresholdDays),
		Snoozed:            snoozed,
	}
}

func (h *MedicationHandler) Dashboard(w http.ResponseWriter, r *http.Request) {
	meds, err := h.queries.ListMedications(context.Background())
	if err != nil {
		http.Error(w, "failed to load medications", http.StatusInternalServerError)
		return
	}

	views := make([]MedicationView, len(meds))
	for i, m := range meds {
		views[i] = toView(m)
	}

	render(w, "dashboard", map[string]any{
		"Medications": views,
	})
}

func (h *MedicationHandler) AddPage(w http.ResponseWriter, r *http.Request) {
	render(w, "medication_form", map[string]any{
		"Title": "Add Medication",
	})
}

func (h *MedicationHandler) Add(w http.ResponseWriter, r *http.Request) {
	params, err := parseMedicationForm(r)
	if err != nil {
		render(w, "medication_form", map[string]any{
			"Title": "Add Medication",
			"Error": err.Error(),
		})

		return
	}

	if _, err := h.queries.CreateMedication(context.Background(), params); err != nil {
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

	med, err := h.queries.GetMedication(context.Background(), id)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	pkgSize, _ := med.PackageSize.Float64Value()
	dose, _ := med.DailyDose.Float64Value()
	supply, _ := med.CurrentSupply.Float64Value()

	render(w, "medication_form", map[string]any{
		"Title":         "Edit Medication",
		"ID":            med.ID,
		"Name":          med.Name,
		"PackageSize":   pkgSize.Float64,
		"DailyDose":     dose.Float64,
		"Threshold":     med.ReorderThresholdDays,
		"Notes":         med.Notes,
		"CurrentSupply": supply.Float64,
	})
}

func (h *MedicationHandler) Edit(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	params, supplyVal, err := parseMedicationEditForm(r)
	if err != nil {
		render(w, "medication_form", map[string]any{
			"Title": "Edit Medication",
			"ID":    id,
			"Error": err.Error(),
		})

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

	if _, err := h.queries.UpdateSupply(context.Background(), db.UpdateSupplyParams{
		ID:            id,
		CurrentSupply: supplyVal,
	}); err != nil {
		http.Error(w, "failed to update supply", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusFound)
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
	newSupply := unitsRemaining(med, time.Now()) + pkgSize.Float64

	var pg pgtype.Numeric
	if err := pg.Scan(strconv.FormatFloat(newSupply, 'f', -1, 64)); err != nil {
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

	supply, err := strconv.ParseFloat(r.FormValue("current_supply"), 64)
	if err != nil || supply < 0 {
		return db.CreateMedicationParams{}, pgtype.Numeric{}, strconv.ErrSyntax
	}

	var pgSupply pgtype.Numeric
	if err := pgSupply.Scan(strconv.FormatFloat(supply, 'f', -1, 64)); err != nil {
		return db.CreateMedicationParams{}, pgtype.Numeric{}, err
	}

	return params, pgSupply, nil
}

func parseMedicationForm(r *http.Request) (db.CreateMedicationParams, error) {
	pkgSize, err := strconv.ParseFloat(r.FormValue("package_size"), 64)
	if err != nil || pkgSize <= 0 {
		return db.CreateMedicationParams{}, strconv.ErrSyntax
	}

	dose, err := strconv.ParseFloat(r.FormValue("dose"), 64)
	if err != nil || dose <= 0 {
		return db.CreateMedicationParams{}, strconv.ErrSyntax
	}

	threshold, err := strconv.Atoi(r.FormValue("threshold"))
	if err != nil || threshold <= 0 {
		return db.CreateMedicationParams{}, strconv.ErrSyntax
	}

	var pgPkgSize, pgDose pgtype.Numeric

	if err := pgPkgSize.Scan(strconv.FormatFloat(pkgSize, 'f', -1, 64)); err != nil {
		return db.CreateMedicationParams{}, err
	}

	if err := pgDose.Scan(strconv.FormatFloat(dose, 'f', -1, 64)); err != nil {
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
