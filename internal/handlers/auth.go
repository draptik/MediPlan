package handlers

import (
	"html/template"
	"net/http"

	"github.com/draptik/mediplan/internal/middleware"
)

type AuthHandler struct {
	adminUser string
	adminPass string
	secret    string
	tmpl      *template.Template
}

func NewAuthHandler(adminUser, adminPass, secret string, tmpl *template.Template) *AuthHandler {
	return &AuthHandler{
		adminUser: adminUser,
		adminPass: adminPass,
		secret:    secret,
		tmpl:      tmpl,
	}
}

func (h *AuthHandler) LoginPage(w http.ResponseWriter, r *http.Request) {
	h.tmpl.ExecuteTemplate(w, "login.html", nil) //nolint:errcheck
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	username := r.FormValue("username")
	password := r.FormValue("password")

	if username != h.adminUser || password != h.adminPass {
		h.tmpl.ExecuteTemplate(w, "login.html", map[string]string{ //nolint:errcheck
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
