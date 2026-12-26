package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// recordEventHandler validates a JSON visit event and records it in the store.
func (app *application) recordEventHandler(w http.ResponseWriter, r *http.Request) {
	var event visitEvent
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	if event.VisitorID == "" || event.URL == "" {
		http.Error(w, "visitor_id and url are required", http.StatusBadRequest)
		return
	}

	app.store.Record(event.URL, event.VisitorID)
	w.WriteHeader(http.StatusNoContent)
}

// countVisitorsHandler responds with the number of distinct visitors to a page.
func (app *application) countVisitorsHandler(w http.ResponseWriter, r *http.Request) {
	url := r.URL.Query().Get("url")
	if url == "" {
		http.Error(w, "url query parameter is required", http.StatusBadRequest)
		return
	}

	resp := visitorsResponse{
		URL:            url,
		UniqueVisitors: app.store.Count(url),
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		slog.Error("failed to write response", "error", err)
	}
}

// healthHandler reports that the server is running.
func (app *application) healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if _, err := w.Write([]byte(`{"status":"ok"}`)); err != nil {
		slog.Error("failed to write response", "error", err)
	}
}
