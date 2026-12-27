package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ricardomqj/page-visitors-go/internal/visitors"
)

func newTestHandler() http.Handler {
	app := application{store: visitors.NewStore()}
	return app.mount()
}

func send(h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestRecordAndCountVisitors(t *testing.T) {
	h := newTestHandler()

	events := []string{
		`{"visitor_id":"ana","url":"https://example.com/home"}`,
		`{"visitor_id":"ana","url":"https://example.com/home"}`,
		`{"visitor_id":"rui","url":"https://example.com/home"}`,
	}
	for _, event := range events {
		if rec := send(h, "POST", "/v1/events", event); rec.Code != http.StatusNoContent {
			t.Fatalf("POST /v1/events status = %d, want %d", rec.Code, http.StatusNoContent)
		}
	}

	rec := send(h, "GET", "/v1/visitors?url=https://example.com/home", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/visitors status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got visitorsResponse
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("invalid JSON response: %v", err)
	}

	want := visitorsResponse{URL: "https://example.com/home", UniqueVisitors: 2}
	if got != want {
		t.Errorf("response = %+v, want %+v", got, want)
	}
}

func TestBadRequests(t *testing.T) {
	tests := []struct {
		name   string
		method string
		target string
		body   string
	}{
		{"invalid JSON", "POST", "/v1/events", `{invalid`},
		{"missing visitor_id", "POST", "/v1/events", `{"url":"/home"}`},
		{"missing url", "POST", "/v1/events", `{"visitor_id":"ana"}`},
		{"missing url parameter", "GET", "/v1/visitors", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := send(newTestHandler(), tt.method, tt.target, tt.body)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
			}
		})
	}
}
