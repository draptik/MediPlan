package handlers

import (
	"strings"
	"testing"
	"time"
)

var (
	icalThreshold = time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC)
	icalExpiry    = time.Date(2026, 3, 17, 0, 0, 0, 0, time.UTC)
)

func TestBuildICAL_Structure(t *testing.T) {
	out := buildICAL("Aspirin", icalThreshold, icalExpiry)

	for _, want := range []string{"BEGIN:VCALENDAR", "END:VCALENDAR", "BEGIN:VEVENT", "END:VEVENT"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in iCal output", want)
		}
	}
}

func TestBuildICAL_TwoEvents(t *testing.T) {
	out := buildICAL("Aspirin", icalThreshold, icalExpiry)

	if count := strings.Count(out, "BEGIN:VEVENT"); count != 2 {
		t.Errorf("expected 2 VEVENTs, got %d", count)
	}
}

func TestBuildICAL_ThresholdDate(t *testing.T) {
	out := buildICAL("Aspirin", icalThreshold, icalExpiry)

	if !strings.Contains(out, "DTSTART;VALUE=DATE:20260310") {
		t.Errorf("threshold date not found in iCal output:\n%s", out)
	}
}

func TestBuildICAL_ExpirationDate(t *testing.T) {
	out := buildICAL("Aspirin", icalThreshold, icalExpiry)

	if !strings.Contains(out, "DTSTART;VALUE=DATE:20260317") {
		t.Errorf("expiration date not found in iCal output:\n%s", out)
	}
}

func TestBuildICAL_SummariesContainName(t *testing.T) {
	out := buildICAL("Metformin", icalThreshold, icalExpiry)

	if strings.Count(out, "Metformin") < 2 {
		t.Errorf("expected medication name in both event summaries, got:\n%s", out)
	}
}

func TestBuildICAL_SummariesHavePillEmoji(t *testing.T) {
	out := buildICAL("Aspirin", icalThreshold, icalExpiry)

	for _, want := range []string{"SUMMARY:💊 Reorder:", "SUMMARY:💊 Expiration:"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in iCal output, got:\n%s", want, out)
		}
	}
}

func TestSlug(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"already simple", "aspirin", "aspirin"},
		{"uppercase is lowered", "Aspirin", "aspirin"},
		{"spaces become dashes", "Ibuprofen 400mg", "ibuprofen-400mg"},
		{"digits are kept", "b12", "b12"},
		{"punctuation becomes dashes", "Vitamin-D3 (1000IE)", "vitamin-d3--1000ie-"},
		{"non-ascii letters become dashes", "Mövenpick", "m-venpick"},
		{"range boundaries a, z, 0 and 9 are kept", "az09", "az09"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := slug(tt.in); got != tt.want {
				t.Errorf("slug(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// Two medications whose names differ only in punctuation/case must still get
// distinct iCal UIDs, otherwise calendar clients would dedupe their events.
func TestBuildICAL_UIDsContainSluggedName(t *testing.T) {
	out := buildICAL("Vitamin D3", icalThreshold, icalExpiry)

	for _, want := range []string{"UID:reorder-vitamin-d3-", "UID:expiry-vitamin-d3-"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in iCal output, got:\n%s", want, out)
		}
	}
}

func icalUIDs(out string) []string {
	var uids []string
	for _, line := range strings.Split(out, "\r\n") {
		if uid, ok := strings.CutPrefix(line, "UID:"); ok {
			uids = append(uids, uid)
		}
	}
	return uids
}

// Re-exporting must yield fresh UIDs, otherwise calendar clients reject the
// import because events with those UIDs already exist.
func TestBuildICAL_UIDsUniqueAcrossExports(t *testing.T) {
	seen := map[string]bool{}
	for range 2 {
		for _, uid := range icalUIDs(buildICAL("Aspirin", icalThreshold, icalExpiry)) {
			if seen[uid] {
				t.Errorf("duplicate UID %q across exports", uid)
			}
			seen[uid] = true
		}
	}
	if len(seen) != 4 {
		t.Errorf("expected 4 distinct UIDs, got %d", len(seen))
	}
}

func TestEscapeText(t *testing.T) {
	tests := []struct{ in, want string }{
		{"Plain", "Plain"},
		{"A, B; C", `A\, B\; C`},
		{`back\slash`, `back\\slash`},
		{"two\nlines", `two\nlines`},
	}

	for _, tt := range tests {
		if got := escapeText(tt.in); got != tt.want {
			t.Errorf("escapeText(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestBuildICAL_SummaryIsEscaped(t *testing.T) {
	ics := buildICAL("Vitamin D, 1000 IU", time.Now(), time.Now())

	if !strings.Contains(ics, `SUMMARY:💊 Reorder: Vitamin D\, 1000 IU`) {
		t.Errorf("summary not escaped:\n%s", ics)
	}
}
