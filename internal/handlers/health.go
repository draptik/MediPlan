package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/draptik/mediplan/internal/version"
)

// readyTimeout bounds how long the readiness check waits on the database.
const readyTimeout = 2 * time.Second

// Pinger reports whether a datastore is reachable. *pgxpool.Pool satisfies
// this, letting HealthHandler stay unit-testable without a real database.
type Pinger interface {
	Ping(ctx context.Context) error
}

// HealthHandler serves liveness and readiness probes.
type HealthHandler struct {
	db Pinger
}

// NewHealthHandler creates a HealthHandler backed by the given Pinger.
func NewHealthHandler(db Pinger) *HealthHandler {
	return &HealthHandler{db: db}
}

type healthResponse struct {
	Status   string `json:"status"`
	Version  string `json:"version"`
	Database string `json:"database,omitempty"`
}

// Live is a cheap liveness probe: it always reports ok without touching any
// dependency. Used to detect a hung process, not a degraded one.
func (h *HealthHandler) Live(w http.ResponseWriter, _ *http.Request) {
	writeHealth(w, http.StatusOK, healthResponse{Status: "ok", Version: version.Version})
}

// Ready is a readiness probe: it pings the database and reports 503 if it's
// unreachable. Used to gate traffic, not to trigger a container restart.
func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), readyTimeout)
	defer cancel()

	if err := h.db.Ping(ctx); err != nil {
		log.Printf("readyz: database ping failed: %v", err)
		writeHealth(w, http.StatusServiceUnavailable, healthResponse{
			Status: "unavailable", Version: version.Version, Database: "unavailable",
		})

		return
	}

	writeHealth(w, http.StatusOK, healthResponse{
		Status: "ok", Version: version.Version, Database: "ok",
	})
}

func writeHealth(w http.ResponseWriter, status int, body healthResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("health: failed to encode response: %v", err)
	}
}
