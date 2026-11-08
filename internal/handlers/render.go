package handlers

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"sync"

	"github.com/draptik/mediplan/internal/version"
)

var funcMap = template.FuncMap{
	"version": func() string { return version.Version },
}

// pageCache holds parsed page templates keyed by page name. Templates are read
// from disk once per process, so template edits need a server restart.
var pageCache sync.Map

// parsePage parses the base layout together with the named page template.
func parsePage(page string) (*template.Template, error) {
	return template.New("base.html").Funcs(funcMap).
		ParseFiles("templates/base.html", "templates/"+page+".html")
}

func cachedPage(page string) (*template.Template, error) {
	if tmpl, ok := pageCache.Load(page); ok {
		return tmpl.(*template.Template), nil
	}

	tmpl, err := parsePage(page)
	if err != nil {
		return nil, err
	}

	pageCache.Store(page, tmpl)

	return tmpl, nil
}

// render executes the page into a buffer first, so a template error yields a
// clean 500 instead of a half-written page. Error details go to the log, not
// to the client.
func render(w http.ResponseWriter, page string, data any) {
	tmpl, err := cachedPage(page)
	if err != nil {
		log.Printf("render %s: parse templates: %v", page, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "base.html", data); err != nil {
		log.Printf("render %s: execute template: %v", page, err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if _, err := buf.WriteTo(w); err != nil {
		log.Printf("render %s: write response: %v", page, err)
	}
}
