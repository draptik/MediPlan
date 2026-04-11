package notify

import (
	"strings"
	"testing"
)

// --- hasUrgent ---

func TestHasUrgent(t *testing.T) {
	tests := []struct {
		name  string
		items []ReminderItem
		want  bool
	}{
		{"empty list", []ReminderItem{}, false},
		{"all above zero", []ReminderItem{{DaysRemaining: 5}, {DaysRemaining: 3}}, false},
		{"one at zero", []ReminderItem{{DaysRemaining: 5}, {DaysRemaining: 0}}, true},
		{"negative days", []ReminderItem{{DaysRemaining: -1}}, true},
		{"all zero", []ReminderItem{{DaysRemaining: 0}, {DaysRemaining: 0}}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := hasUrgent(tt.items)

			if got != tt.want {
				t.Errorf("hasUrgent = %v, want %v", got, tt.want)
			}
		})
	}
}

// --- buildBody ---

func TestBuildBody(t *testing.T) {
	t.Run("out of stock item shows warning marker and units", func(t *testing.T) {
		items := []ReminderItem{{Name: "Aspirin", UnitsLeft: 2, DaysRemaining: 0}}
		body := buildBody(items, "http://example.com")

		if !strings.Contains(body, "OUT OF STOCK") {
			t.Errorf("expected OUT OF STOCK in body, got:\n%s", body)
		}

		if !strings.Contains(body, "Aspirin") {
			t.Errorf("expected medication name in body, got:\n%s", body)
		}

		if !strings.Contains(body, "2") {
			t.Errorf("expected units count in body, got:\n%s", body)
		}
	})

	t.Run("normal item shows days remaining and units", func(t *testing.T) {
		items := []ReminderItem{{Name: "Metformin", UnitsLeft: 10, DaysRemaining: 5}}
		body := buildBody(items, "http://example.com")

		if !strings.Contains(body, "5 days remaining") {
			t.Errorf("expected '5 days remaining' in body, got:\n%s", body)
		}

		if !strings.Contains(body, "10 units") {
			t.Errorf("expected '10 units' in body, got:\n%s", body)
		}
	})

	t.Run("appURL appears in body", func(t *testing.T) {
		items := []ReminderItem{{Name: "X", DaysRemaining: 1}}
		body := buildBody(items, "http://mediplan.example.com")

		if !strings.Contains(body, "http://mediplan.example.com") {
			t.Errorf("expected appURL in body, got:\n%s", body)
		}
	})

	t.Run("multiple items all appear", func(t *testing.T) {
		items := []ReminderItem{
			{Name: "Med A", UnitsLeft: 3, DaysRemaining: 0},
			{Name: "Med B", UnitsLeft: 14, DaysRemaining: 7},
		}
		body := buildBody(items, "http://example.com")

		if !strings.Contains(body, "Med A") {
			t.Errorf("expected Med A in body, got:\n%s", body)
		}

		if !strings.Contains(body, "Med B") {
			t.Errorf("expected Med B in body, got:\n%s", body)
		}
	})
}
