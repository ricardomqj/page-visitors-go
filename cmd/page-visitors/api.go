package main

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/ricardomqj/page-visitors-go/internal/visitors"
)

type application struct {
	config config
	store  *visitors.Store
}

// mount registers the API routes and returns the handler that serves them.
func (app *application) mount() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", app.healthHandler)
	mux.HandleFunc("POST /events", app.recordEventHandler)
	mux.HandleFunc("GET /visitors", app.countVisitorsHandler)

	return mux
}

// run starts the HTTP server on the configured address.
func (app *application) run(h http.Handler) error {
	server := &http.Server{
		Addr:         app.config.addr,
		Handler:      h,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  time.Minute,
	}

	slog.Info("starting server", "addr", app.config.addr)

	return server.ListenAndServe()
}

type config struct {
	addr string
}
