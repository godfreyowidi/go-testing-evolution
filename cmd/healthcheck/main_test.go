package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestServerPort(t *testing.T) {
	tests := []struct {
		name string
		port string
		want string
	}{
		{
			name: "default port",
			port: "",
			want: "8080",
		},
		{
			name: "custom port",
			port: "9090",
			want: "9090",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("PORT", tt.port)

			got := serverPort()

			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestServerAddress(t *testing.T) {
	got := serverAddress("8080")

	if got != ":8080" {
		t.Fatalf("got %q, want %q", got, ":8080")
	}
}

func TestConfiguredHealthHandler(t *testing.T) {
	tests := []struct {
		name       string
		healthFail string
		wantStatus int
	}{
		{
			name:       "healthy deployment",
			healthFail: "false",
			wantStatus: http.StatusOK,
		},
		{
			name:       "unhealthy deployment",
			healthFail: "true",
			wantStatus: http.StatusServiceUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("HEALTH_FAIL", tt.healthFail)

			req := httptest.NewRequest(
				http.MethodGet,
				"/health",
				nil,
			)

			rec := httptest.NewRecorder()

			configuredHealthHandler().ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf(
					"got HTTP %d, want HTTP %d",
					rec.Code,
					tt.wantStatus,
				)
			}
		})
	}
}
