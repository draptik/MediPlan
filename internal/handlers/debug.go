package handlers

import (
	"context"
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
	items, err := notify.BuildReminderItems(context.Background(), h.queries)
	if err != nil {
		http.Error(w, "failed to load medications", http.StatusInternalServerError)
		return
	}

	if len(items) == 0 {
		log.Println("[debug] send-reminder: no medications below threshold, no email sent")
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	if err := notify.SendReminder(h.cfg, items); err != nil {
		log.Printf("[debug] send-reminder: failed to send email: %v", err)
		http.Error(w, "failed to send reminder email", http.StatusInternalServerError)
		return
	}

	log.Printf("[debug] send-reminder: sent reminder for %d medication(s) at %s", len(items), time.Now().Format(time.RFC3339))
	http.Redirect(w, r, "/", http.StatusFound)
}
