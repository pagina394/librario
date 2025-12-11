// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package isbn_test

import (
	"regexp"
	"strings"
	"testing"

	"go.pagina394.com/librario/internal/isbn"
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
			want: "b6/8d/cd",
		},
		{
			name: "valid ISBN-10 with hyphens",
			give: "0-306-40615-2",
			want: "b6/8d/cd",
		},
		{
			name: "ISBN-10 with uppercase X check digit",
			give: "043942089X",
			want: "e9/58/35",
		},
		{
			name: "ISBN-10 with lowercase x check digit (normalized to uppercase)",
			give: "043942089x",
			want: "e9/58/35",
		},
		{
			name: "The Pragmatic Programmer ISBN-13",
			give: "9780135957059",
			want: "e5/9a/92",
		},
		{
			name: "The Pragmatic Programmer ISBN-10",
			give: "0135957052",
			want: "fd/cd/8a",
		},
		{
			name: "Clean Code ISBN-13",
			give: "9780132350884",
			want: "5b/9c/ce",
		},
		{
			name: "empty string",
			give: "",
			want: "cb/f2/9c",
		},
		{
			name: "single character",
			give: "1",
			want: "af/63/ac",
		},
		{
			name: "very long string",
			give: "12345678901234567890123456789012345678901234567890",
			want: "f8/68/e2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := isbn.StoragePath(tt.give)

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

			firstResult := isbn.StoragePath(tt.give[0])

			for i := 1; i < len(tt.give); i++ {
				got := isbn.StoragePath(tt.give[i])

				if got != firstResult {
					t.Errorf("StoragePath(%q) = %q, but StoragePath(%q) = %q; expected same result",
						tt.give[i], got, tt.give[0], firstResult)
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
		{
			name: "empty string",
			give: "",
		},
		{
			name: "single character",
			give: "X",
		},
		{
			name: "very long string",
			give: "12345678901234567890123456789012345678901234567890",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := isbn.StoragePath(tt.give)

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

func TestStoragePathDistribution(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		giveFirst  string
		giveSecond string
	}{
		{
			name:       "completely different ISBNs",
			giveFirst:  "9780306406157",
			giveSecond: "9781234567890",
		},
		{
			name:       "sequential ISBN-13s",
			giveFirst:  "9780306406157",
			giveSecond: "9780306406158",
		},
		{
			name:       "ISBNs differing by last digit",
			giveFirst:  "9780135957059",
			giveSecond: "9780135957050",
		},
		{
			name:       "ISBNs differing by middle digit",
			giveFirst:  "9780306406157",
			giveSecond: "9780316406157",
		},
		{
			name:       "ISBN-10 vs ISBN-13",
			giveFirst:  "0306406152",
			giveSecond: "9780306406157",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var (
				path1 = isbn.StoragePath(tt.giveFirst)
				path2 = isbn.StoragePath(tt.giveSecond)
			)

			if path1 == path2 {
				t.Errorf("StoragePath(%q) = StoragePath(%q) = %q; expected different paths for different ISBNs",
					tt.giveFirst, tt.giveSecond, path1)
			}
		})
	}
}
