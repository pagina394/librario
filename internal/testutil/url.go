// SPDX-FileCopyrightText: 2026 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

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
