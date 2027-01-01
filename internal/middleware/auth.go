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

// SessionOptions describes a session cookie.
type SessionOptions struct {
	// TTL bounds how long the signed payload itself remains valid, checked
	// server-side by RequireAuth.
	TTL time.Duration
	// Persistent also sets MaxAge, so the cookie survives a browser restart.
	// Otherwise it is a browser-session cookie, additionally bounded by TTL.
	Persistent bool
	// Secure keeps the browser from sending the cookie over plain HTTP.
	Secure bool
}

// SetSession writes the signed session cookie.
//
// SameSite is Lax, not Strict: Firefox for Android has a longstanding bug
// where direct navigation (address bar, bookmark, home-screen icon) is
// treated as a null origin, which Strict cookies are never sent for —
// silently logging the user out on every fresh visit. Lax still withholds
// the cookie from cross-site POSTs, which is all that matters here since
// every state-changing route in this app is a POST.
func SetSession(w http.ResponseWriter, secret string, opts SessionOptions) {
	expiresAt := time.Now().Add(opts.TTL).Unix()
	payload := sessionValue + "|" + strconv.FormatInt(expiresAt, 10)
	sig := signValue(secret, payload)

	cookie := &http.Cookie{
		Name:     sessionCookieName,
		Value:    payload + "." + sig,
		Path:     "/",
		HttpOnly: true,
		Secure:   opts.Secure,
		SameSite: http.SameSiteLaxMode,
	}
	if opts.Persistent {
		cookie.MaxAge = int(opts.TTL.Seconds())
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
		SameSite: http.SameSiteLaxMode,
	})
}

func RequireAuth(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(sessionCookieName)
			if err != nil || !validSession(cookie.Value, secret, time.Now()) {
				http.Redirect(w, r, "/login", http.StatusFound)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// validSession reports whether a session cookie value carries a correct
// signature over an unexpired session payload.
func validSession(cookieValue, secret string, now time.Time) bool {
	payload, sig, found := cutLast(cookieValue, ".")
	if !found {
		return false
	}

	if !hmac.Equal([]byte(sig), []byte(signValue(secret, payload))) {
		return false
	}

	value, expiresStr, found := strings.Cut(payload, "|")
	if !found || value != sessionValue {
		return false
	}

	expiresAt, err := strconv.ParseInt(expiresStr, 10, 64)

	return err == nil && now.Unix() <= expiresAt
}

// cutLast is strings.Cut around the last occurrence of sep.
func cutLast(s, sep string) (before, after string, found bool) {
	i := strings.LastIndex(s, sep)
	if i < 0 {
		return s, "", false
	}

	return s[:i], s[i+len(sep):], true
}
