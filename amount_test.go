package shop

import (
	"strconv"
	"testing"
)

func TestParseAmount(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int
		wantErr bool
	}{
		{
			name:  "valid amount",
			input: "1200",
			want:  1200,
		},
		{
			name:  "another valid amount",
			input: "500",
			want:  500,
		},
		{
			name:  "zero amount",
			input: "0",
			want:  0,
		},
		{
			name:    "invalid characters",
			input:   "12abc",
			wantErr: true,
		},
		{
			name:    "negative amount",
			input:   "-10",
			wantErr: true,
		},
		{
			name:    "empty input",
			input:   "",
			wantErr: true,
		},
		{
			name:  "upper digit boundary",
			input: "9",
			want:  9,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseAmount(tt.input)

			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseAmount(%q) error = %v, wantErr %v",
					tt.input, err, tt.wantErr)
			}

			if err == nil && got != tt.want {
				t.Errorf("ParseAmount(%q) = %d, want %d",
					tt.input, got, tt.want)
			}
		})
	}
}

func FuzzParseAmount(f *testing.F) {
	// Seed inputs
	seeds := []string{
		"0",
		"1200",
		"500",
		"12abc",
		"-10",
		"",
		"00042",
		"999999999999999999999999999",
	}

	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		got, err := ParseAmount(input)

		// Empty input must be rejected.
		if input == "" {
			if err == nil {
				t.Fatalf("accepted empty input")
			}
			return
		}

		// Only ASCII decimal digits are accepted.
		for _, digit := range input {
			if digit < '0' || digit > '9' {
				if err == nil {
					t.Fatalf("accepted invalid input %q", input)
				}
				return
			}
		}

		// Check conversion and integer overflow.
		want, convErr := strconv.Atoi(input)
		if convErr != nil {
			if err == nil {
				t.Fatalf("accepted overflowing input %q", input)
			}
			return
		}

		if err != nil {
			t.Fatalf("unexpected error for %q: %v", input, err)
		}

		if got != want {
			t.Fatalf("ParseAmount(%q) = %d, want %d",
				input, got, want)
		}
	})
}
