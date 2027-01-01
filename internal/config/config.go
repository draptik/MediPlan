// Package config loads and exposes application configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"net/url"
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
	OIDC           *OIDC // nil when the OIDC login is off
}

// OIDC configures the optional login through an OpenID Connect provider.
type OIDC struct {
	IssuerURL    string
	ClientID     string
	ClientSecret string
	Username     string // the only account at the provider that may log in
	ProviderName string // shown on the login page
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

	appURL := strings.TrimRight(getEnv("APP_URL", "http://localhost:8080"), "/")

	oidc, err := loadOIDC(appURL)
	errs = append(errs, err)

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
		AppURL:         appURL,
		Timezone:       getEnv("TIMEZONE", "Europe/Berlin"),
		DebugMode:      getEnv("DEBUG_MODE", "") == "true",
		RememberMeDays: rememberMeDays,
		OIDC:           oidc,
	}

	if err := errors.Join(errs...); err != nil {
		return nil, err
	}

	return cfg, nil
}

// loadOIDC returns nil when no OIDC variable is set. A partial set is an
// error, so a typo doesn't silently turn the login off.
func loadOIDC(appURL string) (*OIDC, error) {
	oidc := &OIDC{
		IssuerURL:    os.Getenv("OIDC_ISSUER_URL"),
		ClientID:     os.Getenv("OIDC_CLIENT_ID"),
		ClientSecret: os.Getenv("OIDC_CLIENT_SECRET"),
		Username:     os.Getenv("OIDC_USERNAME"),
		ProviderName: os.Getenv("OIDC_PROVIDER_NAME"),
	}
	if *oidc == (OIDC{}) {
		return nil, nil
	}

	var errs []error
	for _, key := range []string{"OIDC_ISSUER_URL", "OIDC_CLIENT_ID", "OIDC_CLIENT_SECRET", "OIDC_USERNAME"} {
		_, err := requireEnv(key)
		errs = append(errs, err)
	}

	if err := errors.Join(errs...); err != nil {
		return nil, fmt.Errorf("incomplete OIDC configuration: %w", err)
	}

	if err := errors.Join(validateIssuerURL(oidc.IssuerURL), validateAppURL(appURL)); err != nil {
		return nil, err
	}

	if oidc.ProviderName == "" {
		oidc.ProviderName = "OpenID Connect"
	}

	return oidc, nil
}

// validateIssuerURL allows plain HTTP only for a provider on the same machine,
// since the client secret and the tokens travel over this connection.
func validateIssuerURL(s string) error {
	u, err := parseHTTPURL(s)
	if err != nil {
		return fmt.Errorf("invalid OIDC_ISSUER_URL: %w", err)
	}

	if u.Scheme != "https" && u.Hostname() != "localhost" && u.Hostname() != "127.0.0.1" {
		return errors.New("invalid OIDC_ISSUER_URL: must use https")
	}

	return nil
}

// validateAppURL checks the base of the address the provider redirects to.
func validateAppURL(s string) error {
	if _, err := parseHTTPURL(s); err != nil {
		return fmt.Errorf("invalid APP_URL, needed for the OIDC login: %w", err)
	}

	return nil
}

func parseHTTPURL(s string) (*url.URL, error) {
	u, err := url.Parse(s)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return nil, fmt.Errorf("must be an absolute http(s) URL, got %q", s)
	}

	return u, nil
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
