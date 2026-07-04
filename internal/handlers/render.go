package handlers

import (
	"fmt"
	"html/template"
	"net/http"

	"github.com/draptik/mediplan/internal/version"
)

var funcMap = template.FuncMap{
	"version": func() string { return version.Version },
}

func render(w http.ResponseWriter, page string, data any) {
	tmpl, err := template.New("base.html").Funcs(funcMap).
		ParseFiles("templates/base.html", "templates/"+page+".html")
	if err != nil {
		http.Error(w, fmt.Sprintf("template error: %v", err), http.StatusInternalServerError)
		return
	}

	if err := tmpl.ExecuteTemplate(w, "base.html", data); err != nil {
		http.Error(w, fmt.Sprintf("render error: %v", err), http.StatusInternalServerError)
	}
}
