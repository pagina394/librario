// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package googlebooks

import (
	"context"
	"log/slog"

	"go.pagina394.com/librario/internal/book"
	"go.pagina394.com/librario/internal/database/gendb"
	"go.pagina394.com/librario/internal/identifier"
	"go.pagina394.com/librario/internal/source"
)

// Extractor implements the source.Extractor interface to fetch book data from
// the Google Books API and convert it to a book.Metadata object.
type Extractor struct {
	logger *slog.Logger
	client *Client
}

// Compile-time check to ensure Extractor implements the source.Extractor
// interface.
var _ source.Extractor = (*Extractor)(nil)

// NewExtractor returns a new Extractor instance.
func NewExtractor(logger *slog.Logger, googleBooksClient *Client) *Extractor {
	return &Extractor{
		logger: logger,
		client: googleBooksClient,
	}
}

// Name returns the name of this extractor.
func (*Extractor) Name() string {
	return "Google Books"
}

// Priority returns the priority for this extractor, which should be the lowest
// of all extractors.
func (*Extractor) Priority() int {
	return 2
}

// Ping performs a health check against the Google Books API.
func (e *Extractor) Ping(ctx context.Context) error {
	return e.client.ping(ctx)
}

// GetBook fetches book information from the Google Books API and converts it to
// a book.Metadata object.
func (e *Extractor) GetBook(ctx context.Context, isbn identifier.ISBN) (*book.Metadata, error) {
	bookData, err := e.client.getBook(ctx, isbn.String())
	if err != nil {
		return nil, err
	}

	metadata := book.Metadata{}
	metadata.Identifiers.ISBN = isbn
	metadata.Title.Main = bookData.VolumeInfo.Title
	metadata.Title.Subtitle = bookData.VolumeInfo.Subtitle

	if len(bookData.VolumeInfo.Authors) > 0 {
		metadata.Contributors = append(metadata.Contributors, book.Contributor{
			Name: bookData.VolumeInfo.Authors[0],
			Role: "Author",
		})
	}

	metadata.Publication.Publisher.Name = bookData.VolumeInfo.Publisher
	metadata.Publication.Date = bookData.VolumeInfo.PublishedDate
	metadata.Publication.Pages = bookData.VolumeInfo.PageCount
	metadata.Publication.Language = bookData.VolumeInfo.Language

	mediaType := gendb.MediaType(bookData.VolumeInfo.PrintType)
	if mediaType.Valid() {
		metadata.Publication.MediaType = &mediaType
	} else {
		e.logger.Warn("ignoring unknown media type", "type", bookData.VolumeInfo.PrintType)
	}

	isMature := false

	switch bookData.VolumeInfo.MaturityRating {
	case "MATURE":
		isMature = true
		metadata.Publication.IsMature = &isMature
	case "NOT_MATURE":
		metadata.Publication.IsMature = &isMature
	default:
		e.logger.Warn("ignoring unknown maturity rating", "rating", metadata.Publication.IsMature)
	}

	metadata.Description.Short = bookData.SearchInfo.TextSnippet
	metadata.Description.Full = bookData.VolumeInfo.Description

	if len(bookData.VolumeInfo.Categories) > 0 {
		for _, category := range bookData.VolumeInfo.Categories {
			if category != "" {
				metadata.Subjects.Genres = append(metadata.Subjects.Genres, book.Tag{
					Name: book.NormalizeTag(category),
				})
			}
		}
	}

	return &metadata, nil
}
