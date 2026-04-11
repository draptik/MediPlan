package config

import (
	"os"
	"testing"
)

// --- getEnv ---

func TestGetEnv_ReturnsSetValue(t *testing.T) {
	t.Setenv("TEST_GETENV_KEY", "hello")

	got := getEnv("TEST_GETENV_KEY", "fallback")
	if got != "hello" {
		t.Errorf("getEnv = %q, want %q", got, "hello")
	}
}

func TestGetEnv_ReturnsFallbackWhenUnset(t *testing.T) {
	os.Unsetenv("TEST_GETENV_UNSET")

	got := getEnv("TEST_GETENV_UNSET", "fallback")
	if got != "fallback" {
		t.Errorf("getEnv = %q, want %q", got, "fallback")
	}
}

func TestGetEnv_ReturnsFallbackWhenEmpty(t *testing.T) {
	t.Setenv("TEST_GETENV_EMPTY", "")

	got := getEnv("TEST_GETENV_EMPTY", "fallback")
	if got != "fallback" {
		t.Errorf("getEnv = %q, want %q", got, "fallback")
	}
}

// --- mustEnv ---

func TestMustEnv_ReturnsValue(t *testing.T) {
	t.Setenv("TEST_MUSTENV_KEY", "my-value")

	got := mustEnv("TEST_MUSTENV_KEY")
	if got != "my-value" {
		t.Errorf("mustEnv = %q, want %q", got, "my-value")
	}
}

func TestMustEnv_PanicsWhenUnset(t *testing.T) {
	os.Unsetenv("TEST_MUSTENV_MISSING")

	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic for missing env var, got none")
		}
	}()

	mustEnv("TEST_MUSTENV_MISSING")
}

func TestMustEnv_PanicsWhenEmpty(t *testing.T) {
	t.Setenv("TEST_MUSTENV_EMPTY", "")

	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic for empty env var, got none")
		}
	}()

	mustEnv("TEST_MUSTENV_EMPTY")
}

// --- Load ---

// requiredEnvVars sets all environment variables that Load requires.
// t.Setenv cleans them up automatically after each test.
func setRequiredEnvVars(t *testing.T) {
	t.Helper()

	for k, v := range map[string]string{
		"DATABASE_URL":   "postgres://user:pass@localhost/db",
		"ADMIN_USER":     "admin",
		"ADMIN_PASS":     "secret",
		"SESSION_SECRET": "session-key",
		"SMTP_HOST":      "smtp.example.com",
		"SMTP_USER":      "user@example.com",
		"SMTP_PASS":      "smtp-pass",
		"NOTIFY_EMAIL":   "notify@example.com",
	} {
		t.Setenv(k, v)
	}
}

func TestLoad_DefaultValues(t *testing.T) {
	setRequiredEnvVars(t)
	os.Unsetenv("SMTP_PORT")
	os.Unsetenv("APP_URL")
	os.Unsetenv("TIMEZONE")
	os.Unsetenv("DEBUG_MODE")

	cfg := Load()

	if cfg.SMTPPort != "587" {
		t.Errorf("SMTPPort = %q, want %q (default)", cfg.SMTPPort, "587")
	}

	if cfg.AppURL != "http://localhost:8080" {
		t.Errorf("AppURL = %q, want %q (default)", cfg.AppURL, "http://localhost:8080")
	}

	if cfg.Timezone != "Europe/Berlin" {
		t.Errorf("Timezone = %q, want %q (default)", cfg.Timezone, "Europe/Berlin")
	}

	if cfg.DebugMode {
		t.Error("DebugMode should be false by default")
	}
}

func TestLoad_RequiredFieldsMapped(t *testing.T) {
	setRequiredEnvVars(t)

	cfg := Load()

	if cfg.DatabaseURL != "postgres://user:pass@localhost/db" {
		t.Errorf("DatabaseURL = %q, want %q", cfg.DatabaseURL, "postgres://user:pass@localhost/db")
	}

	if cfg.AdminUser != "admin" {
		t.Errorf("AdminUser = %q, want %q", cfg.AdminUser, "admin")
	}

	if cfg.SMTPHost != "smtp.example.com" {
		t.Errorf("SMTPHost = %q, want %q", cfg.SMTPHost, "smtp.example.com")
	}

	if cfg.NotifyEmail != "notify@example.com" {
		t.Errorf("NotifyEmail = %q, want %q", cfg.NotifyEmail, "notify@example.com")
	}
}

func TestLoad_DebugModeTrue(t *testing.T) {
	setRequiredEnvVars(t)
	t.Setenv("DEBUG_MODE", "true")

	cfg := Load()

	if !cfg.DebugMode {
		t.Error("DebugMode should be true when DEBUG_MODE=true")
	}
}

func TestLoad_DebugModeOnlyTrueForExactString(t *testing.T) {
	setRequiredEnvVars(t)
	t.Setenv("DEBUG_MODE", "1")

	cfg := Load()

	if cfg.DebugMode {
		t.Error("DebugMode should be false for DEBUG_MODE=1 (only 'true' enables it)")
	}
}
