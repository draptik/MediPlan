// Package config loads and exposes application configuration from environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	DatabaseURL    string
	AdminUser      string
	AdminPass      string
	SessionSecret  string
	SMTPHost       string
	SMTPPort       string
	SMTPUser       string
	SMTPPass       string
	NotifyEmail    string
	NotifyHour     int
	NotifyMinute   int
	AppURL         string
	Timezone       string
	DebugMode      bool
	RememberMeDays int
}

func Load() *Config {
	hour, minute, err := parseNotifyTime(getEnv("NOTIFY_TIME", "08:00"))
	if err != nil {
		panic(fmt.Sprintf("invalid NOTIFY_TIME: %v", err))
	}

	rememberMeDays, err := strconv.Atoi(getEnv("REMEMBER_ME_DAYS", "30"))
	if err != nil || rememberMeDays <= 0 {
		panic(fmt.Sprintf("invalid REMEMBER_ME_DAYS: must be a positive integer, got %q", getEnv("REMEMBER_ME_DAYS", "30")))
	}

	return &Config{
		DatabaseURL:    mustEnv("DATABASE_URL"),
		AdminUser:      mustEnv("ADMIN_USER"),
		AdminPass:      mustEnv("ADMIN_PASS"),
		SessionSecret:  mustEnv("SESSION_SECRET"),
		SMTPHost:       mustEnv("SMTP_HOST"),
		SMTPPort:       getEnv("SMTP_PORT", "587"),
		SMTPUser:       mustEnv("SMTP_USER"),
		SMTPPass:       mustEnv("SMTP_PASS"),
		NotifyEmail:    mustEnv("NOTIFY_EMAIL"),
		NotifyHour:     hour,
		NotifyMinute:   minute,
		AppURL:         getEnv("APP_URL", "http://localhost:8080"),
		Timezone:       getEnv("TIMEZONE", "Europe/Berlin"),
		DebugMode:      getEnv("DEBUG_MODE", "") == "true",
		RememberMeDays: rememberMeDays,
	}
}

// parseNotifyTime parses a time string in "HH:MM" format and returns the hour and minute.
func parseNotifyTime(s string) (hour, minute int, err error) {
	parts := strings.SplitN(s, ":", 2)
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("expected HH:MM format, got %q", s)
	}

	hour, err = strconv.Atoi(parts[0])
	if err != nil || hour < 0 || hour > 23 {
		return 0, 0, fmt.Errorf("hour must be 00–23, got %q", parts[0])
	}

	minute, err = strconv.Atoi(parts[1])
	if err != nil || minute < 0 || minute > 59 {
		return 0, 0, fmt.Errorf("minute must be 00–59, got %q", parts[1])
	}

	return hour, minute, nil
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic("missing required environment variable: " + key)
	}

	return v
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}

	return fallback
}
