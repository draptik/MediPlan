package handlers

import (
	"bytes"
	"html/template"
	"strings"
	"testing"

	"github.com/draptik/mediplan/internal/db"
	"github.com/draptik/mediplan/internal/view"
)

// renderDashboard renders the dashboard template with the given views and
// returns the HTML. The detailed presentation logic is unit-tested in the view
// package; this only checks that the template wires the precomputed fields.
func renderDashboard(t *testing.T, views []view.MedicationView) string {
	t.Helper()
	t.Chdir("../..")
	tmpl, err := template.New("base.html").Funcs(funcMap).
		ParseFiles("templates/base.html", "templates/dashboard.html")
	if err != nil {
		t.Fatalf("parse templates: %v", err)
	}
	data := struct {
		Medications []view.MedicationView
		DebugMode   bool
	}{Medications: views}
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "base.html", data); err != nil {
		t.Fatalf("execute template: %v", err)
	}
	return buf.String()
}

func TestDashboard_RendersPrecomputedFields(t *testing.T) {
	v := view.MedicationView{
		Medication:          db.Medication{Name: "Metformin"},
		Status:              "warning",
		StatusLabel:         "🟡 Reorder",
		DaysRemaining:       5,
		Snoozed:             true,
		ThresholdDateLabel:  "2026-06-01",
		ExpirationDateLabel: "2026-06-06",
		RefillLabel:         "Refill (+30 units)",
		OrderButton: view.OrderButton{
			Icon:    "#icon-hourglass",
			Label:   "Ordered ⏳",
			Tooltip: "Ordered 2026-05-28 — waiting for delivery",
			Class:   "action-btn-ordered",
		},
	}

	html := renderDashboard(t, []view.MedicationView{v})

	wants := []string{
		"🟡 Reorder",                // StatusLabel
		"2026-06-01", "2026-06-06", // date labels
		"30 units)",              // RefillLabel ('+' is HTML-escaped to &#43;)
		`href="#icon-hourglass"`, // OrderButton.Icon
		"Ordered ⏳",              // OrderButton.Label
		"Ordered 2026-05-28 — waiting for delivery", // OrderButton.Tooltip
		"action-btn-ordered",                        // OrderButton.Class
	}
	for _, w := range wants {
		if !strings.Contains(html, w) {
			t.Errorf("rendered dashboard missing %q", w)
		}
	}
}

func TestDashboard_NotOrderedShowsCartAndOrder(t *testing.T) {
	v := view.MedicationView{
		Medication:  db.Medication{Name: "Aspirin"},
		Status:      "ok",
		StatusLabel: "🟢 OK",
		OrderButton: view.OrderButton{Icon: "#icon-cart", Label: "Order", Tooltip: "Mark as ordered"},
	}

	html := renderDashboard(t, []view.MedicationView{v})

	if !strings.Contains(html, `href="#icon-cart"`) {
		t.Error("expected #icon-cart when not ordered")
	}
	if strings.Contains(html, `href="#icon-hourglass"`) {
		t.Error("unexpected #icon-hourglass when not ordered")
	}
	if !strings.Contains(html, ">Order<") {
		t.Error("expected mobile 'Order' button label when not ordered")
	}
}
