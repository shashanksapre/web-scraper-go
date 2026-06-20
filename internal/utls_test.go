package internal

import (
	"strings"
	"testing"
)

func TestNormalizeURL(t *testing.T) {
	tests := []struct {
		name          string
		inputURL      string
		expected      string
		errorContains string // Empty string means no error expected
	}{
		{
			name:     "remove scheme",
			inputURL: "https://www.boot.dev/blog/path",
			expected: "www.boot.dev/blog/path",
		},
		{
			name:          "invalid url",
			inputURL:      "://invalid-url",
			expected:      "",
			errorContains: "missing protocol scheme",
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := normalizeURL(tc.inputURL)

			// Handle error cases
			if tc.errorContains != "" {
				if err == nil {
					t.Errorf("Test %v - '%s' FAIL: expected error containing '%s', got nil", i, tc.name, tc.errorContains)
					return
				}
				if !strings.Contains(err.Error(), tc.errorContains) {
					t.Errorf("Test %v - '%s' FAIL: expected error to contain '%s', got '%v'", i, tc.name, tc.errorContains, err)
					return
				}
				return // Error was expected and received, test passes for this case
			}

			// Handle success cases
			if err != nil {
				t.Errorf("Test %v - '%s' FAIL: unexpected error: %v", i, tc.name, err)
				return
			}

			if actual != tc.expected {
				t.Errorf("Test %v - %s FAIL: expected URL: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}
