package view

// LoginFormView is the data for the login template. Username and Remember are
// echoed back so a failed attempt does not clear the user's input.
type LoginFormView struct {
	Username string
	Remember bool
	Error    string
	OIDC     *OIDCLogin // nil when the OIDC login is off
}

// OIDCLogin is the link to the login through an OIDC provider.
type OIDCLogin struct {
	ProviderName string
	// URL is absolute: the login has to start on the host the provider sends
	// the browser back to, or the cookie set at the start is missing there.
	URL string
}
