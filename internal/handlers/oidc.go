package handlers

import (
	"context"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/draptik/mediplan/internal/middleware"
	"github.com/draptik/mediplan/internal/sso"
)

const (
	// OIDCLoginPath starts a login at the OIDC provider.
	OIDCLoginPath = "/login/oidc"
	// OIDCCallbackPath is where the provider sends the browser back to.
	OIDCCallbackPath = "/login/oidc/callback"

	flowCookieName = "mediplan_oidc"
	// flowTTL is how long the user may take at the provider.
	flowTTL = 10 * time.Minute

	oidcErrorParam = "oidcError"
)

// oidcError says why an OIDC login ended back on the login page. It is the
// parameter's value in the URL, so only known values are ever shown.
type oidcError string

const (
	oidcFailed     oidcError = "failed"      // canceled, rejected or provider unreachable
	oidcNotAllowed oidcError = "not-allowed" // signed in, but with an account that may not use MediPlan
)

func (e oidcError) message(providerName string) string {
	switch e {
	case oidcFailed:
		return "Logging in with " + providerName + " failed."
	case oidcNotAllowed:
		return "Your " + providerName + " account is not allowed to use MediPlan."
	default:
		return ""
	}
}

type identityProvider interface {
	AuthCodeURL(ctx context.Context, flow sso.Flow) (string, error)
	Username(ctx context.Context, code string, flow sso.Flow) (string, error)
}

// OIDCHandler is the optional login through an OIDC provider. It ends in the
// same session cookie as the password login.
type OIDCHandler struct {
	provider        identityProvider
	allowedUsername string
	secret          string
	sessionTTL      time.Duration
	secureCookies   bool
}

// NewOIDCHandler lets only allowedUsername in: the provider may well have
// other users, and MediPlan has a single one. appURL decides whether cookies
// are Secure, because behind a TLS proxy the app itself only sees plain HTTP.
func NewOIDCHandler(
	provider identityProvider, allowedUsername, secret string, sessionTTL time.Duration, appURL string,
) *OIDCHandler {
	return &OIDCHandler{
		provider:        provider,
		allowedUsername: allowedUsername,
		secret:          secret,
		sessionTTL:      sessionTTL,
		secureCookies:   strings.HasPrefix(strings.ToLower(appURL), "https://"),
	}
}

func (h *OIDCHandler) Start(w http.ResponseWriter, r *http.Request) {
	flow := sso.NewFlow()

	authURL, err := h.provider.AuthCodeURL(r.Context(), flow)
	if err != nil {
		log.Printf("oidc login failed: %v", err)
		backToLogin(w, r, oidcFailed)
		return
	}

	h.setFlowCookie(w, flow.Encode(), int(flowTTL.Seconds()))
	http.Redirect(w, r, authURL, http.StatusFound)
}

func (h *OIDCHandler) Callback(w http.ResponseWriter, r *http.Request) {
	// A flow is good for one attempt, whatever its outcome.
	h.setFlowCookie(w, "", -1)

	query := r.URL.Query()

	flow, ok := flowFromCookie(r)
	if !ok || !flow.MatchesState(query.Get("state")) {
		log.Print("oidc login failed: callback doesn't belong to a login started in this browser")
		backToLogin(w, r, oidcFailed)
		return
	}

	if reason := query.Get("error"); reason != "" {
		log.Printf("oidc login failed: provider answered %q (%q)", reason, query.Get("error_description"))
		backToLogin(w, r, oidcFailed)
		return
	}

	username, err := h.provider.Username(r.Context(), query.Get("code"), flow)
	if err != nil {
		log.Printf("oidc login failed: %v", err)
		backToLogin(w, r, oidcFailed)
		return
	}

	if !strings.EqualFold(username, h.allowedUsername) {
		log.Printf("oidc login refused: %q is not OIDC_USERNAME", username)
		backToLogin(w, r, oidcNotAllowed)
		return
	}

	log.Printf("%q logged in through OIDC", username)
	middleware.SetSession(w, h.secret, middleware.SessionOptions{
		TTL:        h.sessionTTL,
		Persistent: true,
		Secure:     h.secureCookies,
	})
	http.Redirect(w, r, "/", http.StatusFound)
}

// setFlowCookie is SameSite=Lax like the session cookie: the callback is a
// top-level GET coming from the provider's site.
func (h *OIDCHandler) setFlowCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     flowCookieName,
		Value:    value,
		Path:     OIDCLoginPath,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.secureCookies,
		SameSite: http.SameSiteLaxMode,
	})
}

func flowFromCookie(r *http.Request) (sso.Flow, bool) {
	cookie, err := r.Cookie(flowCookieName)
	if err != nil {
		return sso.Flow{}, false
	}

	flow, err := sso.ParseFlow(cookie.Value)

	return flow, err == nil
}

func backToLogin(w http.ResponseWriter, r *http.Request, reason oidcError) {
	http.Redirect(w, r, "/login?"+oidcErrorParam+"="+url.QueryEscape(string(reason)), http.StatusFound)
}
