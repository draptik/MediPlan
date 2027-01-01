package sso_test

import (
	"io"
	"log"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/draptik/mediplan/internal/handlers"
	"github.com/draptik/mediplan/internal/middleware"
	"github.com/draptik/mediplan/internal/sso"
	"github.com/draptik/mediplan/internal/view"
)

const sessionSecret = "session-secret"

// newApp serves the login routes the way cmd/server wires them up.
func newApp(t *testing.T, provider *fakeProvider) *httptest.Server {
	t.Helper()
	t.Chdir("../..") // templates are read relative to the repo root

	prevOutput := log.Writer()
	log.SetOutput(io.Discard)
	t.Cleanup(func() { log.SetOutput(prevOutput) })

	mux := http.NewServeMux()
	app := httptest.NewServer(mux)
	t.Cleanup(app.Close)

	client := sso.NewClient(sso.Settings{
		IssuerURL:    provider.URL,
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  app.URL + handlers.OIDCCallbackPath,
	})
	oidcHandler := handlers.NewOIDCHandler(client, "alice", sessionSecret, 30*24*time.Hour, app.URL)
	authHandler := handlers.NewAuthHandler("admin", "password", sessionSecret, time.Hour,
		&view.OIDCLogin{ProviderName: "Authelia", URL: app.URL + handlers.OIDCLoginPath})

	mux.HandleFunc("GET /login", authHandler.LoginPage)
	mux.HandleFunc("GET "+handlers.OIDCLoginPath, oidcHandler.Start)
	mux.HandleFunc("GET "+handlers.OIDCCallbackPath, oidcHandler.Callback)
	mux.Handle("GET /", middleware.RequireAuth(sessionSecret)(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, "dashboard")
		})))

	return app
}

// newBrowser keeps cookies and follows redirects.
func newBrowser(t *testing.T) *http.Client {
	t.Helper()

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookie jar: %v", err)
	}

	return &http.Client{Jar: jar}
}

// open returns where the browser ends up, as path and query, and the page.
func open(t *testing.T, browser *http.Client, target string) (location, body string) {
	t.Helper()

	resp, err := browser.Get(target)
	if err != nil {
		t.Fatalf("GET %s: %v", target, err)
	}
	defer func() { _ = resp.Body.Close() }()

	content, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}

	return resp.Request.URL.RequestURI(), string(content)
}

func assertRefused(t *testing.T, app *httptest.Server, browser *http.Client, location, wantError string) {
	t.Helper()

	if want := "/login?oidcError=" + wantError; location != want {
		t.Errorf("ended at %q, want %q", location, want)
	}

	if home, _ := open(t, browser, app.URL+"/"); home != "/login" {
		t.Errorf("home led to %q, want /login: there must be no session", home)
	}
}

func TestLogin_AllowedUserReachesDashboard(t *testing.T) {
	app := newApp(t, newFakeProvider(t))

	location, body := open(t, newBrowser(t), app.URL+handlers.OIDCLoginPath)

	if location != "/" || body != "dashboard" {
		t.Errorf("ended at %q with %q, want the dashboard", location, body)
	}
}

func TestLogin_UsernameIgnoresCase(t *testing.T) {
	provider := newFakeProvider(t)
	provider.username = "Alice"
	app := newApp(t, provider)

	if location, _ := open(t, newBrowser(t), app.URL+handlers.OIDCLoginPath); location != "/" {
		t.Errorf("ended at %q, want /", location)
	}
}

func TestLogin_OtherUserIsRefused(t *testing.T) {
	provider := newFakeProvider(t)
	provider.username = "bob"
	app := newApp(t, provider)
	browser := newBrowser(t)

	location, body := open(t, browser, app.URL+handlers.OIDCLoginPath)

	assertRefused(t, app, browser, location, "not-allowed")
	if !strings.Contains(body, "Your Authelia account is not allowed to use MediPlan.") {
		t.Error("expected the login page to say that the account is not allowed")
	}
}

func TestLogin_FailsWhen(t *testing.T) {
	tests := map[string]func(*fakeProvider){
		"user cancels":                 func(p *fakeProvider) { p.denied = true },
		"nonce differs":                func(p *fakeProvider) { p.nonceOverride = "other" },
		"token is for another client":  func(p *fakeProvider) { p.audience = "other" },
		"ID token is missing":          func(p *fakeProvider) { p.omitIDToken = true },
		"userinfo is someone else's":   func(p *fakeProvider) { p.userinfoSubject = "other" },
		"userinfo has no username":     func(p *fakeProvider) { p.username = "" },
		"provider can't be reached":    func(p *fakeProvider) { p.down = true },
		"ID token has a forged signer": func(p *fakeProvider) { p.key = newFakeProvider(t).key },
	}

	for name, breakProvider := range tests {
		t.Run(name, func(t *testing.T) {
			provider := newFakeProvider(t)
			breakProvider(provider)
			app := newApp(t, provider)
			browser := newBrowser(t)

			location, body := open(t, browser, app.URL+handlers.OIDCLoginPath)

			assertRefused(t, app, browser, location, "failed")
			if !strings.Contains(body, "Logging in with Authelia failed.") {
				t.Error("expected the login page to say that the login failed")
			}
		})
	}
}

func TestLogin_WorksAgainOnceProviderIsBack(t *testing.T) {
	provider := newFakeProvider(t)
	app := newApp(t, provider)
	browser := newBrowser(t)

	provider.down = true
	location, _ := open(t, browser, app.URL+handlers.OIDCLoginPath)
	assertRefused(t, app, browser, location, "failed")

	provider.down = false
	if location, _ := open(t, browser, app.URL+handlers.OIDCLoginPath); location != "/" {
		t.Errorf("ended at %q, want / once the provider is back", location)
	}
}

// A callback link sent to someone else must not log their browser in.
func TestLogin_CallbackFromAnotherBrowserIsRefused(t *testing.T) {
	app := newApp(t, newFakeProvider(t))

	attacker := newBrowser(t)
	var callback *url.URL
	attacker.CheckRedirect = func(r *http.Request, _ []*http.Request) error {
		if r.URL.Path == handlers.OIDCCallbackPath {
			callback = r.URL
			return http.ErrUseLastResponse
		}
		return nil
	}
	open(t, attacker, app.URL+handlers.OIDCLoginPath)
	if callback == nil {
		t.Fatal("the provider didn't redirect to the callback")
	}

	victim := newBrowser(t)
	location, _ := open(t, victim, callback.String())

	assertRefused(t, app, victim, location, "failed")
}
