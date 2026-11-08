// Package config loads and exposes application configuration from environment variables.
package config

import (
	"errors"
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

// Load reads the configuration from the environment. It reports every missing
// or invalid variable at once, so a misconfigured deployment can be fixed in
// one pass.
func Load() (*Config, error) {
	var errs []error
	required := func(key string) string {
		v, err := requireEnv(key)
		errs = append(errs, err)
		return v
	}

	hour, minute, err := parseNotifyTime(getEnv("NOTIFY_TIME", "08:00"))
	if err != nil {
		errs = append(errs, fmt.Errorf("invalid NOTIFY_TIME: %w", err))
	}

	rememberMeRaw := getEnv("REMEMBER_ME_DAYS", "30")
	rememberMeDays, err := strconv.Atoi(rememberMeRaw)
	if err != nil || rememberMeDays <= 0 {
		errs = append(errs, fmt.Errorf("invalid REMEMBER_ME_DAYS: must be a positive integer, got %q", rememberMeRaw))
	}

	cfg := &Config{
		DatabaseURL:    required("DATABASE_URL"),
		AdminUser:      required("ADMIN_USER"),
		AdminPass:      required("ADMIN_PASS"),
		SessionSecret:  required("SESSION_SECRET"),
		SMTPHost:       required("SMTP_HOST"),
		SMTPPort:       getEnv("SMTP_PORT", "587"),
		SMTPUser:       required("SMTP_USER"),
		SMTPPass:       required("SMTP_PASS"),
		NotifyEmail:    required("NOTIFY_EMAIL"),
		NotifyHour:     hour,
		NotifyMinute:   minute,
		AppURL:         getEnv("APP_URL", "http://localhost:8080"),
		Timezone:       getEnv("TIMEZONE", "Europe/Berlin"),
		DebugMode:      getEnv("DEBUG_MODE", "") == "true",
		RememberMeDays: rememberMeDays,
	}

	if err := errors.Join(errs...); err != nil {
		return nil, err
	}

	return cfg, nil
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

func requireEnv(key string) (string, error) {
	v := os.Getenv(key)
	if v == "" {
		return "", fmt.Errorf("missing required environment variable: %s", key)
	}

	return v, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}

	return fallback
}
