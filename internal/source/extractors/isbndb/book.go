// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package isbndb

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/bytedance/sonic"
	"go.cipher.host/x/xerrors"
	"go.pagina394.com/librario/internal/money"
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

// bookData represents a complete book record from the ISBNDB API.
type bookData struct {
	// Title contains the main title of the book.
	Title string `json:"title,omitempty"`

	// ISBN contains the 10-digit ISBN identifier for the book.
	ISBN string `json:"isbn,omitempty"`

	// ISBN13 contains the 13-digit ISBN identifier for the book.
	ISBN13 string `json:"isbn13,omitempty"`

	// Binding describes the book format (e.g., "Hardcover", "Paperback", "Mass
	// Market Paperback").
	Binding string `json:"binding,omitempty"`

	// Publisher contains the name of the book's publisher.
	Publisher string `json:"publisher,omitempty"`

	// Language contains the book's language in ISO-639 format.
	Language string `json:"language,omitempty"`

	// DatePublished contains the publication date in date format (YYYY-MM-DD).
	DatePublished string `json:"date_published,omitempty"`

	// Pages contains the number of pages in the book. Can be nil if not available.
	Pages *int `json:"pages,omitempty"`

	// Overview contains a brief description or overview of the book's content.
	Overview string `json:"overview,omitempty"`

	// ImageOriginal contains the URL to the original high-resolution book cover
	// image.
	ImageOriginal string `json:"image_original,omitempty"`

	// Excerpt contains a text excerpt from the book's content.
	Excerpt string `json:"excerpt,omitempty"`

	// Synopsis contains a detailed synopsis or summary of the book.
	Synopsis string `json:"synopsis,omitempty"`

	// Authors contains a list of the book's authors.
	Authors []string `json:"authors,omitempty"`

	// Subjects contains a list of subject categories or topics the book covers.
	Subjects []string `json:"subjects,omitempty"`

	// Prices contains real-time pricing information from various merchants.
	Prices []price `json:"prices,omitempty"`

	// MSRP contains the suggested retail price of the book in USD.
	MSRP money.Cent `json:"msrp"`
}

// bookResponse represents the JSON response wrapper returned by the ISBNDB API
// when requesting a single book by ISBN. The actual book data is nested within
// this structure.
type bookResponse struct {
	Book bookData `json:"book"`
}

// price represents real-time pricing information from a merchant in the ISBNDB
// API.
type price struct {
	// Condition describes the book's condition (e.g., "New", "Used",
	// "Acceptable").
	Condition string `json:"condition,omitempty"`

	// Merchant contains the name of the merchant or retailer offering this
	// price.
	Merchant string `json:"merchant,omitempty"`

	// Link contains the direct URL to purchase the book from this merchant.
	Link string `json:"link,omitempty"`

	// Price contains the base price of the book as a string (may include
	// currency symbol).
	Price money.Cent `json:"price"`
}

// isEmpty returns true if the bookData contains no meaningful information. A
// book is considered empty if it has no title and no ISBN identifiers.
func (b *bookData) isEmpty() bool {
	return b.Title == "" && b.ISBN == "" && b.ISBN13 == ""
}

// GetBook retrieves a book by its ISBN from the ISBNDB API. The isbn parameter
// can be either ISBN-10 or ISBN-13.
func (c *Client) getBook(ctx context.Context, isbn string) (*bookData, error) {
	if isbn == "" {
		return nil, ErrMissingISBN
	}

	uri, err := url.JoinPath(c.baseURL, "book", isbn)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrBookURL, err)
	}

	parsedURI, err := url.Parse(uri)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidURL, err)
	}

	if c.baseURL == ProBaseURL {
		query := parsedURI.Query()
		query.Set("with_prices", "1")

		parsedURI.RawQuery = query.Encode()
	}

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

	if bookResp.Book.isEmpty() {
		return nil, fmt.Errorf("%w: ISBN %s", ErrBookNotFound, isbn)
	}

	return &bookResp.Book, nil
}

func (b *bookData) pages() int {
	if b.Pages == nil {
		return 0
	}

	return *b.Pages
}
