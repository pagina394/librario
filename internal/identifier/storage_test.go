// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package identifier_test

import (
	"regexp"
	"strings"
	"testing"

	"go.pagina394.com/librario/internal/identifier"
)

func TestStoragePath(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		give string
		want string
	}{
		{
			name: "valid ISBN-13 without hyphens",
			give: "9780306406157",
			want: "29/e5/cd",
		},
		{
			name: "valid ISBN-13 with hyphens",
			give: "978-0-306-40615-7",
			want: "29/e5/cd",
		},
		{
			name: "valid ISBN-13 with leading and trailing spaces",
			give: " 9780306406157 ",
			want: "29/e5/cd",
		},
		{
			name: "valid ISBN-10 without hyphens",
			give: "0306406152",
			want: "29/e5/cd",
		},
		{
			name: "valid ISBN-10 with hyphens",
			give: "0-306-40615-2",
			want: "29/e5/cd",
		},
		{
			name: "ISBN-10 with uppercase X check digit",
			give: "043942089X",
			want: "f6/75/77",
		},
		{
			name: "ISBN-10 with lowercase x check digit (normalized to uppercase)",
			give: "043942089x",
			want: "f6/75/77",
		},
		{
			name: "The Pragmatic Programmer ISBN-13",
			give: "9780135957059",
			want: "e5/9a/92",
		},
		{
			name: "The Pragmatic Programmer ISBN-10",
			give: "0135957052",
			want: "e5/9a/92",
		},
		{
			name: "Clean Code ISBN-13",
			give: "9780132350884",
			want: "5b/9c/ce",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			isbn, err := identifier.NewISBN(tt.give)
			if err != nil {
				t.Errorf("invalid ISBN: %s", tt.give)
			}

			got := isbn.StoragePath()

			if got != tt.want {
				t.Errorf("StoragePath(%q) = %q, want %q", tt.give, got, tt.want)
			}
		})
	}
}

func TestStoragePathDeterminism(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		give []string
	}{
		{
			name: "same ISBN-13 called multiple times",
			give: []string{
				"9780306406157",
				"9780306406157",
				"9780306406157",
			},
		},
		{
			name: "ISBN-13 with different formatting",
			give: []string{
				"9780306406157",
				"978-0-306-40615-7",
				"978-0306-40615-7",
				" 9780306406157 ",
				"  978-0-306-40615-7  ",
			},
		},
		{
			name: "ISBN-10 with different formatting",
			give: []string{
				"0306406152",
				"0-306-40615-2",
				" 0306406152 ",
				"0-306-40615-2",
			},
		},
		{
			name: "ISBN-10 with X check digit in different cases",
			give: []string{
				"043942089X",
				"043942089x",
				"0-439-42089-X",
				"0-439-42089-x",
				" 043942089X ",
				" 043942089x ",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if len(tt.give) == 0 {
				t.Fatal("test case must have at least one input")
			}

			var firstResult string

			for i := range len(tt.give) {
				isbn, err := identifier.NewISBN(tt.give[i])
				if err != nil {
					t.Errorf("invalid ISBN: %s", tt.give[i])
				}

				got := isbn.StoragePath()

				if i == 0 {
					firstResult = got
				}

				if got != firstResult {
					t.Errorf("StoragePath(%s) = %s, want %s", tt.give[0], got, firstResult)
				}
			}
		})
	}
}

func TestStoragePathFormat(t *testing.T) {
	t.Parallel()

	validPathPattern := regexp.MustCompile(`^[0-9a-f]{2}/[0-9a-f]{2}/[0-9a-f]{2}$`)

	tests := []struct {
		name string
		give string
	}{
		{
			name: "valid ISBN-13",
			give: "9780306406157",
		},
		{
			name: "valid ISBN-10",
			give: "0306406152",
		},
		{
			name: "ISBN with hyphens",
			give: "978-0-306-40615-7",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			isbn, err := identifier.NewISBN(tt.give)
			if err != nil {
				t.Errorf("Invalid ISBN: %s: %s", isbn, err)
			}

			got := isbn.StoragePath()

			if len(got) != 8 {
				t.Errorf("StoragePath(%q) = %q has length %d, want 8", tt.give, got, len(got))
			}

			if !validPathPattern.MatchString(got) {
				t.Errorf("StoragePath(%q) = %q does not match expected format aa/bb/cc (lowercase hex)", tt.give, got)
			}

			slashCount := strings.Count(got, "/")
			if slashCount != 2 {
				t.Errorf("StoragePath(%q) = %q contains %d slashes, want exactly 2", tt.give, got, slashCount)
			}

			segments := strings.Split(got, "/")
			if len(segments) != 3 {
				t.Errorf("StoragePath(%q) = %q splits into %d segments, want 3", tt.give, got, len(segments))

				return
			}

			for i, segment := range segments {
				if len(segment) != 2 {
					t.Errorf("StoragePath(%q) = %q segment %d (%q) has length %d, want 2",
						tt.give, got, i, segment, len(segment))
				}
			}
		})
	}
}
