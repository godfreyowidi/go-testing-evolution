package shop

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthEndpoint(t *testing.T) {
	handler := HealthHandler()

	req := httptest.NewRequest(
		http.MethodGet,
		"/health",
		nil,
	)

	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf(
			"got status %d, want %d",
			rec.Code,
			http.StatusOK,
		)
	}

	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("unexpected content type: %s", got)
	}

	var response struct {
		Status string `json:"status"`
	}

	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatalf("invalid health response: %v", err)
	}

	if response.Status != "ok" {
		t.Fatalf("got status %q, want ok", response.Status)
	}
}

func TestHealthEndpointRejectsPOST(t *testing.T) {
	handler := HealthHandler()

	req := httptest.NewRequest(
		http.MethodPost,
		"/health",
		nil,
	)

	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf(
			"got status %d, want %d",
			rec.Code,
			http.StatusMethodNotAllowed,
		)
	}
}
