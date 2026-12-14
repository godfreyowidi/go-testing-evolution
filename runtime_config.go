package shop

import "os"

// Package-level configuration.
var retryLimit = 3

func CurrentRetryLimit() int {
	return retryLimit
}

func PaymentMode() string {
	if os.Getenv("PAYMENT_MODE") == "sandbox" {
		return "sandbox"
	}

	return "production"
}

func NewCheckoutEnabled() bool {
	return os.Getenv("NEW_CHECKOUT") == "true"
}
