package handlers

import (
	"log"
	"net/http"
	"time"

	"github.com/draptik/mediplan/internal/config"
	"github.com/draptik/mediplan/internal/db"
	"github.com/draptik/mediplan/internal/notify"
)

type DebugHandler struct {
	cfg     *config.Config
	queries *db.Queries
}

func NewDebugHandler(cfg *config.Config, queries *db.Queries) *DebugHandler {
	return &DebugHandler{cfg: cfg, queries: queries}
}

func (h *DebugHandler) SendReminder(w http.ResponseWriter, r *http.Request) {
	sent, err := notify.RunReminder(r.Context(), h.cfg, h.queries)
	if err != nil {
		log.Printf("[debug] send-reminder: %v", err)
		http.Error(w, "failed to send reminder", http.StatusInternalServerError)
		return
	}

	if sent == 0 {
		log.Println("[debug] send-reminder: no medications below threshold, no email sent")
	} else {
		log.Printf("[debug] send-reminder: sent reminder for %d medication(s) at %s", sent, time.Now().Format(time.RFC3339))
	}

	http.Redirect(w, r, "/", http.StatusFound)
}
