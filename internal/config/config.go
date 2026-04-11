// Package config loads and exposes application configuration from environment variables.
package config

import (
	"os"
)

type Config struct {
	DatabaseURL   string
	AdminUser     string
	AdminPass     string
	SessionSecret string
	SMTPHost      string
	SMTPPort      string
	SMTPUser      string
	SMTPPass      string
	NotifyEmail   string
	AppURL        string
	Timezone      string
	DebugMode     bool
}

func Load() *Config {
	return &Config{
		DatabaseURL:   mustEnv("DATABASE_URL"),
		AdminUser:     mustEnv("ADMIN_USER"),
		AdminPass:     mustEnv("ADMIN_PASS"),
		SessionSecret: mustEnv("SESSION_SECRET"),
		SMTPHost:      mustEnv("SMTP_HOST"),
		SMTPPort:      getEnv("SMTP_PORT", "587"),
		SMTPUser:      mustEnv("SMTP_USER"),
		SMTPPass:      mustEnv("SMTP_PASS"),
		NotifyEmail:   mustEnv("NOTIFY_EMAIL"),
		AppURL:        getEnv("APP_URL", "http://localhost:8080"),
		Timezone:      getEnv("TIMEZONE", "Europe/Berlin"),
		DebugMode:     getEnv("DEBUG_MODE", "") == "true",
	}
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
