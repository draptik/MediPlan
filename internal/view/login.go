package view

// LoginFormView is the data for the login template. Username and Remember are
// echoed back so a failed attempt does not clear the user's input.
type LoginFormView struct {
	Username string
	Remember bool
	Error    string
}
