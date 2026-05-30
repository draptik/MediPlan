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
