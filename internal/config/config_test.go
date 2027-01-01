package config

import (
	"strings"
	"testing"
)

// --- parseNotifyTime ---

func TestParseNotifyTime_ValidValues(t *testing.T) {
	tests := []struct {
		input                string
		wantHour, wantMinute int
	}{
		{"08:00", 8, 0},
		{"00:00", 0, 0},
		{"23:59", 23, 59},
		{"14:30", 14, 30},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			h, m, err := parseNotifyTime(tt.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if h != tt.wantHour || m != tt.wantMinute {
				t.Errorf("got %d:%02d, want %d:%02d", h, m, tt.wantHour, tt.wantMinute)
			}
		})
	}
}

func TestParseNotifyTime_InvalidValues(t *testing.T) {
	invalid := []string{"8am", "8:00pm", "24:00", "08:60", "abc", "", ":00", "08:"}

	for _, s := range invalid {
		t.Run(s, func(t *testing.T) {
			_, _, err := parseNotifyTime(s)
			if err == nil {
				t.Errorf("expected error for %q, got nil", s)
			}
		})
	}
}

// --- getEnv ---

func TestGetEnv_ReturnsSetValue(t *testing.T) {
	t.Setenv("TEST_GETENV_KEY", "hello")

	got := getEnv("TEST_GETENV_KEY", "fallback")
	if got != "hello" {
		t.Errorf("getEnv = %q, want %q", got, "hello")
	}
}

func TestGetEnv_ReturnsFallbackWhenUnset(t *testing.T) {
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

// --- requireEnv ---

func TestRequireEnv_ReturnsValue(t *testing.T) {
	t.Setenv("TEST_REQUIREENV_KEY", "my-value")

	got, err := requireEnv("TEST_REQUIREENV_KEY")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got != "my-value" {
		t.Errorf("requireEnv = %q, want %q", got, "my-value")
	}
}

func TestRequireEnv_ErrorsWhenUnset(t *testing.T) {
	if _, err := requireEnv("TEST_REQUIREENV_MISSING"); err == nil {
		t.Error("expected error for missing env var, got none")
	}
}

func TestRequireEnv_ErrorsWhenEmpty(t *testing.T) {
	t.Setenv("TEST_REQUIREENV_EMPTY", "")

	if _, err := requireEnv("TEST_REQUIREENV_EMPTY"); err == nil {
		t.Error("expected error for empty env var, got none")
	}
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
	t.Setenv("SMTP_PORT", "")
	t.Setenv("APP_URL", "")
	t.Setenv("TIMEZONE", "")
	t.Setenv("DEBUG_MODE", "")
	t.Setenv("NOTIFY_TIME", "")

	cfg := mustLoad(t)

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

	if cfg.NotifyHour != 8 {
		t.Errorf("NotifyHour = %d, want 8 (default)", cfg.NotifyHour)
	}

	if cfg.NotifyMinute != 0 {
		t.Errorf("NotifyMinute = %d, want 0 (default)", cfg.NotifyMinute)
	}

	if cfg.RememberMeDays != 30 {
		t.Errorf("RememberMeDays = %d, want 30 (default)", cfg.RememberMeDays)
	}
}

func TestLoad_RememberMeDays_CustomValue(t *testing.T) {
	setRequiredEnvVars(t)
	t.Setenv("REMEMBER_ME_DAYS", "7")

	cfg := mustLoad(t)

	if cfg.RememberMeDays != 7 {
		t.Errorf("RememberMeDays = %d, want 7", cfg.RememberMeDays)
	}
}

func TestLoad_RememberMeDays_InvalidValue(t *testing.T) {
	setRequiredEnvVars(t)
	t.Setenv("REMEMBER_ME_DAYS", "not-a-number")

	if _, err := Load(); err == nil {
		t.Error("expected error for invalid REMEMBER_ME_DAYS, got none")
	}
}

func TestLoad_RememberMeDays_NonPositiveValue(t *testing.T) {
	setRequiredEnvVars(t)
	t.Setenv("REMEMBER_ME_DAYS", "0")

	if _, err := Load(); err == nil {
		t.Error("expected error for non-positive REMEMBER_ME_DAYS, got none")
	}
}

func TestLoad_NotifyTime_CustomValue(t *testing.T) {
	setRequiredEnvVars(t)
	t.Setenv("NOTIFY_TIME", "14:30")

	cfg := mustLoad(t)

	if cfg.NotifyHour != 14 {
		t.Errorf("NotifyHour = %d, want 14", cfg.NotifyHour)
	}

	if cfg.NotifyMinute != 30 {
		t.Errorf("NotifyMinute = %d, want 30", cfg.NotifyMinute)
	}
}

func TestLoad_NotifyTime_InvalidFormat(t *testing.T) {
	setRequiredEnvVars(t)
	t.Setenv("NOTIFY_TIME", "8am")

	if _, err := Load(); err == nil {
		t.Error("expected error for invalid NOTIFY_TIME format, got none")
	}
}

func TestLoad_NotifyTime_HourOutOfRange(t *testing.T) {
	setRequiredEnvVars(t)
	t.Setenv("NOTIFY_TIME", "25:00")

	if _, err := Load(); err == nil {
		t.Error("expected error for out-of-range hour, got none")
	}
}

func TestLoad_NotifyTime_MinuteOutOfRange(t *testing.T) {
	setRequiredEnvVars(t)
	t.Setenv("NOTIFY_TIME", "08:60")

	if _, err := Load(); err == nil {
		t.Error("expected error for out-of-range minute, got none")
	}
}

func TestLoad_RequiredFieldsMapped(t *testing.T) {
	setRequiredEnvVars(t)

	cfg := mustLoad(t)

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

	cfg := mustLoad(t)

	if !cfg.DebugMode {
		t.Error("DebugMode should be true when DEBUG_MODE=true")
	}
}

func TestLoad_DebugModeOnlyTrueForExactString(t *testing.T) {
	setRequiredEnvVars(t)
	t.Setenv("DEBUG_MODE", "1")

	cfg := mustLoad(t)

	if cfg.DebugMode {
		t.Error("DebugMode should be false for DEBUG_MODE=1 (only 'true' enables it)")
	}
}

func TestLoad_ReportsAllMissingVariables(t *testing.T) {
	setRequiredEnvVars(t)
	t.Setenv("ADMIN_USER", "")
	t.Setenv("SMTP_HOST", "")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for missing variables, got none")
	}

	for _, key := range []string{"ADMIN_USER", "SMTP_HOST"} {
		if !strings.Contains(err.Error(), key) {
			t.Errorf("error %q does not mention %s", err, key)
		}
	}
}

