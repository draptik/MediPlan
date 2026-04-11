// Package notify handles sending email reminders for medication reorders.
package notify

import (
	"fmt"
	"net/smtp"
	"strings"

	"github.com/draptik/mediplan/internal/config"
)

type ReminderItem struct {
	Name          string
	UnitsLeft     int
	DaysRemaining int
}

func SendReminder(cfg *config.Config, items []ReminderItem) error {
	if len(items) == 0 {
		return nil
	}

	subject := "MediPlan: medication reorder reminder"
	if hasUrgent(items) {
		subject = "MediPlan: URGENT — medication running out"
	}

	body := buildBody(items, cfg.AppURL)
	msg := fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\n\r\n%s",
		cfg.SMTPUser, cfg.NotifyEmail, subject, body,
	)

	auth := smtp.PlainAuth("", cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPHost)
	addr := cfg.SMTPHost + ":" + cfg.SMTPPort

	return smtp.SendMail(addr, auth, cfg.SMTPUser, []string{cfg.NotifyEmail}, []byte(msg))
}

func hasUrgent(items []ReminderItem) bool {
	for _, item := range items {
		if item.DaysRemaining <= 0 {
			return true
		}
	}

	return false
}

func buildBody(items []ReminderItem, appURL string) string {
	var sb strings.Builder

	sb.WriteString("The following medications need attention:\n\n")

	for _, item := range items {
		if item.DaysRemaining <= 0 {
			fmt.Fprintf(&sb, "  ⚠ %s — OUT OF STOCK (%d units left)\n", item.Name, item.UnitsLeft)
		} else {
			fmt.Fprintf(&sb, "  • %s — %d days remaining (%d units)\n", item.Name, item.DaysRemaining, item.UnitsLeft)
		}
	}

	sb.WriteString("\n")
	sb.WriteString(appURL + "\n")

	return sb.String()
}
