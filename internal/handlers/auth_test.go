package handlers

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

const (
	testUser        = "admin"
	testPass        = "s3cret"
	testSecret      = "signing-secret"
	testRememberTTL = 30 * 24 * time.Hour
)

// loginRequest posts credentials to the login handler. The handler renders
// templates relative to the repo root, so callers chdir there first.
func loginRequest(t *testing.T, username, password string, remember bool) *httptest.ResponseRecorder {
	t.Helper()
	t.Chdir("../..")

	values := url.Values{"username": {username}, "password": {password}}
	if remember {
		values.Set("remember", "1")
	}
	r := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(values.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	w := httptest.NewRecorder()
	NewAuthHandler(testUser, testPass, testSecret, testRememberTTL, nil).Login(w, r)

	return w
}

func hasSessionCookie(w *httptest.ResponseRecorder) bool {
	for _, c := range w.Result().Cookies() {
		if c.Name == "mediplan_session" && c.Value != "" {
			return true
		}
	}

	return false
}

func sessionCookie(w *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range w.Result().Cookies() {
		if c.Name == "mediplan_session" {
			return c
		}
	}

	return nil
}

func TestLogin_ValidCredentialsSetsSessionAndRedirects(t *testing.T) {
	w := loginRequest(t, testUser, testPass, false)

	if w.Code != http.StatusFound {
		t.Errorf("status = %d, want %d", w.Code, http.StatusFound)
	}

	if loc := w.Header().Get("Location"); loc != "/" {
		t.Errorf("redirect location = %q, want /", loc)
	}

	if !hasSessionCookie(w) {
		t.Error("expected a session cookie to be set on successful login")
	}
}

func TestLogin_TrimsWhitespaceFromUsername(t *testing.T) {
	w := loginRequest(t, "  "+testUser+"  ", testPass, false)

	if w.Code != http.StatusFound {
		t.Errorf("status = %d, want %d", w.Code, http.StatusFound)
	}

	if !hasSessionCookie(w) {
		t.Error("expected a session cookie to be set when the username has surrounding whitespace")
	}
}

func TestLogin_DoesNotTrimWhitespaceFromPassword(t *testing.T) {
	w := loginRequest(t, testUser, "  "+testPass+"  ", false)

	if hasSessionCookie(w) {
		t.Error("password whitespace must not be trimmed, so a padded password should fail")
	}
}

func TestLogin_WrongPasswordDoesNotAuthenticate(t *testing.T) {
	w := loginRequest(t, testUser, "wrong-password", true)

	// Re-renders the login page (200), does not redirect.
	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", w.Code, http.StatusOK)
	}

	if hasSessionCookie(w) {
		t.Error("session cookie must NOT be set when the password is wrong")
	}

	if !strings.Contains(w.Body.String(), "Invalid username or password.") {
		t.Error("expected an error message in the re-rendered login page")
	}

	if !strings.Contains(w.Body.String(), `value="admin"`) {
		t.Error("expected the submitted username to be preserved after a failed login")
	}

	if !strings.Contains(w.Body.String(), "checked") {
		t.Error("expected the remember-me checkbox to stay checked after a failed login")
	}
}

func TestLogin_WrongUsernameDoesNotAuthenticate(t *testing.T) {
	w := loginRequest(t, "intruder", testPass, false)

	if hasSessionCookie(w) {
		t.Error("session cookie must NOT be set when the username is wrong")
	}
}

func TestLogin_EmptyCredentialsDoNotAuthenticate(t *testing.T) {
	w := loginRequest(t, "", "", false)

	if hasSessionCookie(w) {
		t.Error("session cookie must NOT be set for empty credentials")
	}
}

func TestLogin_RememberMeSetsMaxAge(t *testing.T) {
	w := loginRequest(t, testUser, testPass, true)

	cookie := sessionCookie(w)
	if cookie == nil {
		t.Fatal("expected a session cookie to be set")
	}

	if cookie.MaxAge <= 0 {
		t.Errorf("MaxAge = %d, want > 0 when remember-me is checked", cookie.MaxAge)
	}
}

func TestLogin_WithoutRememberMeHasNoMaxAge(t *testing.T) {
	w := loginRequest(t, testUser, testPass, false)

	cookie := sessionCookie(w)
	if cookie == nil {
		t.Fatal("expected a session cookie to be set")
	}

	if cookie.MaxAge != 0 {
		t.Errorf("MaxAge = %d, want 0 when remember-me is unchecked", cookie.MaxAge)
	}
}
