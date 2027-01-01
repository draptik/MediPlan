// Package main is the entry point for the MediPlan server.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"

	"github.com/draptik/mediplan/internal/config"
	medicron "github.com/draptik/mediplan/internal/cron"
	"github.com/draptik/mediplan/internal/db"
	"github.com/draptik/mediplan/internal/handlers"
	"github.com/draptik/mediplan/internal/middleware"
	"github.com/draptik/mediplan/internal/sso"
	"github.com/draptik/mediplan/internal/view"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using environment variables")
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}

	if err := db.RunMigrations(cfg.DatabaseURL); err != nil {
		return fmt.Errorf("migrations failed: %w", err)
	}

	pool, err := db.Connect(context.Background(), cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("database connection failed: %w", err)
	}
	defer pool.Close()

	queries := db.New(pool)

	scheduler, err := medicron.Start(cfg, queries)
	if err != nil {
		return fmt.Errorf("scheduler: %w", err)
	}
	defer scheduler.Stop()

	rememberTTL := time.Duration(cfg.RememberMeDays) * 24 * time.Hour
	authHandler := handlers.NewAuthHandler(cfg.AdminUser, cfg.AdminPass, cfg.SessionSecret,
		rememberTTL, oidcLoginLink(cfg))
	medHandler := handlers.NewMedicationHandler(queries, cfg.DebugMode)
	debugHandler := handlers.NewDebugHandler(cfg, queries)
	healthHandler := handlers.NewHealthHandler(pool)

	r := chi.NewRouter()
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)

	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	r.Get("/healthz", healthHandler.Live)
	r.Get("/readyz", healthHandler.Ready)

	r.Get("/login", authHandler.LoginPage)
	r.Post("/login", authHandler.Login)

	if cfg.OIDC != nil {
		oidcHandler := handlers.NewOIDCHandler(newSSOClient(cfg), cfg.OIDC.Username,
			cfg.SessionSecret, rememberTTL, cfg.AppURL)
		r.Get(handlers.OIDCLoginPath, oidcHandler.Start)
		r.Get(handlers.OIDCCallbackPath, oidcHandler.Callback)
		log.Printf("OIDC login is on (%s)", cfg.OIDC.IssuerURL)
	}

	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireAuth(cfg.SessionSecret))

		r.Post("/logout", authHandler.Logout)
		r.Get("/", medHandler.Dashboard)

		r.Get("/medications/add", medHandler.AddPage)
		r.Post("/medications/add", medHandler.Add)
		r.Get("/medications/{id}/edit", medHandler.EditPage)
		r.Post("/medications/{id}/edit", medHandler.Edit)
		r.Post("/medications/{id}/supply", medHandler.Refill)
		r.Post("/medications/{id}/ordered", medHandler.MarkOrdered)
		r.Post("/medications/{id}/delete", medHandler.Delete)
		r.Get("/medications/{id}/ical", medHandler.DownloadICAL)

		if cfg.DebugMode {
			r.Post("/debug/send-reminder", debugHandler.SendReminder)
		}
	})

	log.Println("starting server on :8080")

	if err := http.ListenAndServe(":8080", r); err != nil {
		return fmt.Errorf("server error: %w", err)
	}

	return nil
}

// oidcLoginLink is the link for the login page, nil when the OIDC login is off.
func oidcLoginLink(cfg *config.Config) *view.OIDCLogin {
	if cfg.OIDC == nil {
		return nil
	}

	return &view.OIDCLogin{
		ProviderName: cfg.OIDC.ProviderName,
		URL:          cfg.AppURL + handlers.OIDCLoginPath,
	}
}

func newSSOClient(cfg *config.Config) *sso.Client {
	return sso.NewClient(sso.Settings{
		IssuerURL:    cfg.OIDC.IssuerURL,
		ClientID:     cfg.OIDC.ClientID,
		ClientSecret: cfg.OIDC.ClientSecret,
		RedirectURL:  cfg.AppURL + handlers.OIDCCallbackPath,
	})
}
