package testutil

import (
	"net/url"
	"testing"
)

// MustParseURL parses a URL string and exits the test if it fails.
func MustParseURL(t *testing.T, rawURL string) *url.URL {
	t.Helper()

	u, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("failed to parse test URL: %v", err)
	}

	return u
}
