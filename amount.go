package shop

import (
	"fmt"
	"strconv"
)

func ParseAmount(value string) (int, error) {
	if value == "" {
		return 0, fmt.Errorf("invalid amount: %q", value)
	}

	// Accept decimal digits only.
	for _, digit := range value {
		if digit < '0' || digit > '9' {
			return 0, fmt.Errorf("invalid amount: %q", value)
		}
	}

	amount, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid amount: %q: %w", value, err)
	}

	return amount, nil
}
