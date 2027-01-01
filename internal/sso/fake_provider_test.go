package sso_test

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/coreos/go-oidc/v3/oidc/oidctest"
	"golang.org/x/oauth2"
)

const (
	clientID     = "mediplan"
	clientSecret = "client-secret"
	keyID        = "test-key"
	subject      = "opaque-subject"
	accessToken  = "access-token"
)

// fakeProvider behaves like Authelia: it insists on client_secret_basic and
// PKCE, and returns the username only from the userinfo endpoint. Everyone is
// signed in as username without a prompt.
type fakeProvider struct {
	*httptest.Server

	key  *rsa.PrivateKey
	keys *oidctest.Server

	username        string
	userinfoSubject string
	nonceOverride   string // replaces the requested nonce in the ID token
	audience        string
	denied          bool // the user cancels
	down            bool
	omitIDToken     bool

	granted map[string]url.Values // authorization requests by code
}

func newFakeProvider(t *testing.T) *fakeProvider {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}

	p := &fakeProvider{
		key: key,
		keys: &oidctest.Server{PublicKeys: []oidctest.PublicKey{
			{PublicKey: key.Public(), KeyID: keyID, Algorithm: oidc.RS256},
		}},
		username:        "alice",
		userinfoSubject: subject,
		audience:        clientID,
		granted:         map[string]url.Values{},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", p.discovery)
	mux.Handle("GET /keys", p.keys)
	mux.HandleFunc("GET /auth", p.authorize)
	mux.HandleFunc("POST /token", p.token)
	mux.HandleFunc("GET /userinfo", p.userinfo)

	p.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if p.down {
			http.Error(w, "down", http.StatusBadGateway)
			return
		}
		mux.ServeHTTP(w, r)
	}))
	p.keys.SetIssuer(p.URL)
	t.Cleanup(p.Close)

	return p
}

func (p *fakeProvider) discovery(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string]any{
		"issuer":                                p.URL,
		"authorization_endpoint":                p.URL + "/auth",
		"token_endpoint":                        p.URL + "/token",
		"userinfo_endpoint":                     p.URL + "/userinfo",
		"jwks_uri":                              p.URL + "/keys",
		"id_token_signing_alg_values_supported": []string{"RS256"},
	})
}

func (p *fakeProvider) authorize(w http.ResponseWriter, r *http.Request) {
	request := r.URL.Query()
	if request.Get("code_challenge_method") != "S256" || request.Get("client_id") != clientID {
		http.Error(w, "PKCE and a known client expected", http.StatusBadRequest)
		return
	}

	answer := url.Values{"state": {request.Get("state")}}
	if p.denied {
		answer.Set("error", "access_denied")
	} else {
		code := rand.Text()
		p.granted[code] = request
		answer.Set("code", code)
	}

	http.Redirect(w, r, request.Get("redirect_uri")+"?"+answer.Encode(), http.StatusFound)
}

func (p *fakeProvider) token(w http.ResponseWriter, r *http.Request) {
	id, secret, _ := r.BasicAuth()
	if id != clientID || secret != clientSecret {
		http.Error(w, `{"error":"invalid_client"}`, http.StatusUnauthorized)
		return
	}

	request, ok := p.granted[r.FormValue("code")]
	delete(p.granted, r.FormValue("code"))
	if !ok || r.FormValue("redirect_uri") != request.Get("redirect_uri") ||
		oauth2.S256ChallengeFromVerifier(r.FormValue("code_verifier")) != request.Get("code_challenge") {
		http.Error(w, `{"error":"invalid_grant"}`, http.StatusBadRequest)
		return
	}

	answer := map[string]any{"access_token": accessToken, "token_type": "Bearer", "expires_in": 300}
	if !p.omitIDToken {
		answer["id_token"] = p.idToken(request.Get("nonce"))
	}
	writeJSON(w, answer)
}

func (p *fakeProvider) idToken(nonce string) string {
	if p.nonceOverride != "" {
		nonce = p.nonceOverride
	}
	now := time.Now().Unix()

	return oidctest.SignIDToken(p.key, keyID, oidc.RS256, fmt.Sprintf(
		`{"iss":%q,"aud":%q,"sub":%q,"nonce":%q,"iat":%d,"exp":%d}`,
		p.URL, p.audience, subject, nonce, now, now+300))
}

func (p *fakeProvider) userinfo(w http.ResponseWriter, r *http.Request) {
	if strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ") != accessToken {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	writeJSON(w, map[string]any{"sub": p.userinfoSubject, "preferred_username": p.username})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
