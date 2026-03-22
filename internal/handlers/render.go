package handlers

import (
	"fmt"
	"html/template"
	"net/http"
)

func render(w http.ResponseWriter, page string, data any) {
	tmpl, err := template.ParseFiles("templates/base.html", "templates/"+page+".html")
	if err != nil {
		http.Error(w, fmt.Sprintf("template error: %v", err), http.StatusInternalServerError)
		return
	}

	if err := tmpl.ExecuteTemplate(w, "base.html", data); err != nil {
		http.Error(w, fmt.Sprintf("render error: %v", err), http.StatusInternalServerError)
	}
}
