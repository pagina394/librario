// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package isbndb

import (
	"context"
	"log/slog"
	"time"

	"go.pagina394.com/librario/internal/book"
	"go.pagina394.com/librario/internal/database/gendb"
	"go.pagina394.com/librario/internal/identifier"
	"go.pagina394.com/librario/internal/source"
)

// Extractor implements the source.Extractor interface to fetch book data from
// the ISBNDB API and convert it to a book.Metadata object.
type Extractor struct {
	logger *slog.Logger
	client *Client
}

// Compile-time check to ensure Extractor implements the source.Extractor
// interface.
var _ source.Extractor = (*Extractor)(nil)

// NewExtractor returns a new Extractor instance.
func NewExtractor(logger *slog.Logger, isbndbClient *Client) *Extractor {
	return &Extractor{
		logger: logger,
		client: isbndbClient,
	}
}

// Name returns the name of this extractor.
func (*Extractor) Name() string {
	return "ISBNDB"
}

// Priority returns the priority for this extractor, which should be higher than
// googlebooks.Extractor, but lower than hardcover.Extractor.
func (*Extractor) Priority() int {
	return 1
}

// Ping performs a health check against the ISBNDB API.
func (e *Extractor) Ping(ctx context.Context) error {
	return e.client.ping(ctx)
}

// GetBook fetches book information from the ISBNDB API and converts it to a
// book.Metadata object.
func (e *Extractor) GetBook(ctx context.Context, isbn identifier.ISBN) (*book.Metadata, error) {
	bookData, err := e.client.getBook(ctx, isbn.String())
	if err != nil {
		return nil, err
	}

	metadata := book.Metadata{}

	metadata.Identifiers.ISBN = isbn

	metadata.Title.Main = bookData.Title

	if len(bookData.Authors) > 0 {
		metadata.Contributors = append(metadata.Contributors, book.Contributor{
			Name: bookData.Authors[0],
			Role: "Author",
		})
	}

	metadata.Publication.Publisher.Name = bookData.Publisher
	metadata.Publication.Date = bookData.DatePublished
	metadata.Publication.Pages = bookData.pages()
	metadata.Publication.Language = bookData.Language
	metadata.Publication.Cover = bookData.ImageOriginal

	mediaType := gendb.MediaType(bookData.Binding)
	if mediaType.Valid() {
		metadata.Publication.MediaType = &mediaType
	} else {
		e.logger.Warn("ignoring unknown media type", "binding", bookData.Binding)
	}

	metadata.Description.Short = bookData.Overview
	metadata.Description.Full = bookData.Synopsis
	metadata.Description.Excerpt = bookData.Excerpt

	if len(bookData.Subjects) > 0 {
		for _, subject := range bookData.Subjects {
			if subject != "" && subject != "Subjects" {
				metadata.Subjects.Genres = append(metadata.Subjects.Genres, book.Tag{
					Name: book.NormalizeTag(subject),
				})
			}
		}
	}

	if len(bookData.Prices) > 0 {
		for _, price := range bookData.Prices {
			if price.Price.IsSet() && price.Merchant != "" {
				bookPrice := book.Price{
					Vendor:     price.Merchant,
					URL:        price.Link,
					Price:      price.Price.Cents(),
					SampleDate: time.Now(),
				}

				condition := gendb.ProductCondition(price.Condition)
				if condition.Valid() {
					bookPrice.Condition = &condition
				} else {
					e.logger.Warn("ignoring unknown product condition", "condition", price.Condition)
				}

				metadata.Pricing.CurrentPrices = append(metadata.Pricing.CurrentPrices, bookPrice)
			}
		}
	}

	return &metadata, nil
}
