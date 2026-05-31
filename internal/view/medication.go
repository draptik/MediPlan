// Package view builds presentation-ready view models from domain types.
//
// It is pure: no net/http or html/template dependencies. All the logic that
// used to live inside templates (status labels, the order-button state,
// formatted dates) is computed here so it can be unit-tested in isolation and
// shared by every template without duplication.
package view

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/draptik/mediplan/internal/db"
	"github.com/draptik/mediplan/internal/supply"
)

const (
	dateLayout     = "2006-01-02"
	snoozeDuration = 7 * 24 * time.Hour
)

// statusOrder ranks statuses for sorting (most urgent first).
var statusOrder = map[string]int{"critical": 0, "warning": 1, "ok": 2}

// OrderButton holds the presentation state of the "I've ordered" button.
type OrderButton struct {
	Icon    string // SVG sprite id, e.g. "#icon-cart"
	Label   string // mobile button text
	Tooltip string // title attribute
	Class   string // extra CSS class ("" when none)
}

// MedicationView is a medication prepared for rendering: domain values plus
// precomputed presentation strings.
type MedicationView struct {
	db.Medication
	DaysRemaining       int
	UnitsRemaining      int
	PackageSize         int    // shadows db.Medication.PackageSize
	CurrentSupply       int    // shadows db.Medication.CurrentSupply
	Status              string // "ok" | "warning" | "critical" (CSS class suffix)
	StatusLabel         string // "🟢 OK" | "🟡 Reorder" | "🔴 Out"
	Snoozed             bool
	OrderButton         OrderButton
	ExpirationDate      time.Time
	ThresholdDate       time.Time
	ExpirationDateLabel string // ExpirationDate formatted
	ThresholdDateLabel  string // ThresholdDate formatted
	RefillLabel         string // "Refill (+30 units)"
	OrderedAtFormatted  string // "" when not ordered
}

// BuildMedicationView prepares a medication for rendering as of now.
func BuildMedicationView(m db.Medication, now time.Time) MedicationView {
	units := supply.UnitsRemaining(m, now)
	dose, _ := m.DailyDose.Float64Value()
	days := supply.DaysFromUnits(units, int(dose.Float64))
	pkgSize, _ := m.PackageSize.Float64Value()
	curSupply, _ := m.CurrentSupply.Float64Value()
	status := supply.MedicationStatus(days, m.ReorderThresholdDays)

	snoozed := m.OrderedAt.Valid && now.Sub(m.OrderedAt.Time) < snoozeDuration

	orderedAtFormatted := ""
	if m.OrderedAt.Valid {
		orderedAtFormatted = m.OrderedAt.Time.Format(dateLayout)
	}

	expiration := now.AddDate(0, 0, days)
	threshold := now.AddDate(0, 0, days-int(m.ReorderThresholdDays))
	pkg := int(pkgSize.Float64)

	return MedicationView{
		Medication:          m,
		DaysRemaining:       days,
		UnitsRemaining:      units,
		PackageSize:         pkg,
		CurrentSupply:       int(curSupply.Float64),
		Status:              status,
		StatusLabel:         statusLabel(status),
		Snoozed:             snoozed,
		OrderButton:         orderButton(snoozed, orderedAtFormatted),
		ExpirationDate:      expiration,
		ThresholdDate:       threshold,
		ExpirationDateLabel: expiration.Format(dateLayout),
		ThresholdDateLabel:  threshold.Format(dateLayout),
		RefillLabel:         fmt.Sprintf("Refill (+%d units)", pkg),
		OrderedAtFormatted:  orderedAtFormatted,
	}
}

// SortMedicationViews orders views by urgency (status), then fewest days
// remaining, then name.
func SortMedicationViews(views []MedicationView) {
	slices.SortStableFunc(views, func(a, b MedicationView) int {
		if d := statusOrder[a.Status] - statusOrder[b.Status]; d != 0 {
			return d
		}
		if d := a.DaysRemaining - b.DaysRemaining; d != 0 {
			return d
		}
		return strings.Compare(a.Name, b.Name)
	})
}

func statusLabel(status string) string {
	switch status {
	case "critical":
		return "🔴 Out"
	case "warning":
		return "🟡 Reorder"
	default:
		return "🟢 OK"
	}
}

func orderButton(snoozed bool, orderedAtFormatted string) OrderButton {
	if snoozed {
		return OrderButton{
			Icon:    "#icon-hourglass",
			Label:   "Ordered ⏳",
			Tooltip: fmt.Sprintf("Ordered %s — waiting for delivery", orderedAtFormatted),
			Class:   "action-btn-ordered",
		}
	}

	return OrderButton{
		Icon:    "#icon-cart",
		Label:   "Order",
		Tooltip: "Mark as ordered",
	}
}
