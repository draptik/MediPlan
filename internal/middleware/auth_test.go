package middleware

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

const testSecret = "test-secret"

func TestSetSession_SetsCookie(t *testing.T) {
	w := httptest.NewRecorder()
	SetSession(w, testSecret, SessionOptions{TTL: SessionTTL})

	cookies := w.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("expected session cookie to be set")
	}

	cookie := cookies[0]
	if cookie.Name != sessionCookieName {
		t.Errorf("cookie name = %q, want %q", cookie.Name, sessionCookieName)
	}

	if cookie.Value == "" {
		t.Error("cookie value is empty")
	}

	if !cookie.HttpOnly {
		t.Error("cookie should be HttpOnly")
	}
}

// SameSite must be Lax, not Strict: Firefox for Android sends a null origin
// on direct navigation (address bar, bookmark, home-screen icon), which
// Strict cookies are never sent for, silently logging the user out.
func TestSetSession_SameSiteIsLax(t *testing.T) {
	w := httptest.NewRecorder()
	SetSession(w, testSecret, SessionOptions{TTL: SessionTTL})

	cookie := w.Result().Cookies()[0]
	if cookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("SameSite = %v, want Lax", cookie.SameSite)
	}
}

func TestSetSession_NonPersistentHasNoMaxAge(t *testing.T) {
	w := httptest.NewRecorder()
	SetSession(w, testSecret, SessionOptions{TTL: SessionTTL})

	cookie := w.Result().Cookies()[0]
	if cookie.MaxAge != 0 {
		t.Errorf("MaxAge = %d, want 0 for a non-persistent session", cookie.MaxAge)
	}
}

func TestSetSession_PersistentSetsMaxAge(t *testing.T) {
	w := httptest.NewRecorder()
	SetSession(w, testSecret, SessionOptions{TTL: 30 * 24 * time.Hour, Persistent: true})

	cookie := w.Result().Cookies()[0]
	if cookie.MaxAge <= 0 {
		t.Errorf("MaxAge = %d, want > 0 for a persistent session", cookie.MaxAge)
	}
}

func TestSetSession_SecureFollowsOption(t *testing.T) {
	for _, secure := range []bool{true, false} {
		w := httptest.NewRecorder()
		SetSession(w, testSecret, SessionOptions{TTL: SessionTTL, Secure: secure})

		if got := w.Result().Cookies()[0].Secure; got != secure {
			t.Errorf("Secure = %v, want %v", got, secure)
		}
	}
}

func TestClearSession_ExpiresCookie(t *testing.T) {
	w := httptest.NewRecorder()
	ClearSession(w)

	cookies := w.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("expected cookie to be set for clearing")
	}

	cookie := cookies[0]
	if cookie.MaxAge != -1 {
		t.Errorf("MaxAge = %d, want -1 to expire cookie", cookie.MaxAge)
	}
}

func TestRequireAuth_RedirectsWhenNoCookie(t *testing.T) {
	handler := RequireAuth(testSecret)(okHandler())

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)

	if w.Code != http.StatusFound {
		t.Errorf("status = %d, want %d", w.Code, http.StatusFound)
	}

	if loc := w.Header().Get("Location"); loc != "/login" {
		t.Errorf("redirect location = %q, want /login", loc)
	}
}

func TestRequireAuth_PassesWithValidCookie(t *testing.T) {
	handler := RequireAuth(testSecret)(okHandler())

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	SetSession(w, testSecret, SessionOptions{TTL: SessionTTL})
	r.Header.Set("Cookie", w.Header().Get("Set-Cookie"))

	w2 := httptest.NewRecorder()
	handler.ServeHTTP(w2, r)

	if w2.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", w2.Code, http.StatusOK)
	}
}

func TestRequireAuth_RedirectsWithExpiredCookie(t *testing.T) {
	handler := RequireAuth(testSecret)(okHandler())

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	SetSession(w, testSecret, SessionOptions{TTL: -time.Hour, Persistent: true})
	r.Header.Set("Cookie", w.Header().Get("Set-Cookie"))

	w2 := httptest.NewRecorder()
	handler.ServeHTTP(w2, r)

	if w2.Code != http.StatusFound {
		t.Errorf("status = %d, want %d (expired cookie should redirect)", w2.Code, http.StatusFound)
	}
}

