package handlers

import (
	"net/http"

	"github.com/draptik/mediplan/internal/middleware"
)

type AuthHandler struct {
	adminUser string
	adminPass string
	secret    string
}

func NewAuthHandler(adminUser, adminPass, secret string) *AuthHandler {
	return &AuthHandler{
		adminUser: adminUser,
		adminPass: adminPass,
		secret:    secret,
	}
}

func (h *AuthHandler) LoginPage(w http.ResponseWriter, r *http.Request) {
	render(w, "login", nil)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	username := r.FormValue("username")
	password := r.FormValue("password")

	if username != h.adminUser || password != h.adminPass {
		render(w, "login", map[string]string{
			"Error": "Invalid username or password.",
		})

		return
	}

	middleware.SetSession(w, h.secret)
	http.Redirect(w, r, "/", http.StatusFound)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	middleware.ClearSession(w)
	http.Redirect(w, r, "/login", http.StatusFound)
}
