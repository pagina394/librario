// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package book_test

import (
	"net/url"
	"strings"
	"testing"

	"go.pagina394.com/librario/internal/book"
)

func TestHardcoverURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		give string
		want string
	}{
		{
			name: "valid simple slug",
			give: "the-great-gatsby",
			want: "https://hardcover.app/books/the-great-gatsby",
		},
		{
			name: "valid slug with numbers",
			give: "1984-george-orwell",
			want: "https://hardcover.app/books/1984-george-orwell",
		},
		{
			name: "empty slug",
			give: "",
			want: "https://hardcover.app/books",
		},
		{
			name: "single character slug",
			give: "a",
			want: "https://hardcover.app/books/a",
		},
		{
			name: "slug with spaces",
			give: "the great gatsby",
			want: "https://hardcover.app/books/the%20great%20gatsby",
		},
		{
			name: "slug with special characters",
			give: "book&author=test",
			want: "https://hardcover.app/books/book&author=test",
		},
		{
			name: "slug with unicode characters",
			give: "café-rené",
			want: "https://hardcover.app/books/caf%C3%A9-ren%C3%A9",
		},
		{
			name: "slug with forward slash",
			give: "part1/part2",
			want: "https://hardcover.app/books/part1/part2",
		},
		{
			name: "slug with path traversal",
			give: "../admin",
			want: "https://hardcover.app/admin",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := book.HardcoverURL(tt.give)
			if err != nil {
				t.Fatalf("HardcoverURL() unexpected error = %v", err)
			}

			if got != tt.want {
				t.Errorf("HardcoverURL() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAnnasArchiveURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		giveIdentifier book.Identifiers
		givePublisher  string
		giveAuthor     string
		giveTitle      string
		giveLang       string
		wantQuery      map[string]string
	}{
		{
			name: "all fields populated with ISBN13",
			giveIdentifier: book.Identifiers{
				ISBN13: "9780140328721",
				ISBN10: "",
			},
			givePublisher: "Penguin",
			giveAuthor:    "F. Scott Fitzgerald",
			giveTitle:     "The Great Gatsby",
			giveLang:      "en",
			wantQuery: map[string]string{
				"q":          "9780140328721",
				"termtype_1": "author",
				"termval_1":  "F. Scott Fitzgerald",
				"termtype_2": "publisher",
				"termval_2":  "Penguin",
				"termtype_3": "title",
				"termval_3":  "The Great Gatsby",
				"lang":       "en",
			},
		},
		{
			name: "all fields populated with ISBN10 only",
			giveIdentifier: book.Identifiers{
				ISBN13: "",
				ISBN10: "0140328726",
			},
			givePublisher: "Penguin",
			giveAuthor:    "F. Scott Fitzgerald",
			giveTitle:     "The Great Gatsby",
			giveLang:      "en",
			wantQuery: map[string]string{
				"q":          "0140328726",
				"termtype_1": "author",
				"termval_1":  "F. Scott Fitzgerald",
				"termtype_2": "publisher",
				"termval_2":  "Penguin",
				"termtype_3": "title",
				"termval_3":  "The Great Gatsby",
				"lang":       "en",
			},
		},
		{
			name: "both ISBN13 and ISBN10 provided (ISBN13 priority)",
			giveIdentifier: book.Identifiers{
				ISBN13: "9780140328721",
				ISBN10: "0140328726",
			},
			givePublisher: "Penguin",
			giveAuthor:    "F. Scott Fitzgerald",
			giveTitle:     "The Great Gatsby",
			giveLang:      "en",
			wantQuery: map[string]string{
				"q":          "9780140328721",
				"termtype_1": "author",
				"termval_1":  "F. Scott Fitzgerald",
				"termtype_2": "publisher",
				"termval_2":  "Penguin",
				"termtype_3": "title",
				"termval_3":  "The Great Gatsby",
				"lang":       "en",
			},
		},
		{
			name: "no ISBN provided, only metadata",
			giveIdentifier: book.Identifiers{
				ISBN13: "",
				ISBN10: "",
			},
			givePublisher: "Penguin",
			giveAuthor:    "F. Scott Fitzgerald",
			giveTitle:     "The Great Gatsby",
			giveLang:      "en",
			wantQuery: map[string]string{
				"termtype_1": "author",
				"termval_1":  "F. Scott Fitzgerald",
				"termtype_2": "publisher",
				"termval_2":  "Penguin",
				"termtype_3": "title",
				"termval_3":  "The Great Gatsby",
				"lang":       "en",
			},
		},
		{
			name: "all empty strings",
			giveIdentifier: book.Identifiers{
				ISBN13: "",
				ISBN10: "",
			},
			givePublisher: "",
			giveAuthor:    "",
			giveTitle:     "",
			giveLang:      "",
			wantQuery: map[string]string{
				"termtype_1": "author",
				"termval_1":  "",
				"termtype_2": "publisher",
				"termval_2":  "",
				"termtype_3": "title",
				"termval_3":  "",
				"lang":       "",
			},
		},
		{
			name: "special characters in publisher and author",
			giveIdentifier: book.Identifiers{
				ISBN13: "",
				ISBN10: "",
			},
			givePublisher: "O'Reilly",
			giveAuthor:    "John & Jane Doe",
			giveTitle:     "Testing 101",
			giveLang:      "en",
			wantQuery: map[string]string{
				"termtype_1": "author",
				"termval_1":  "John & Jane Doe",
				"termtype_2": "publisher",
				"termval_2":  "O'Reilly",
				"termtype_3": "title",
				"termval_3":  "Testing 101",
				"lang":       "en",
			},
		},
		{
			name: "spaces in parameters",
			giveIdentifier: book.Identifiers{
				ISBN13: "",
				ISBN10: "",
			},
			givePublisher: "Penguin Books",
			giveAuthor:    "F. Scott Fitzgerald",
			giveTitle:     "The Great Gatsby",
			giveLang:      "en",
			wantQuery: map[string]string{
				"termtype_1": "author",
				"termval_1":  "F. Scott Fitzgerald",
				"termtype_2": "publisher",
				"termval_2":  "Penguin Books",
				"termtype_3": "title",
				"termval_3":  "The Great Gatsby",
				"lang":       "en",
			},
		},
		{
			name: "unicode characters in author and title",
			giveIdentifier: book.Identifiers{
				ISBN13: "",
				ISBN10: "",
			},
			givePublisher: "",
			giveAuthor:    "René Descartes",
			giveTitle:     "Café Philosophy",
			giveLang:      "fr",
			wantQuery: map[string]string{
				"termtype_1": "author",
				"termval_1":  "René Descartes",
				"termtype_2": "publisher",
				"termval_2":  "",
				"termtype_3": "title",
				"termval_3":  "Café Philosophy",
				"lang":       "fr",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := book.AnnasArchiveURL(tt.giveIdentifier, tt.givePublisher, tt.giveAuthor, tt.giveTitle, tt.giveLang)
			if err != nil {
				t.Fatalf("AnnasArchiveURL() unexpected error = %v", err)
			}

			if !strings.HasPrefix(got, "https://annas-archive.org/search?") {
				t.Errorf("AnnasArchiveURL() = %q, expected to start with https://annas-archive.org/search?", got)

				return
			}

			parsedURL, err := url.Parse(got)
			if err != nil {
				t.Fatalf("Failed to parse returned URL %q: %v", got, err)
			}

			gotQuery := parsedURL.Query()

			for key, wantValue := range tt.wantQuery {
				if gotValue := gotQuery.Get(key); gotValue != wantValue {
					t.Errorf("Query parameter %q = %q, want %q", key, gotValue, wantValue)
				}
			}

			if tt.giveIdentifier.ISBN13 == "" && tt.giveIdentifier.ISBN10 == "" {
				if gotQuery.Has("q") {
					t.Errorf("Query parameter 'q' should not be present when no ISBN is provided, but got: %q", gotQuery.Get("q"))
				}
			}
		})
	}
}
