package main

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/ricardomqj/page-visitors-go/internal/visitors"
)

type application struct {
	addr  string
	store *visitors.Store
}

// mount registers the API routes and returns the handler that serves them.
func (app *application) mount() http.Handler {
	r := chi.NewRouter()

	r.Route("/v1", func(r chi.Router) {
		r.Post("/events", app.recordEventHandler)
		r.Get("/visitors", app.countVisitorsHandler)
	})

	r.Get("/health", app.healthHandler)
	r.Mount("/docs", http.StripPrefix("/docs", http.FileServer(http.Dir("docs"))))

	return r
}

// run starts the HTTP server on the configured address.
func (app *application) run(h http.Handler) error {
	server := &http.Server{
		Addr:         app.addr,
		Handler:      h,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  time.Minute,
	}

	slog.Info("starting server", "addr", app.addr)

	return server.ListenAndServe()
}
