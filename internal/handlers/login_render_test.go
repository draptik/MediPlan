package handlers

import (
	"bytes"
	"html/template"
	"strings"
	"testing"

	"github.com/draptik/mediplan/internal/view"
)

// renderLogin renders the login template with the given view, catching
// template/field mismatches (the field logic itself is tested elsewhere).
func renderLogin(t *testing.T, data view.LoginFormView) string {
	t.Helper()
	t.Chdir("../..")
	tmpl, err := template.New("base.html").Funcs(funcMap).
		ParseFiles("templates/base.html", "templates/login.html")
	if err != nil {
		t.Fatalf("parse templates: %v", err)
	}
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "base.html", data); err != nil {
		t.Fatalf("execute template: %v", err)
	}
	return buf.String()
}

func TestLoginForm_RendersUncheckedByDefault(t *testing.T) {
	html := renderLogin(t, view.LoginFormView{})

	if !strings.Contains(html, `name="remember"`) {
		t.Error("expected a remember-me checkbox to be present")
	}
	if strings.Contains(html, `name="remember" value="1" checked`) {
		t.Error("remember-me checkbox should not be checked by default")
	}
}

func TestLoginForm_PreservesCheckedStateAndUsername(t *testing.T) {
	html := renderLogin(t, view.LoginFormView{
		Username: "admin",
		Remember: true,
		Error:    "Invalid username or password.",
	})

	if !strings.Contains(html, `value="admin"`) {
		t.Error("expected the submitted username to be preserved")
	}
	if !strings.Contains(html, `name="remember" value="1" checked`) {
		t.Error("expected the remember-me checkbox to stay checked")
	}
	if !strings.Contains(html, "Invalid username or password.") {
		t.Error("expected the error message to render")
	}
}
