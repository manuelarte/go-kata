package testing_parallel_fuzz_harness

import (
	"errors"
	"testing"
)

func TestNormalizeHeaderKeyNoErrors(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    string
		expected string
	}{
		"no spaces only lowercase": {
			input:    "test",
			expected: "test",
		},
		"no spaces with numbers": {
			input:    "test1",
			expected: "test1",
		},
		"no spaces with -": {
			input:    "test-",
			expected: "test-",
		},
		"no spaces with numbers and -": {
			input:    "test-1",
			expected: "test-1",
		},
		"space with numbers and -": {
			input:    "test - 1",
			expected: "test - 1",
		},
		"canonical header content-type": {
			input:    "content-type",
			expected: "Content-Type",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := NormalizeHeaderKey(tt.input)
			if err != nil {
				t.Errorf("NormalizeHeaderKey() error = %v", err)
				return
			}
			if got != tt.expected {
				t.Errorf("NormalizeHeaderKey() = %v, want %v", got, tt.input)
			}
		})
	}
}

func TestNormalizeHeaderKeyErrors(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    string
		expected error
	}{
		"non-ascii characters": {
			input:    "\xbd",
			expected: NonAsciiError{Position: 0},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := NormalizeHeaderKey(tt.input)
			if !errors.Is(err, tt.expected) {
				t.Errorf("NormalizeHeaderKey() error = %v, want %v", err, tt.expected)
				return
			}
		})
	}
}
