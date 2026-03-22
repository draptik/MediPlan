package handlers

import (
	"context"
	"html/template"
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
	tmpl    *template.Template
}

func NewMedicationHandler(queries *db.Queries, tmpl *template.Template) *MedicationHandler {
	return &MedicationHandler{queries: queries, tmpl: tmpl}
}

type MedicationView struct {
	db.Medication
	DaysRemaining float64
	Status        string // "ok", "warning", "critical"
	Snoozed       bool
}

func daysRemaining(m db.Medication) float64 {
	supply, _ := m.CurrentSupply.Float64Value()
	dose, _ := m.DailyDose.Float64Value()

	if !supply.Valid || !dose.Valid || dose.Float64 == 0 {
		return 0
	}

	elapsed := time.Since(m.LastUpdated.Time).Hours() / 24
	remaining := supply.Float64 - (elapsed * dose.Float64)

	return math.Max(0, remaining)
}

func toView(m db.Medication) MedicationView {
	days := daysRemaining(m)
	threshold := float64(m.ReorderThresholdDays)

	status := "ok"

	switch {
	case days <= 0:
		status = "critical"
	case days <= threshold:
		status = "warning"
	}

	snoozed := m.OrderedAt.Valid &&
		time.Since(m.OrderedAt.Time) < 7*24*time.Hour

	return MedicationView{
		Medication:    m,
		DaysRemaining: math.Round(days*10) / 10,
		Status:        status,
		Snoozed:       snoozed,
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

	h.tmpl.ExecuteTemplate(w, "dashboard.html", map[string]any{ //nolint:errcheck
		"Medications": views,
	})
}

func (h *MedicationHandler) AddPage(w http.ResponseWriter, r *http.Request) {
	h.tmpl.ExecuteTemplate(w, "medication_form.html", map[string]any{ //nolint:errcheck
		"Title": "Add Medication",
	})
}

func (h *MedicationHandler) Add(w http.ResponseWriter, r *http.Request) {
	params, err := parseMedicationForm(r)
	if err != nil {
		h.tmpl.ExecuteTemplate(w, "medication_form.html", map[string]any{ //nolint:errcheck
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

	supply, _ := med.CurrentSupply.Float64Value()
	dose, _ := med.DailyDose.Float64Value()

	h.tmpl.ExecuteTemplate(w, "medication_form.html", map[string]any{ //nolint:errcheck
		"Title":         "Edit Medication",
		"ID":            med.ID,
		"Name":          med.Name,
		"CurrentSupply": supply.Float64,
		"DailyDose":     dose.Float64,
		"Threshold":     med.ReorderThresholdDays,
		"Notes":         med.Notes,
	})
}

func (h *MedicationHandler) Edit(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	params, err := parseMedicationForm(r)
	if err != nil {
		h.tmpl.ExecuteTemplate(w, "medication_form.html", map[string]any{ //nolint:errcheck
			"Title": "Edit Medication",
			"ID":    id,
			"Error": err.Error(),
		})

		return
	}

	if _, err := h.queries.UpdateMedication(context.Background(), db.UpdateMedicationParams{
		ID:                   id,
		Name:                 params.Name,
		CurrentSupply:        params.CurrentSupply,
		DailyDose:            params.DailyDose,
		ReorderThresholdDays: params.ReorderThresholdDays,
		Notes:                params.Notes,
	}); err != nil {
		http.Error(w, "failed to update medication", http.StatusInternalServerError)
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

	supply, err := strconv.ParseFloat(r.FormValue("supply"), 64)
	if err != nil || supply < 0 {
		http.Error(w, "invalid supply value", http.StatusBadRequest)
		return
	}

	var pg pgtype.Numeric
	if err := pg.Scan(strconv.FormatFloat(supply, 'f', -1, 64)); err != nil {
		http.Error(w, "invalid supply value", http.StatusInternalServerError)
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

func parseMedicationForm(r *http.Request) (db.CreateMedicationParams, error) {
	name := r.FormValue("name")
	supply, err := strconv.ParseFloat(r.FormValue("supply"), 64)

	if err != nil || supply < 0 {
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

	var pgSupply, pgDose pgtype.Numeric

	if err := pgSupply.Scan(strconv.FormatFloat(supply, 'f', -1, 64)); err != nil {
		return db.CreateMedicationParams{}, err
	}

	if err := pgDose.Scan(strconv.FormatFloat(dose, 'f', -1, 64)); err != nil {
		return db.CreateMedicationParams{}, err
	}

	return db.CreateMedicationParams{
		Name:                 name,
		CurrentSupply:        pgSupply,
		DailyDose:            pgDose,
		ReorderThresholdDays: int32(threshold),
		Notes:                r.FormValue("notes"),
	}, nil
}
