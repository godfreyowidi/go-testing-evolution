package shop

import (
	"testing"
	"time"
)

// fixedClock returns a predetermined time.
type fixedClock struct {
	now time.Time
}

func (c fixedClock) Now() time.Time {
	return c.now
}

func TestOrderExpiry(t *testing.T) {
	fixedTime := time.Date(
		2026, time.December, 15,
		10, 0, 0, 0,
		time.UTC,
	)

	tests := []struct {
		name      string
		expiresAt time.Time
		want      bool
	}{
		{
			name:      "not yet expired",
			expiresAt: fixedTime.Add(time.Minute),
			want:      false,
		},
		{
			name:      "already expired",
			expiresAt: fixedTime.Add(-time.Minute),
			want:      true,
		},
		{
			name:      "expires exactly now",
			expiresAt: fixedTime,
			want:      true,
		},
	}

	expiry := NewOrderExpiry(fixedClock{
		now: fixedTime,
	})

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := expiry.IsExpired(tt.expiresAt)

			if got != tt.want {
				t.Fatalf(
					"IsExpired() = %v, want %v",
					got,
					tt.want,
				)
			}
		})
	}
}
