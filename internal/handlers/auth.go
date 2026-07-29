package handlers

import (
	"crypto/subtle"
	"net/http"
	"strings"
	"time"

	"github.com/draptik/mediplan/internal/middleware"
	"github.com/draptik/mediplan/internal/view"
)

type AuthHandler struct {
	adminUser   string
	adminPass   string
	secret      string
	rememberTTL time.Duration
}

func NewAuthHandler(adminUser, adminPass, secret string, rememberTTL time.Duration) *AuthHandler {
	return &AuthHandler{
		adminUser:   adminUser,
		adminPass:   adminPass,
		secret:      secret,
		rememberTTL: rememberTTL,
	}
}

func (h *AuthHandler) LoginPage(w http.ResponseWriter, r *http.Request) {
	render(w, "login", view.LoginFormView{})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")
	remember := r.FormValue("remember") != ""

	// Compute both comparisons before branching so a short-circuit can't
	// leak which field (username vs. password) was wrong via timing.
	userOK := subtle.ConstantTimeCompare([]byte(username), []byte(h.adminUser)) == 1
	passOK := subtle.ConstantTimeCompare([]byte(password), []byte(h.adminPass)) == 1

	if !userOK || !passOK {
		render(w, "login", view.LoginFormView{
			Username: username,
			Remember: remember,
			Error:    "Invalid username or password.",
		})

		return
	}

	ttl := middleware.SessionTTL
	if remember {
		ttl = h.rememberTTL
	}

	middleware.SetSession(w, h.secret, ttl, remember)
	http.Redirect(w, r, "/", http.StatusFound)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	middleware.ClearSession(w)
	http.Redirect(w, r, "/login", http.StatusFound)
}
