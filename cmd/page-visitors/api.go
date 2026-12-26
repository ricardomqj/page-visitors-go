package main

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/ricardomqj/page-visitors-go/internal/visitors"
)

type application struct {
	addr  string
	store *visitors.Store
}

// mount registers the API routes and returns the handler that serves them.
func (app *application) mount() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", app.healthHandler)
	mux.HandleFunc("POST /events", app.recordEventHandler)
	mux.HandleFunc("GET /visitors", app.countVisitorsHandler)
	mux.Handle("GET /docs/", http.StripPrefix("/docs/", http.FileServer(http.Dir("docs"))))

	return mux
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
