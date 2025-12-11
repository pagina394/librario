// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package googlebooks

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/bytedance/sonic"
	"go.cipher.host/x/xerrors"
)

const (
	// ErrInvalidURL is returned when an URL cannot be parsed.
	ErrInvalidURL xerrors.Error = "URL cannot be parsed"

	// ErrMissingISBN is returned when the isbn argument is empty.
	ErrMissingISBN xerrors.Error = "isbn cannot be empty"

	// ErrBookURL is returned when the book URL cannot be built for whatever
	// reason.
	ErrBookURL xerrors.Error = "failed to build book URL"

	// ErrBookNotFound is returned when a book is not found in the ISBNDB API.
	ErrBookNotFound xerrors.Error = "book not found"
)

// bookResponse represents the JSON response wrapper returned by the Google
// Books API when searching for books.
type bookResponse struct {
	// Items contains the list of volumes (books) that match the search
	// criteria.
	Items []bookData `json:"items"`
}

// bookData represents a single bookData volume from the Google Books API. It
// contains comprehensive information about a book.
type bookData struct {
	// SearchInfo contains information specific to how this volume appeared
	// in search results.
	SearchInfo searchInfo `json:"searchInfo"`

	// VolumeInfo contains the core bibliographic information about the book.
	VolumeInfo bookInfo `json:"volumeInfo"`
}

// bookInfo contains the core bibliographic and descriptive information about a
// book volume.
type bookInfo struct {
	// Title contains the main title of the book.
	Title string `json:"title"`

	// Subtitle contains the subtitle of the book, if any.
	Subtitle string `json:"subtitle"`

	// Publisher contains the name of the book's publisher.
	Publisher string `json:"publisher"`

	// PublishedDate contains the publication date, which may be in various
	// formats (YYYY, YYYY-MM, YYYY-MM-DD) depending on available data.
	PublishedDate string `json:"publishedDate"`

	// Description contains the book's description or summary text.
	Description string `json:"description"`

	// MaturityRating indicates the content rating (e.g., "NOT_MATURE",
	// "MATURE").
	MaturityRating string `json:"maturityRating"`

	// Language contains the book's primary language code (e.g., "en", "es").
	Language string `json:"language"`

	// PrintType describes the type of publication (e.g., "BOOK", "MAGAZINE").
	PrintType string `json:"printType"`

	// IndustryIdentifiers contains a list of standard book identifiers such as
	// ISBN-10, ISBN-13, and other industry codes.
	IndustryIdentifiers []industryIdentifier `json:"industryIdentifiers"`

	// Authors contains a list of the book's authors in order of attribution.
	Authors []string `json:"authors"`

	// Categories contains a list of subject categories or genres the book
	// belongs to.
	Categories []string `json:"categories"`

	// PageCount contains the total number of pages in the book.
	PageCount int `json:"pageCount"`
}

// industryIdentifier represents a standard book identifier such as ISBN-10,
// ISBN-13, ISSN, or other industry-standard codes used to uniquely identify
// published works.
type industryIdentifier struct {
	// Type indicates the type of identifier (e.g., "ISBN_10", "ISBN_13",
	// "ISSN", "OTHER").
	Type string `json:"type"`

	// Identifier contains the actual identifier value (e.g., the ISBN number).
	Identifier string `json:"identifier"`
}

// searchInfo contains information specific to how this volume appeared in
// search results, including relevant text excerpts.
type searchInfo struct {
	// TextSnippet contains a brief text excerpt from the book that is relevant
	// to the search query, typically with search terms highlighted.
	TextSnippet string `json:"textSnippet"`
}

// GetBook retrieves a book by its ISBN from the ISBNDB API. The isbn parameter
// can be either ISBN-10 or ISBN-13.
func (c *Client) getBook(ctx context.Context, isbn string) (*bookData, error) {
	if isbn == "" {
		return nil, ErrMissingISBN
	}

	uri, err := url.JoinPath(baseURL, "books", "v1", "volumes")
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrBookURL, err)
	}

	parsedURI, err := url.Parse(uri)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidURL, err)
	}

	query := parsedURI.Query()
	query.Set("q", "isbn:"+isbn)
	query.Set("key", c.key)

	parsedURI.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, parsedURI.String(), http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return nil, err
	}

	if resp.response.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("%w: ISBN %s", ErrBookNotFound, isbn)
	}

	var bookResp bookResponse
	if err = sonic.Unmarshal(resp.body, &bookResp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}

	if len(bookResp.Items) == 0 {
		return nil, fmt.Errorf("%w: ISBN %s", ErrBookNotFound, isbn)
	}

	return &bookResp.Items[0], nil
}
