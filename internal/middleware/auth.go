// Package middleware provides HTTP middleware for the MediPlan server.
package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	sessionCookieName = "mediplan_session"
	sessionValue      = "authenticated"
	// SessionTTL bounds a non-persistent session's signed validity. The
	// cookie also lacks MaxAge, so it dies on browser close, whichever
	// comes first.
	SessionTTL = 24 * time.Hour
)

func signValue(secret, value string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(value))

	return base64.URLEncoding.EncodeToString(mac.Sum(nil))
}

// SetSession writes the signed session cookie. ttl bounds how long the
// signed payload itself remains valid, checked server-side by RequireAuth.
// When persistent, MaxAge is also set so the cookie survives a browser
// restart; otherwise it is a browser-session cookie that is additionally
// bounded by ttl.
func SetSession(w http.ResponseWriter, secret string, ttl time.Duration, persistent bool) {
	expiresAt := time.Now().Add(ttl).Unix()
	payload := sessionValue + "|" + strconv.FormatInt(expiresAt, 10)
	sig := signValue(secret, payload)

	cookie := &http.Cookie{
		Name:     sessionCookieName,
		Value:    payload + "." + sig,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	}
	if persistent {
		cookie.MaxAge = int(ttl.Seconds())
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
		SameSite: http.SameSiteStrictMode,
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

			dot := strings.LastIndex(cookie.Value, ".")
			if dot < 0 {
				http.Redirect(w, r, "/login", http.StatusFound)
				return
			}
			payload, sig := cookie.Value[:dot], cookie.Value[dot+1:]

			expected := signValue(secret, payload)
			if !hmac.Equal([]byte(sig), []byte(expected)) {
				http.Redirect(w, r, "/login", http.StatusFound)
				return
			}

			value, expiresStr, found := strings.Cut(payload, "|")
			if !found || value != sessionValue {
				http.Redirect(w, r, "/login", http.StatusFound)
				return
			}

			expiresAt, err := strconv.ParseInt(expiresStr, 10, 64)
			if err != nil || time.Now().Unix() > expiresAt {
				http.Redirect(w, r, "/login", http.StatusFound)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
