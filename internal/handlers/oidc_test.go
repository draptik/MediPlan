package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/draptik/mediplan/internal/sso"
	"github.com/draptik/mediplan/internal/view"
)

// The whole login against a provider is tested in internal/sso; these tests
// cover the cookies and the login page.

type stubProvider struct{}

func (stubProvider) AuthCodeURL(context.Context, sso.Flow) (string, error) {
	return "https://auth.example.org/authorize", nil
}

func (stubProvider) Username(context.Context, string, sso.Flow) (string, error) {
	return "alice", nil
}

var oidcLink = &view.OIDCLogin{ProviderName: "Authelia", URL: "https://mediplan.example.org/login/oidc"}

func newTestOIDCHandler(appURL string) *OIDCHandler {
	return NewOIDCHandler(stubProvider{}, "alice", testSecret, testRememberTTL, appURL)
}

func cookieNamed(t *testing.T, w *httptest.ResponseRecorder, name string) *http.Cookie {
	t.Helper()

	for _, c := range w.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("no cookie named %s", name)

	return nil
}

func callback(h *OIDCHandler) *httptest.ResponseRecorder {
	flow := sso.NewFlow()
	r := httptest.NewRequest(http.MethodGet, OIDCCallbackPath+"?code=c&state="+flow.State, http.NoBody)
	r.AddCookie(&http.Cookie{Name: flowCookieName, Value: flow.Encode()})
	w := httptest.NewRecorder()
	h.Callback(w, r)

	return w
}

func TestOIDCStart_FlowCookie(t *testing.T) {
	w := httptest.NewRecorder()
	newTestOIDCHandler("https://mediplan.example.org").
		Start(w, httptest.NewRequest(http.MethodGet, OIDCLoginPath, http.NoBody))

	cookie := cookieNamed(t, w, flowCookieName)
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != OIDCLoginPath {
		t.Errorf("cookie = %v, want HttpOnly, Lax and limited to %s", cookie, OIDCLoginPath)
	}
	if cookie.MaxAge != 600 {
		t.Errorf("MaxAge = %d, want 600", cookie.MaxAge)
	}
}

func TestOIDCCallback_SessionIsPersistentAndFlowCookieGone(t *testing.T) {
	w := callback(newTestOIDCHandler("https://mediplan.example.org"))

	if got, want := cookieNamed(t, w, "mediplan_session").MaxAge, int(testRememberTTL.Seconds()); got != want {
		t.Errorf("session MaxAge = %d, want %d", got, want)
	}
	if got := cookieNamed(t, w, flowCookieName).MaxAge; got != -1 {
		t.Errorf("flow cookie MaxAge = %d, want -1", got)
	}
}

func TestOIDCCallback_RefusesWrongState(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, OIDCCallbackPath+"?code=c&state=other", http.NoBody)
	r.AddCookie(&http.Cookie{Name: flowCookieName, Value: sso.NewFlow().Encode()})
	w := httptest.NewRecorder()
	newTestOIDCHandler("https://mediplan.example.org").Callback(w, r)

	if hasSessionCookie(w) {
		t.Error("session cookie must NOT be set when the state is wrong")
	}
	if loc := w.Header().Get("Location"); loc != "/login?oidcError=failed" {
		t.Errorf("redirect location = %q, want the login page with an error", loc)
	}
}

func TestOIDCCookies_SecureExactlyForHTTPS(t *testing.T) {
	for appURL, want := range map[string]bool{
		"https://mediplan.example.org": true,
		"HTTPS://mediplan.example.org": true,
		"http://localhost:8080":        false,
	} {
		for _, c := range callback(newTestOIDCHandler(appURL)).Result().Cookies() {
			if c.Secure != want {
				t.Errorf("%s: %s Secure = %v, want %v", appURL, c.Name, c.Secure, want)
			}
		}
	}
}

func loginPage(t *testing.T, link *view.OIDCLogin, target string) string {
	t.Helper()
	t.Chdir("../..")

	w := httptest.NewRecorder()
	NewAuthHandler(testUser, testPass, testSecret, testRememberTTL, link).
		LoginPage(w, httptest.NewRequest(http.MethodGet, target, http.NoBody))

	return w.Body.String()
}

func TestLoginPage_LinksToOIDCLogin(t *testing.T) {
	html := loginPage(t, oidcLink, "/login")

	if !strings.Contains(html, `href="https://mediplan.example.org/login/oidc"`) ||
		!strings.Contains(html, "Log in with Authelia") {
		t.Error("expected an absolute link to the OIDC login")
	}
	if strings.Contains(html, `class="error"`) {
		t.Error("expected no error without oidcError")
	}
}

func TestLoginPage_WithoutOIDC(t *testing.T) {
	html := loginPage(t, nil, "/login?oidcError=failed")

	if strings.Contains(html, "Log in with") || strings.Contains(html, `class="error"`) {
		t.Error("expected neither an OIDC link nor an OIDC error")
	}
}

func TestLoginPage_IgnoresUnknownError(t *testing.T) {
	if html := loginPage(t, oidcLink, "/login?oidcError=made-up"); strings.Contains(html, `class="error"`) {
		t.Error("an unknown oidcError must not show an error")
	}
}

func TestLogin_WrongPasswordKeepsOIDCLink(t *testing.T) {
	t.Chdir("../..")

	r := httptest.NewRequest(http.MethodPost, "/login", http.NoBody)
	w := httptest.NewRecorder()
	NewAuthHandler(testUser, testPass, testSecret, testRememberTTL, oidcLink).Login(w, r)

	if !strings.Contains(w.Body.String(), "Log in with Authelia") {
		t.Error("expected the OIDC link after a failed password login")
	}
}
