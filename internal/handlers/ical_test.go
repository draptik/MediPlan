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

	for _, want := range []string{"UID:reorder-vitamin-d3@mediplan", "UID:expiry-vitamin-d3@mediplan"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in iCal output, got:\n%s", want, out)
		}
	}
}
