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
			expected: "Test",
		},
		"no spaces with numbers": {
			input:    "test1",
			expected: "Test1",
		},
		"no spaces with -": {
			input:    "test-",
			expected: "Test-",
		},
		"no spaces with numbers and -": {
			input:    "test-1",
			expected: "Test-1",
		},
		"space with numbers and -": {
			input:    "test - 1",
			expected: "Test - 1",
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
				t.Errorf("NormalizeHeaderKey() = %v, want %v", got, tt.expected)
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
				t.Errorf("NormalizeHeaderKey() error = %v, wantErr %v", err, tt.expected)
				return
			}
		})
	}
}

func FuzzNormalizeHeaderKey(f *testing.F) {
	testcases := []string{"Hello, world", " ", "!12345"}
	for _, tc := range testcases {
		f.Add(tc) // Use f.Add to provide a seed corpus
	}
	f.Fuzz(func(t *testing.T, orig string) {
		_, err := NormalizeHeaderKey(orig)
		if err != nil {
			t.Errorf("NormalizeHeaderKey() error = %v", err)
		}
	})
}
