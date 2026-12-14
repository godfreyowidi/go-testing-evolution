package shop

import "time"

// Clock allows the application to obtain the current time.
type Clock interface {
	Now() time.Time
}

// systemClock uses the actual system time.
type systemClock struct{}

func (systemClock) Now() time.Time {
	return time.Now()
}

type OrderExpiry struct {
	clock Clock
}

func NewOrderExpiry(clock Clock) *OrderExpiry {
	if clock == nil {
		clock = systemClock{}
	}

	return &OrderExpiry{clock: clock}
}

func (e *OrderExpiry) IsExpired(expiresAt time.Time) bool {
	return !e.clock.Now().Before(expiresAt)
}
