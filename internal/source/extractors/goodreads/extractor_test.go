// SPDX-FileCopyrightText: 2026 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package goodreads_test

import (
	"errors"
	"log/slog"
	"testing"

	"go.pagina394.com/librario/internal/isbn"
	"go.pagina394.com/librario/internal/source/extractors/goodreads"
	"go.pagina394.com/librario/internal/xhttp"
)

// testUserAgent is a Safari user agent used for live tests. Goodreads blocks
// requests without a realistic browser user agent, so we use a common macOS
// Safari string. Update this if live tests start failing with 403 responses.
const testUserAgent string = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.10 Safari/605.1.1"

func TestExtractor_Name(t *testing.T) {
	t.Parallel()

	extractor := goodreads.NewExtractor(nil, nil)

	got := extractor.Name()
	if got != "Goodreads" {
		t.Errorf("Name() = %q, want %q", got, "Goodreads")
	}
}

func TestExtractor_Priority(t *testing.T) {
	t.Parallel()

	extractor := goodreads.NewExtractor(nil, nil)

	got := extractor.Priority()
	if got != 3 {
		t.Errorf("Priority() = %d, want %d", got, 3)
	}
}

func TestExtractor_Ping(t *testing.T) {
	t.Parallel()

	extractor := goodreads.NewExtractor(nil, nil)

	err := extractor.Ping(t.Context())
	if err != nil {
		t.Errorf("Ping() error = %v, want nil", err)
	}
}

func TestExtractor_GetBook_InvalidISBN(t *testing.T) {
	t.Parallel()

	extractor := goodreads.NewExtractor(
		slog.New(slog.DiscardHandler),
		goodreads.NewClient(xhttp.NewClientForScraper("", "")),
	)

	tests := []struct {
		name    string
		give    string
		wantErr error
	}{
		{
			name:    "empty string",
			give:    "",
			wantErr: isbn.ErrInvalidISBN,
		},
		{
			name:    "too short",
			give:    "123",
			wantErr: isbn.ErrInvalidISBN,
		},
		{
			name:    "letters only",
			give:    "abcdefghijklm",
			wantErr: isbn.ErrInvalidISBN,
		},
		{
			name:    "invalid checksum ISBN-13",
			give:    "9780134190441",
			wantErr: isbn.ErrInvalidISBN,
		},
		{
			name:    "invalid checksum ISBN-10",
			give:    "0134190441",
			wantErr: isbn.ErrInvalidISBN,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := extractor.GetBook(t.Context(), tt.give)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("GetBook(%q) error = %v, want %v", tt.give, err, tt.wantErr)
			}
		})
	}
}

func TestExtractor_GetBook_Live(t *testing.T) { //nolint:paralleltest // live scraping tests must run sequentially to respect rate limits
	if testing.Short() {
		t.Skip("skipping live scraping of Goodreads data in short mode")
	}

	extractor := newTestExtractor(t)

	tests := []struct {
		name          string
		give          string
		wantTitle     string
		wantAuthor    string
		wantISBN13    string
		wantHasPages  bool
		wantHasRating bool
	}{
		{
			name:          "The Go Programming Language by ISBN-13",
			give:          "9780134190440",
			wantTitle:     "The Go Programming Language",
			wantAuthor:    "Alan A.A. Donovan",
			wantISBN13:    "9780134190440",
			wantHasPages:  true,
			wantHasRating: true,
		},
		{
			name:          "The Go Programming Language by ISBN-10",
			give:          "0134190440",
			wantTitle:     "The Go Programming Language",
			wantAuthor:    "Alan A.A. Donovan",
			wantISBN13:    "9780134190440",
			wantHasPages:  true,
			wantHasRating: true,
		},
		{
			name:          "ISBN with hyphens is normalized",
			give:          "978-0-13-419044-0",
			wantTitle:     "The Go Programming Language",
			wantAuthor:    "Alan A.A. Donovan",
			wantISBN13:    "9780134190440",
			wantHasPages:  true,
			wantHasRating: true,
		},
	}

	for _, tt := range tests { //nolint:paralleltest // live scraping tests must run sequentially to respect rate limits
		t.Run(tt.name, func(t *testing.T) {
			metadata, err := extractor.GetBook(t.Context(), tt.give)
			if err != nil {
				t.Fatalf("GetBook(%q) unexpected error: %v", tt.give, err)
			}

			if metadata.Title.Main != tt.wantTitle {
				t.Errorf("Title.Main = %q, want %q", metadata.Title.Main, tt.wantTitle)
			}

			if metadata.Identifiers.ISBN13 != tt.wantISBN13 {
				t.Errorf("Identifiers.ISBN13 = %q, want %q", metadata.Identifiers.ISBN13, tt.wantISBN13)
			}

			if len(metadata.Contributors) == 0 {
				t.Error("Contributors is empty, want at least one contributor")
			} else if metadata.Contributors[0].Name != tt.wantAuthor {
				t.Errorf("Contributors[0].Name = %q, want %q", metadata.Contributors[0].Name, tt.wantAuthor)
			}

			if tt.wantHasPages && metadata.Publication.Pages == 0 {
				t.Error("Publication.Pages = 0, want non-zero page count")
			}

			if tt.wantHasRating && metadata.Reviews.Rating == 0 {
				t.Error("Reviews.Rating = 0, want non-zero rating")
			}

			if tt.wantHasRating && metadata.Reviews.RatingsCount == 0 {
				t.Error("Reviews.RatingsCount = 0, want non-zero ratings count")
			}
		})
	}
}

