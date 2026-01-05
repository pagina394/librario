// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package cacheutil_test

import (
	"net/http"
	"regexp"
	"testing"

	"go.pagina394.com/librario/internal/cacheutil"
	"go.pagina394.com/librario/internal/testutil"
)

// hexPattern matches valid lowercase hexadecimal strings.
var hexPattern = regexp.MustCompile(`^[0-9a-f]+$`)

func TestKey(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		give      *http.Request
		wantEmpty bool
	}{
		{
			name:      "returns empty string for nil request",
			give:      nil,
			wantEmpty: true,
		},
		{
			name: "returns empty string for nil URL",
			give: &http.Request{
				URL:    nil,
				Method: http.MethodGet,
			},
			wantEmpty: true,
		},
		{
			name: "returns non-empty string for valid GET request",
			give: &http.Request{
				Method: http.MethodGet,
				URL:    testutil.MustParseURL(t, "http://example.com/v1/book/9780321336316/"),
			},
			wantEmpty: false,
		},
		{
			name: "returns non-empty string for valid POST request",
			give: &http.Request{
				Method: http.MethodPost,
				URL:    testutil.MustParseURL(t, "http://example.com/v1/book/9780321336316/"),
			},
			wantEmpty: false,
		},
		{
			name: "returns non-empty string for URL with query parameters",
			give: &http.Request{
				Method: http.MethodGet,
				URL:    testutil.MustParseURL(t, "http://example.com/v1/book/9780321336316/?key=value"),
			},
			wantEmpty: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := cacheutil.Key(tt.give)

			if tt.wantEmpty && got != "" {
				t.Errorf("Key() = %q, want empty string", got)
			}

			if !tt.wantEmpty && got == "" {
				t.Error("Key() = empty string, want non-empty")
			}
		})
	}
}

func TestKey_Output_Format(t *testing.T) {
	t.Parallel()

	var (
		req = &http.Request{
			Method: http.MethodGet,
			URL:    testutil.MustParseURL(t, "http://example.com/v1/book/9780321336316/"),
		}
		got = cacheutil.Key(req)
	)

	if !hexPattern.MatchString(got) {
		t.Errorf("Key() = %q, want valid hexadecimal string", got)
	}

	if len(got) > 16 {
		t.Errorf("Key() = %q has length %d, want at most 16", got, len(got))
	}
}

func TestKey_Determinism(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		give *http.Request
	}{
		{
			name: "same GET request produces same key",
			give: &http.Request{
				Method: http.MethodGet,
				URL:    testutil.MustParseURL(t, "http://example.com/v1/book/9780321336316/"),
			},
		},
		{
			name: "same POST request produces same key",
			give: &http.Request{
				Method: http.MethodPost,
				URL:    testutil.MustParseURL(t, "http://example.com/v1/book/9780321336316/"),
			},
		},
		{
			name: "same request with query produces same key",
			give: &http.Request{
				Method: http.MethodGet,
				URL:    testutil.MustParseURL(t, "http://example.com/v1/book/9780321336316/?key=value"),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var (
				first  = cacheutil.Key(tt.give)
				second = cacheutil.Key(tt.give)
			)

			if first != second {
				t.Errorf("Key() not deterministic: first=%q, second=%q", first, second)
			}
		})
	}
}

func TestKey_Differentiation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		give1 *http.Request
		give2 *http.Request
	}{
		{
			name: "different HTTP methods produce different keys",
			give1: &http.Request{
				Method: http.MethodGet,
				URL:    testutil.MustParseURL(t, "http://example.com/v1/book/9780321336316/"),
			},
			give2: &http.Request{
				Method: http.MethodPost,
				URL:    testutil.MustParseURL(t, "http://example.com/v1/book/9780321336316/"),
			},
		},
		{
			name: "different paths produce different keys",
			give1: &http.Request{
				Method: http.MethodGet,
				URL:    testutil.MustParseURL(t, "http://example.com/v1/book/9780321336316/"),
			},
			give2: &http.Request{
				Method: http.MethodGet,
				URL:    testutil.MustParseURL(t, "http://example.com/v1/book/9780321336316/cover"),
			},
		},
		{
			name: "different hosts produce different keys",
			give1: &http.Request{
				Method: http.MethodGet,
				URL:    testutil.MustParseURL(t, "http://example.com/v1/book/9780321336316/"),
			},
			give2: &http.Request{
				Method: http.MethodGet,
				URL:    testutil.MustParseURL(t, "http://example.org/v1/book/9780321336316/"),
			},
		},
		{
			name: "different schemes produce different keys",
			give1: &http.Request{
				Method: http.MethodGet,
				URL:    testutil.MustParseURL(t, "http://example.com/v1/book/9780321336316/"),
			},
			give2: &http.Request{
				Method: http.MethodGet,
				URL:    testutil.MustParseURL(t, "https://example.com/v1/book/9780321336316/"),
			},
		},
		{
			name: "different query values produce different keys",
			give1: &http.Request{
				Method: http.MethodGet,
				URL:    testutil.MustParseURL(t, "http://example.com/v1/book/9780321336316/?foo"),
			},
			give2: &http.Request{
				Method: http.MethodGet,
				URL:    testutil.MustParseURL(t, "http://example.com/v1/book/9780321336316/?bar"),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var (
				key1 = cacheutil.Key(tt.give1)
				key2 = cacheutil.Key(tt.give2)
			)

			if key1 == key2 {
				t.Errorf("Key() should produce different keys for different inputs, got %q for both", key1)
			}
		})
	}
}

func TestKey_URL_Normalization(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		give1 *http.Request
		give2 *http.Request
	}{
		{
			name: "normalizes query parameter order",
			give1: &http.Request{
				Method: http.MethodGet,
				URL:    testutil.MustParseURL(t, "http://example.com/v1/book/9780321336316/?b=2&a=1"),
			},
			give2: &http.Request{
				Method: http.MethodGet,
				URL:    testutil.MustParseURL(t, "http://example.com/v1/book/9780321336316/?a=1&b=2"),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var (
				key1 = cacheutil.Key(tt.give1)
				key2 = cacheutil.Key(tt.give2)
			)

			if key1 != key2 {
				t.Errorf("Key() should produce same key after normalization: got %q and %q", key1, key2)
			}
		})
	}
}