// --- OIDC ---

func setOIDCEnvVars(t *testing.T) {
	t.Helper()
	setRequiredEnvVars(t)

	for k, v := range map[string]string{
		"APP_URL":            "https://mediplan.example.org/",
		"OIDC_ISSUER_URL":    "https://auth.example.org",
		"OIDC_CLIENT_ID":     "mediplan",
		"OIDC_CLIENT_SECRET": "client-secret",
		"OIDC_USERNAME":      "alice",
		"OIDC_PROVIDER_NAME": "Authelia",
	} {
		t.Setenv(k, v)
	}
}

func TestLoad_OIDCIsOffByDefault(t *testing.T) {
	setRequiredEnvVars(t)

	if cfg := mustLoad(t); cfg.OIDC != nil {
		t.Errorf("OIDC = %+v, want nil", cfg.OIDC)
	}
}

func TestLoad_OIDC(t *testing.T) {
	setOIDCEnvVars(t)

	cfg := mustLoad(t)

	want := OIDC{
		IssuerURL:    "https://auth.example.org",
		ClientID:     "mediplan",
		ClientSecret: "client-secret",
		Username:     "alice",
		ProviderName: "Authelia",
	}
	if cfg.OIDC == nil || *cfg.OIDC != want {
		t.Errorf("OIDC = %+v, want %+v", cfg.OIDC, want)
	}

	if cfg.AppURL != "https://mediplan.example.org" {
		t.Errorf("AppURL = %q, want it without the trailing slash", cfg.AppURL)
	}
}

func TestLoad_OIDCProviderNameHasDefault(t *testing.T) {
	setOIDCEnvVars(t)
	t.Setenv("OIDC_PROVIDER_NAME", "")

	if got := mustLoad(t).OIDC.ProviderName; got != "OpenID Connect" {
		t.Errorf("ProviderName = %q, want the default", got)
	}
}

func TestLoad_OIDCIncomplete(t *testing.T) {
	for _, key := range []string{"OIDC_ISSUER_URL", "OIDC_CLIENT_ID", "OIDC_CLIENT_SECRET", "OIDC_USERNAME"} {
		t.Run(key, func(t *testing.T) {
			setOIDCEnvVars(t)
			t.Setenv(key, "")

			if _, err := Load(); err == nil || !strings.Contains(err.Error(), key) {
				t.Errorf("error = %v, want one that mentions %s", err, key)
			}
		})
	}
}

func TestLoad_OIDCURLs(t *testing.T) {
	tests := []struct {
		key, value string
		valid      bool
	}{
		{"OIDC_ISSUER_URL", "http://auth.example.org", false},
		{"OIDC_ISSUER_URL", "http://localhost:9091", true},
		{"OIDC_ISSUER_URL", "http://127.0.0.1:9091", true},
		{"OIDC_ISSUER_URL", "auth.example.org", false},
		{"OIDC_ISSUER_URL", "https://", false},
		{"OIDC_ISSUER_URL", "ftp://auth.example.org", false},
		{"OIDC_ISSUER_URL", "https://auth example.org", false},
		{"APP_URL", "http://localhost:8080", true},
		{"APP_URL", "mediplan.example.org", false},
	}

	for _, tt := range tests {
		t.Run(tt.key+"="+tt.value, func(t *testing.T) {
			setOIDCEnvVars(t)
			t.Setenv(tt.key, tt.value)

			_, err := Load()
			if tt.valid && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if !tt.valid && (err == nil || !strings.Contains(err.Error(), "invalid "+tt.key)) {
				t.Errorf("error = %v, want invalid %s", err, tt.key)
			}
		})
	}
}

func mustLoad(t *testing.T) *Config {
	t.Helper()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: unexpected error: %v", err)
	}

	return cfg
}
