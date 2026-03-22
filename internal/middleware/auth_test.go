package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

const testSecret = "test-secret"

func TestSetSession_SetsCookie(t *testing.T) {
	w := httptest.NewRecorder()
	SetSession(w, testSecret)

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
	SetSession(w, testSecret)
	r.Header.Set("Cookie", w.Header().Get("Set-Cookie"))

	w2 := httptest.NewRecorder()
	handler.ServeHTTP(w2, r)

	if w2.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", w2.Code, http.StatusOK)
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
	SetSession(w, "different-secret")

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