func TestRequireAuth_PassesWithValidPersistentCookie(t *testing.T) {
	handler := RequireAuth(testSecret)(okHandler())

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	SetSession(w, testSecret, SessionOptions{TTL: 30 * 24 * time.Hour, Persistent: true})
	r.Header.Set("Cookie", w.Header().Get("Set-Cookie"))

	w2 := httptest.NewRecorder()
	handler.ServeHTTP(w2, r)

	if w2.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", w2.Code, http.StatusOK)
	}
}

func TestRequireAuth_RedirectsWithNonNumericExpiry(t *testing.T) {
	handler := RequireAuth(testSecret)(okHandler())

	payload := sessionValue + "|not-a-number"
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(&http.Cookie{
		Name:  sessionCookieName,
		Value: payload + "." + signValue(testSecret, payload),
	})

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)

	if w.Code != http.StatusFound {
		t.Errorf("status = %d, want %d (non-numeric expiry should redirect)", w.Code, http.StatusFound)
	}
}

func TestRequireAuth_RedirectsWithMissingExpiry(t *testing.T) {
	handler := RequireAuth(testSecret)(okHandler())

	payload := sessionValue // no "|<ts>" suffix at all
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(&http.Cookie{
		Name:  sessionCookieName,
		Value: payload + "." + signValue(testSecret, payload),
	})

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)

	if w.Code != http.StatusFound {
		t.Errorf("status = %d, want %d (missing expiry should redirect)", w.Code, http.StatusFound)
	}
}

func TestRequireAuth_RedirectsWithTamperedCookie(t *testing.T) {
	handler := RequireAuth(testSecret)(okHandler())

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(&http.Cookie{
		Name:  sessionCookieName,
		Value: sessionValue + ".invalidsignature",
	})

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)

	if w.Code != http.StatusFound {
		t.Errorf("status = %d, want %d (tampered cookie should redirect)", w.Code, http.StatusFound)
	}
}

func TestRequireAuth_RedirectsWithWrongSecret(t *testing.T) {
	handler := RequireAuth(testSecret)(okHandler())

	// Cookie signed with a different secret
	w := httptest.NewRecorder()
	SetSession(w, "different-secret", SessionOptions{TTL: SessionTTL})

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Cookie", w.Header().Get("Set-Cookie"))

	w2 := httptest.NewRecorder()
	handler.ServeHTTP(w2, r)

	if w2.Code != http.StatusFound {
		t.Errorf("status = %d, want %d (wrong secret should redirect)", w2.Code, http.StatusFound)
	}
}

func TestRequireAuth_RedirectsWithMalformedCookie(t *testing.T) {
	handler := RequireAuth(testSecret)(okHandler())

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(&http.Cookie{
		Name:  sessionCookieName,
		Value: "no-dot-separator",
	})

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)

	if w.Code != http.StatusFound {
		t.Errorf("status = %d, want %d", w.Code, http.StatusFound)
	}
}

func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
}

func signedSession(secret string, expiresAt int64) string {
	payload := sessionValue + "|" + strconv.FormatInt(expiresAt, 10)

	return payload + "." + signValue(secret, payload)
}

// A session is still valid during its expiry second and invalid right after.
func TestValidSession_ExpiryBoundary(t *testing.T) {
	expiresAt := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	cookie := signedSession(testSecret, expiresAt.Unix())

	if !validSession(cookie, testSecret, expiresAt) {
		t.Error("session should be valid at exactly its expiry time")
	}

	if validSession(cookie, testSecret, expiresAt.Add(time.Second)) {
		t.Error("session should be invalid one second after its expiry time")
	}
}

func TestCutLast(t *testing.T) {
	tests := []struct {
		name       string
		in         string
		wantBefore string
		wantAfter  string
		wantFound  bool
	}{
		{"cuts at last separator", "a.b.c", "a.b", "c", true},
		{"no separator", "abc", "abc", "", false},
		{"separator at start", ".abc", "", "abc", true},
		{"separator at end", "abc.", "abc", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before, after, found := cutLast(tt.in, ".")
			if before != tt.wantBefore || after != tt.wantAfter || found != tt.wantFound {
				t.Errorf("cutLast(%q) = (%q, %q, %v), want (%q, %q, %v)",
					tt.in, before, after, found, tt.wantBefore, tt.wantAfter, tt.wantFound)
			}
		})
	}
}
