package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakePinger struct {
	err error
}

func (f fakePinger) Ping(_ context.Context) error {
	return f.err
}

func decodeHealth(t *testing.T, w *httptest.ResponseRecorder) healthResponse {
	t.Helper()

	var body healthResponse
	if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	return body
}

func TestHealthHandler_Live(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/healthz", nil)

	NewHealthHandler(fakePinger{}).Live(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", w.Code, http.StatusOK)
	}

	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}

	body := decodeHealth(t, w)
	if body.Status != "ok" {
		t.Errorf("status field = %q, want ok", body.Status)
	}

	if body.Version == "" {
		t.Error("expected a non-empty version")
	}
}

func TestHealthHandler_ReadyDatabaseUp(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/readyz", nil)

	NewHealthHandler(fakePinger{}).Ready(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", w.Code, http.StatusOK)
	}

	body := decodeHealth(t, w)
	if body.Status != "ok" {
		t.Errorf("status field = %q, want ok", body.Status)
	}

	if body.Database != "ok" {
		t.Errorf("database field = %q, want ok", body.Database)
	}
}

func TestHealthHandler_ReadyDatabaseDown(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/readyz", nil)

	NewHealthHandler(fakePinger{err: errors.New("connection refused")}).Ready(w, r)

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want %d", w.Code, http.StatusServiceUnavailable)
	}

	body := decodeHealth(t, w)
	if body.Status != "unavailable" {
		t.Errorf("status field = %q, want unavailable", body.Status)
	}

	if body.Database != "unavailable" {
		t.Errorf("database field = %q, want unavailable", body.Database)
	}

	if w.Body.String() != "" {
		var raw map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &raw); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}

		for k := range raw {
			if k != "status" && k != "version" && k != "database" {
				t.Errorf("unexpected field %q leaked into response: %v", k, raw)
			}
		}
	}
}
