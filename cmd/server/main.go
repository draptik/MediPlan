package main

import (
	"context"
	"html/template"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"

	"github.com/draptik/mediplan/internal/config"
	"github.com/draptik/mediplan/internal/db"
	"github.com/draptik/mediplan/internal/handlers"
	"github.com/draptik/mediplan/internal/middleware"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using environment variables")
	}

	cfg := config.Load()

	if err := db.RunMigrations(cfg.DatabaseURL); err != nil {
		log.Fatalf("migrations failed: %v", err)
	}

	pool, err := db.Connect(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer pool.Close()

	_ = db.New(pool)

	tmpl := template.Must(template.ParseGlob("templates/*.html"))

	authHandler := handlers.NewAuthHandler(cfg.AdminUser, cfg.AdminPass, cfg.SessionSecret, tmpl)

	r := chi.NewRouter()
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)

	r.Get("/login", authHandler.LoginPage)
	r.Post("/login", authHandler.Login)

	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireAuth(cfg.SessionSecret))
		r.Post("/logout", authHandler.Logout)
		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("MediPlan — dashboard coming soon"))
		})
	})

	log.Println("starting server on :8080")

	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
