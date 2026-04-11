// Package cron schedules and runs periodic background jobs.
package cron

import (
	"context"
	"log"
	"time"

	"github.com/robfig/cron/v3"

	"github.com/draptik/mediplan/internal/config"
	"github.com/draptik/mediplan/internal/db"
	"github.com/draptik/mediplan/internal/notify"
)

// Start registers the daily reminder job and starts the in-process scheduler.
// It returns the cron instance so the caller can stop it on shutdown.
func Start(cfg *config.Config, queries *db.Queries) *cron.Cron {
	loc, err := time.LoadLocation(cfg.Timezone)
	if err != nil {
		log.Printf("[cron] unknown timezone %q, falling back to UTC: %v", cfg.Timezone, err)
		loc = time.UTC
	}

	c := cron.New(cron.WithLocation(loc))

	_, err = c.AddFunc("0 8 * * *", func() {
		runReminder(cfg, queries)
	})
	if err != nil {
		log.Fatalf("[cron] failed to register reminder job: %v", err)
	}

	c.Start()
	log.Printf("[cron] reminder job scheduled daily at 08:00 %s", loc)

	return c
}

func runReminder(cfg *config.Config, queries *db.Queries) {
	ctx := context.Background()

	items, err := notify.BuildReminderItems(ctx, queries)
	if err != nil {
		log.Printf("[cron] reminder: failed to load medications: %v", err)
		return
	}

	if len(items) == 0 {
		log.Println("[cron] reminder: no medications below threshold, skipping email")
		return
	}

	if err := notify.SendReminder(cfg, items); err != nil {
		log.Printf("[cron] reminder: failed to send email: %v", err)
		return
	}

	log.Printf("[cron] reminder: sent for %d medication(s) at %s", len(items), time.Now().Format(time.RFC3339))
}
