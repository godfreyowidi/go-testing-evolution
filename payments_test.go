package shop

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestPaymentClientChargeApproved(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {

			if r.Method != http.MethodPost {
				t.Errorf("expected POST, got %s", r.Method)
			}

			if r.URL.Path != "/payments" {
				t.Errorf("unexpected path: %s", r.URL.Path)
			}

			if r.Header.Get("Content-Type") != "application/json" {
				t.Errorf("unexpected content type")
			}

			var request struct {
				OrderID string `json:"order_id"`
				Amount  int    `json:"amount"`
			}

			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Errorf("invalid request body: %v", err)
			}

			if request.OrderID != "order-17" {
				t.Errorf("unexpected order ID: %s", request.OrderID)
			}

			if request.Amount != 1200 {
				t.Errorf("unexpected amount: %d", request.Amount)
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"status":"approved"}`))
		},
	))

	defer server.Close()

	client := &PaymentClient{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
	}

	got, err := client.Charge(
		context.Background(),
		"order-17",
		1200,
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got != "approved" {
		t.Fatalf("got %q, want approved", got)
	}
}

func TestPaymentClientRejectsUnknownStatus(t *testing.T) {
	// Load the recorded response fixture.
	responseBody, err := os.ReadFile(
		"testdata/payment_processing_response.json",
	)
	if err != nil {
		t.Fatalf("failed to read response fixture: %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set(
				"Content-Type",
				"application/json",
			)

			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(responseBody)
		},
	))

	defer server.Close()

	client := &PaymentClient{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
	}

	_, err = client.Charge(
		context.Background(),
		"order-17",
		1200,
	)

	if err == nil {
		t.Fatal("expected unknown payment status to return an error")
	}

	if !strings.Contains(err.Error(), "unknown payment status") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestPaymentClientHandlesDeclinedPayment(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
	}{
		{"payment required", http.StatusPaymentRequired},
		{"conflict", http.StatusConflict},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(tt.statusCode)
				},
			))

			defer server.Close()

			client := &PaymentClient{
				BaseURL:    server.URL,
				HTTPClient: server.Client(),
			}

			got, err := client.Charge(
				context.Background(),
				"order-17",
				1200,
			)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != "declined" {
				t.Fatalf("got %q, want declined", got)
			}
		})
	}
}

func TestPaymentClientRejectsMalformedJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":`))
		},
	))
	defer server.Close()

	client := &PaymentClient{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
	}

	_, err := client.Charge(
		context.Background(),
		"order-17",
		1200,
	)

	if err == nil {
		t.Fatal("expected malformed JSON to return an error")
	}
}

func TestPaymentClientRejectsServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			http.Error(
				w,
				"payment service unavailable",
				http.StatusInternalServerError,
			)
		},
	))
	defer server.Close()

	client := &PaymentClient{
		BaseURL:    server.URL,
		HTTPClient: server.Client(),
	}

	_, err := client.Charge(
		context.Background(),
		"order-17",
		1200,
	)

	if err == nil {
		t.Fatal("expected HTTP 500 to return an error")
	}

	if !strings.Contains(err.Error(), "HTTP 500") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestPaymentClientUsesDefaultHTTPClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"approved"}`))
		},
	))

	defer server.Close()

	// Deliberately leave HTTPClient nil.
	client := &PaymentClient{
		BaseURL: server.URL,
	}

	got, err := client.Charge(
		context.Background(),
		"order-17",
		1200,
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got != "approved" {
		t.Fatalf("got %q, want approved", got)
	}
}
