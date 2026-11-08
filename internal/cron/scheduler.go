// Package cron schedules and runs periodic background jobs.
package cron

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/robfig/cron/v3"

	"github.com/draptik/mediplan/internal/config"
	"github.com/draptik/mediplan/internal/db"
	"github.com/draptik/mediplan/internal/notify"
)

// Start registers the daily reminder job and starts the in-process scheduler.
// It returns the cron instance so the caller can stop it on shutdown.
func Start(cfg *config.Config, queries *db.Queries) (*cron.Cron, error) {
	loc, err := time.LoadLocation(cfg.Timezone)
	if err != nil {
		log.Printf("[cron] unknown timezone %q, falling back to UTC: %v", cfg.Timezone, err)
		loc = time.UTC
	}

	c := cron.New(cron.WithLocation(loc))

	cronExpr := fmt.Sprintf("%d %d * * *", cfg.NotifyMinute, cfg.NotifyHour)
	_, err = c.AddFunc(cronExpr, func() {
		runReminder(cfg, queries)
	})
	if err != nil {
		return nil, fmt.Errorf("register reminder job: %w", err)
	}

	c.Start()
	log.Printf("[cron] reminder job scheduled daily at %02d:%02d %s", cfg.NotifyHour, cfg.NotifyMinute, loc)

	return c, nil
}

func runReminder(cfg *config.Config, queries *db.Queries) {
	sent, err := notify.RunReminder(context.Background(), cfg, queries)
	switch {
	case err != nil:
		log.Printf("[cron] reminder: %v", err)
	case sent == 0:
		log.Println("[cron] reminder: no medications below threshold, skipping email")
	default:
		log.Printf("[cron] reminder: sent for %d medication(s) at %s", sent, time.Now().Format(time.RFC3339))
	}
}
