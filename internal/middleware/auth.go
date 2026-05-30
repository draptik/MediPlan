// Package middleware provides HTTP middleware for the MediPlan server.
package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"strings"
)

const (
	sessionCookieName = "mediplan_session"
	sessionValue      = "authenticated"
)

func signValue(secret, value string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(value))

	return base64.URLEncoding.EncodeToString(mac.Sum(nil))
}

func SetSession(w http.ResponseWriter, secret string) {
	sig := signValue(secret, sessionValue)
	cookie := &http.Cookie{
		Name:     sessionCookieName,
		Value:    sessionValue + "." + sig,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	}
	http.SetCookie(w, cookie)
}

func ClearSession(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})
}

func RequireAuth(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(sessionCookieName)
			if err != nil {
				http.Redirect(w, r, "/login", http.StatusFound)
				return
			}

			parts := strings.SplitN(cookie.Value, ".", 2)
			if len(parts) != 2 || parts[0] != sessionValue {
				http.Redirect(w, r, "/login", http.StatusFound)
				return
			}

			expected := signValue(secret, sessionValue)
			if !hmac.Equal([]byte(parts[1]), []byte(expected)) {
				http.Redirect(w, r, "/login", http.StatusFound)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