func TestExtractor_GetBook_LiveBookWithSeries(t *testing.T) { //nolint:paralleltest // live scraping tests must run sequentially to respect rate limits
	if testing.Short() {
		t.Skip("skipping live scraping of Goodreads data in short mode")
	}

	extractor := newTestExtractor(t)

	// "The Lord of the Rings" by J.R.R. Tolkien — part of the "Middle-earth"
	// series.
	metadata, err := extractor.GetBook(t.Context(), "9780618640157")
	if err != nil {
		t.Fatalf("GetBook() unexpected error: %v", err)
	}

	if metadata.Title.Main == "" {
		t.Error("Title.Main is empty — page structure may have changed")
	}

	if len(metadata.Contributors) == 0 {
		t.Error("Contributors is empty, want at least one contributor")
	}

	if len(metadata.Series) == 0 {
		t.Error("Series is empty, want at least one series entry for Middle-earth")
	}

	if metadata.Description.Full == "" {
		t.Error("Description.Full is empty — page structure may have changed")
	}

	if len(metadata.Subjects.Genres) == 0 {
		t.Error("Subjects.Genres is empty — page structure may have changed")
	}
}

func TestExtractor_GetBook_LivePopulatesAllFields(t *testing.T) { //nolint:paralleltest // live scraping tests must run sequentially to respect rate limits
	if testing.Short() {
		t.Skip("skipping live scraping of Goodreads data in short mode")
	}

	extractor := newTestExtractor(t)

	// "Dune" by Frank Herbert, a well-known book with rich metadata.
	metadata, err := extractor.GetBook(t.Context(), "9780593099322")
	if err != nil {
		t.Fatalf("GetBook() unexpected error: %v", err)
	}

	if metadata.Title.Main == "" {
		t.Error("Title.Main is empty — page structure may have changed")
	}

	if metadata.Description.Full == "" {
		t.Error("Description.Full is empty — page structure may have changed")
	}

	if metadata.Identifiers.ISBN13 == "" {
		t.Error("Identifiers.ISBN13 is empty — page structure may have changed")
	}

	if metadata.Publication.Publisher.Name == "" {
		t.Error("Publication.Publisher.Name is empty — page structure may have changed")
	}

	if metadata.Publication.Pages == 0 {
		t.Error("Publication.Pages = 0 — page structure may have changed")
	}

	if metadata.Publication.Language == "" {
		t.Error("Publication.Language is empty — page structure may have changed")
	}

	if metadata.Publication.Cover == "" {
		t.Error("Publication.Cover is empty — page structure may have changed")
	}

	if len(metadata.Contributors) == 0 {
		t.Error("Contributors is empty, want at least one contributor")
	}

	if metadata.Reviews.Rating == 0 {
		t.Error("Reviews.Rating = 0 — page structure may have changed")
	}

	if metadata.Reviews.RatingsCount == 0 {
		t.Error("Reviews.RatingsCount = 0 — page structure may have changed")
	}

	if metadata.Reviews.Count == 0 {
		t.Error("Reviews.Count = 0 — page structure may have changed")
	}

	if len(metadata.Subjects.Genres) == 0 {
		t.Error("Subjects.Genres is empty — page structure may have changed")
	}

	if len(metadata.Series) == 0 {
		t.Error("Series is empty, want at least one series entry for Dune")
	}
}

func newTestExtractor(t *testing.T) *goodreads.Extractor {
	t.Helper()

	var (
		httpClient = xhttp.NewClientForScraper(testUserAgent, "")
		client     = goodreads.NewClient(httpClient)
		logger     = slog.New(slog.DiscardHandler)
		extractor  = goodreads.NewExtractor(logger, client)
	)

	return extractor
}
