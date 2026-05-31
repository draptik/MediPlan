package handlers

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

const (
	testUser   = "admin"
	testPass   = "s3cret"
	testSecret = "signing-secret"
)

// loginRequest posts credentials to the login handler. The handler renders
// templates relative to the repo root, so callers chdir there first.
func loginRequest(t *testing.T, username, password string) *httptest.ResponseRecorder {
	t.Helper()
	t.Chdir("../..")

	form := url.Values{"username": {username}, "password": {password}}
	r := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	w := httptest.NewRecorder()
	NewAuthHandler(testUser, testPass, testSecret).Login(w, r)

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

func TestLogin_ValidCredentialsSetsSessionAndRedirects(t *testing.T) {
	w := loginRequest(t, testUser, testPass)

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

func TestLogin_WrongPasswordDoesNotAuthenticate(t *testing.T) {
	w := loginRequest(t, testUser, "wrong-password")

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
}

func TestLogin_WrongUsernameDoesNotAuthenticate(t *testing.T) {
	w := loginRequest(t, "intruder", testPass)

	if hasSessionCookie(w) {
		t.Error("session cookie must NOT be set when the username is wrong")
	}
}

func TestLogin_EmptyCredentialsDoNotAuthenticate(t *testing.T) {
	w := loginRequest(t, "", "")

	if hasSessionCookie(w) {
		t.Error("session cookie must NOT be set for empty credentials")
	}
}
