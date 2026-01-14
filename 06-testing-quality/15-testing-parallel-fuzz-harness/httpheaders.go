package testing_parallel_fuzz_harness

import (
	"fmt"
	"unicode"
)

type NonAsciiError struct {
	Position int
}

func (e NonAsciiError) Error() string {
	return fmt.Sprintf("non-ascii character found at position %d", e.Position)
}

func NormalizeHeaderKey(s string) (string, error) {
	if err := isASCII(s); err != nil {
		return "", fmt.Errorf("found non-ascii characters: %w", err)
	}
	return s, nil
}

func isASCII(s string) error {
	for i := 0; i < len(s); i++ {
		if s[i] > unicode.MaxASCII {
			return NonAsciiError{Position: i}
		}
	}
	return nil
}
