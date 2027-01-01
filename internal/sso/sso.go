// Package sso signs users in through an OpenID Connect provider such as Authelia.
package sso

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// requestTimeout bounds every single request to the provider.
const requestTimeout = 10 * time.Second

// Settings identifies MediPlan at the provider.
type Settings struct {
	IssuerURL    string
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

// Client talks to the provider. It only contacts it when someone logs in, so
// the provider may be down when MediPlan starts.
type Client struct {
	settings   Settings
	httpClient *http.Client

	mu       sync.Mutex
	provider *oidc.Provider
}

func NewClient(settings Settings) *Client {
	return &Client{
		settings:   settings,
		httpClient: &http.Client{Timeout: requestTimeout},
	}
}

// Flow holds the one-time secrets of a single login. The browser keeps them
// while the user is at the provider.
type Flow struct {
	State    string // ties the callback to the browser that started the login
	Nonce    string // ties the ID token to this login
	Verifier string // PKCE: proves that the code is redeemed by whoever asked for it
}

func NewFlow() Flow {
	return Flow{
		State:    rand.Text(),
		Nonce:    rand.Text(),
		Verifier: oauth2.GenerateVerifier(),
	}
}

// flowSeparator occurs in none of the values, which are base32 or base64url.
const flowSeparator = "."

// Encode returns the flow as a cookie-safe string for ParseFlow.
func (f Flow) Encode() string {
	return strings.Join([]string{f.State, f.Nonce, f.Verifier}, flowSeparator)
}

// ParseFlow reads a flow written by Encode. It rejects empty parts, so an
// empty state can never match a callback without one.
func ParseFlow(s string) (Flow, error) {
	parts := strings.Split(s, flowSeparator)
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return Flow{}, errors.New("malformed login flow")
	}

	return Flow{State: parts[0], Nonce: parts[1], Verifier: parts[2]}, nil
}

// MatchesState reports whether a callback's state belongs to this flow.
func (f Flow) MatchesState(state string) bool {
	return subtle.ConstantTimeCompare([]byte(f.State), []byte(state)) == 1
}

// AuthCodeURL returns the provider's login page for the given flow.
func (c *Client) AuthCodeURL(ctx context.Context, flow Flow) (string, error) {
	provider, err := c.discover(ctx)
	if err != nil {
		return "", err
	}

	return c.oauthConfig(provider).AuthCodeURL(flow.State,
		oidc.Nonce(flow.Nonce),
		oauth2.S256ChallengeOption(flow.Verifier),
	), nil
}

// Username redeems the code from the callback and returns the name of the
// account that signed in at the provider.
func (c *Client) Username(ctx context.Context, code string, flow Flow) (string, error) {
	provider, err := c.discover(ctx)
	if err != nil {
		return "", err
	}

	ctx = oidc.ClientContext(ctx, c.httpClient)

	token, err := c.oauthConfig(provider).Exchange(ctx, code, oauth2.VerifierOption(flow.Verifier))
	if err != nil {
		return "", fmt.Errorf("redeem code: %w", err)
	}

	idToken, err := c.verifyIDToken(ctx, provider, token, flow.Nonce)
	if err != nil {
		return "", err
	}

	return fetchUsername(ctx, provider, token, idToken.Subject)
}

// discover loads the provider's metadata once. A failure isn't cached, so the
// login works again as soon as the provider is back.
func (c *Client) discover(ctx context.Context) (*oidc.Provider, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.provider != nil {
		return c.provider, nil
	}

	provider, err := oidc.NewProvider(oidc.ClientContext(ctx, c.httpClient), c.settings.IssuerURL)
	if err != nil {
		return nil, fmt.Errorf("discover provider: %w", err)
	}

	c.provider = provider

	return provider, nil
}

func (c *Client) oauthConfig(provider *oidc.Provider) *oauth2.Config {
	endpoint := provider.Endpoint()
	// client_secret_basic, the OIDC default. Without a fixed style, the library
	// retries a failed request with the other one and hides the original error.
	endpoint.AuthStyle = oauth2.AuthStyleInHeader

	return &oauth2.Config{
		ClientID:     c.settings.ClientID,
		ClientSecret: c.settings.ClientSecret,
		Endpoint:     endpoint,
		RedirectURL:  c.settings.RedirectURL,
		Scopes:       []string{oidc.ScopeOpenID, "profile"},
	}
}

func (c *Client) verifyIDToken(
	ctx context.Context, provider *oidc.Provider, token *oauth2.Token, nonce string,
) (*oidc.IDToken, error) {
	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok {
		return nil, errors.New("token response has no ID token")
	}

	idToken, err := provider.Verifier(&oidc.Config{ClientID: c.settings.ClientID}).Verify(ctx, rawIDToken)
	if err != nil {
		return nil, fmt.Errorf("verify ID token: %w", err)
	}

	// Verify leaves the nonce to the caller.
	if subtle.ConstantTimeCompare([]byte(idToken.Nonce), []byte(nonce)) != 1 {
		return nil, errors.New("ID token has the wrong nonce")
	}

	return idToken, nil
}

// fetchUsername asks the userinfo endpoint, because Authelia keeps
// preferred_username out of the ID token by default.
func fetchUsername(
	ctx context.Context, provider *oidc.Provider, token *oauth2.Token, subject string,
) (string, error) {
	userInfo, err := provider.UserInfo(ctx, oauth2.StaticTokenSource(token))
	if err != nil {
		return "", fmt.Errorf("fetch userinfo: %w", err)
	}

	// Required by the OIDC specification (Core, 5.3.2).
	if userInfo.Subject != subject {
		return "", errors.New("userinfo belongs to a different account than the ID token")
	}

	var claims struct {
		PreferredUsername string `json:"preferred_username"`
	}
	if err := userInfo.Claims(&claims); err != nil {
		return "", fmt.Errorf("read userinfo: %w", err)
	}

	if claims.PreferredUsername == "" {
		return "", errors.New("userinfo has no preferred_username")
	}

	return claims.PreferredUsername, nil
}
