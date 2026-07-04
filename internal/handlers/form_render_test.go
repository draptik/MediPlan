package handlers

import (
	"bytes"
	"html/template"
	"strings"
	"testing"

	"github.com/draptik/mediplan/internal/view"
)

// renderForm renders the medication form template with the given view, catching
// template/field mismatches (the field logic itself is tested in the view package).
func renderForm(t *testing.T, data view.MedicationFormView) string {
	t.Helper()
	t.Chdir("../..")
	tmpl, err := template.New("base.html").Funcs(funcMap).
		ParseFiles("templates/base.html", "templates/medication_form.html")
	if err != nil {
		t.Fatalf("parse templates: %v", err)
	}
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "base.html", data); err != nil {
		t.Fatalf("execute template: %v", err)
	}
	return buf.String()
}

func TestMedicationForm_AddRendersDefaults(t *testing.T) {
	html := renderForm(t, view.NewMedicationForm())

	if !strings.Contains(html, `value="7"`) {
		t.Error("expected default threshold 7 pre-filled")
	}
	if !strings.Contains(html, `data-mirror="package_size"`) {
		t.Error("expected supply field to mirror package size on the add form")
	}
	if strings.Contains(html, `name="ordered_at"`) {
		t.Error("ordered date field must not appear on the add form")
	}
}

func TestMedicationForm_EditRendersFields(t *testing.T) {
	f := view.MedicationFormView{
		Title:         "Edit Medication",
		ID:            7,
		Name:          "Metformin",
		PackageSize:   "30",
		DailyDose:     "1",
		Threshold:     "7",
		CurrentSupply: "20",
		OrderedAt:     "2026-05-28",
		Today:         "2026-05-31",
	}

	html := renderForm(t, f)

	for _, want := range []string{
		`value="Metformin"`,
		`name="ordered_at"`,  // present on edit (ID != 0)
		`value="2026-05-28"`, // ordered date pre-filled
		`max="2026-05-31"`,   // future dates blocked client-side
		`action="/medications/7/edit"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("rendered edit form missing %q", want)
		}
	}
	if strings.Contains(html, `data-mirror`) {
		t.Error("supply mirroring must not appear on the edit form")
	}
}
