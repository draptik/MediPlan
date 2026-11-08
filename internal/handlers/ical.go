package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/draptik/mediplan/internal/view"
)

// buildICAL returns an RFC 5545 iCalendar string with two all-day events:
// one for the reorder threshold date and one for the expiration date.
func buildICAL(name string, thresholdDate, expirationDate time.Time) string {
	dtstamp := time.Now().UTC().Format("20060102T150405Z")

	var b strings.Builder
	b.WriteString("BEGIN:VCALENDAR\r\n")
	b.WriteString("VERSION:2.0\r\n")
	b.WriteString("PRODID:-//MediPlan//MediPlan//EN\r\n")
	b.WriteString("CALSCALE:GREGORIAN\r\n")

	// A random suffix keeps UIDs unique across exports, so re-importing an
	// updated calendar doesn't fail because an event with that UID exists.
	suffix := randomSuffix()

	writeEvent(&b, fmt.Sprintf("reorder-%s-%s@mediplan", slug(name), suffix),
		dtstamp,
		thresholdDate.Format("20060102"),
		fmt.Sprintf("💊 Reorder: %s", escapeText(name)),
	)

	writeEvent(&b, fmt.Sprintf("expiry-%s-%s@mediplan", slug(name), suffix),
		dtstamp,
		expirationDate.Format("20060102"),
		fmt.Sprintf("💊 Expiration: %s", escapeText(name)),
	)

	b.WriteString("END:VCALENDAR\r\n")
	return b.String()
}

func writeEvent(b *strings.Builder, uid, dtstamp, dtstart, summary string) {
	b.WriteString("BEGIN:VEVENT\r\n")
	fmt.Fprintf(b, "UID:%s\r\n", uid)
	fmt.Fprintf(b, "DTSTAMP:%s\r\n", dtstamp)
	fmt.Fprintf(b, "DTSTART;VALUE=DATE:%s\r\n", dtstart)
	fmt.Fprintf(b, "SUMMARY:%s\r\n", summary)
	b.WriteString("END:VEVENT\r\n")
}

// randomSuffix returns a random hex string for making iCal UIDs unique.
func randomSuffix() string {
	buf := make([]byte, 8)
	_, _ = rand.Read(buf) // crypto/rand.Read never returns an error
	return hex.EncodeToString(buf)
}

// escapeText escapes an RFC 5545 TEXT value (section 3.3.11): backslash,
// semicolon, comma and newline must not appear raw.
func escapeText(s string) string {
	return strings.NewReplacer(
		`\`, `\\`,
		";", `\;`,
		",", `\,`,
		"\r\n", `\n`,
		"\n", `\n`,
	).Replace(s)
}

// slug converts a medication name to a simple lowercase identifier for use in UIDs.
func slug(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		} else {
			b.WriteRune('-')
		}
	}
	return b.String()
}

func (h *MedicationHandler) DownloadICAL(w http.ResponseWriter, r *http.Request) {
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

	v := view.BuildMedicationView(med, time.Now())

	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.ics"`, slug(med.Name)))
	if _, err := fmt.Fprint(w, buildICAL(med.Name, v.ThresholdDate, v.ExpirationDate)); err != nil {
		http.Error(w, "failed to write response", http.StatusInternalServerError)
	}
}
