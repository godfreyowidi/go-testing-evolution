package shop

import (
	"os"
	"testing"
)

func TestPaymentModeEnvironmentIsRestored(t *testing.T) {
	original, wasSet := os.LookupEnv("PAYMENT_MODE")

	t.Run("sandbox override", func(t *testing.T) {
		t.Setenv("PAYMENT_MODE", "sandbox")

		if got := PaymentMode(); got != "sandbox" {
			t.Fatalf("got %q, want sandbox", got)
		}
	})

	// t.Setenv automatically restores the original value.
	restored, isSet := os.LookupEnv("PAYMENT_MODE")

	if restored != original || isSet != wasSet {
		t.Fatal("PAYMENT_MODE was not restored after the test")
	}
}

func TestPaymentModeDefaultsToProduction(t *testing.T) {
	t.Setenv("PAYMENT_MODE", "")

	if got := PaymentMode(); got != "production" {
		t.Fatalf("got %q, want production", got)
	}
}

func TestRetryLimitConfigurationIsRestored(t *testing.T) {
	original := retryLimit

	t.Run("temporary configuration override", func(t *testing.T) {
		t.Cleanup(func() {
			retryLimit = original
		})

		retryLimit = 5

		if got := CurrentRetryLimit(); got != 5 {
			t.Fatalf("got %d, want 5", got)
		}
	})

	// Verify that the cleanup actually restored the value.
	if got := CurrentRetryLimit(); got != original {
		t.Fatalf("configuration leaked: got %d, want %d",
			got, original)
	}
}

func TestNewCheckoutFeatureFlag(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  bool
	}{
		{"disabled by default", "", false},
		{"explicitly disabled", "false", false},
		{"enabled", "true", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("NEW_CHECKOUT", tt.value)

			got := NewCheckoutEnabled()

			if got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}
