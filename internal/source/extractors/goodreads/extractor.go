// SPDX-FileCopyrightText: 2026 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package goodreads

import (
	"context"
	"log/slog"
	"strconv"
	"time"

	"go.pagina394.com/librario/internal/book"
	"go.pagina394.com/librario/internal/database/gendb"
	"go.pagina394.com/librario/internal/identifier"
	"go.pagina394.com/librario/internal/source"
)

// Extractor implements the source.Extractor interface to fetch book data from
// Goodreads and convert it to a book.Metadata object.
type Extractor struct {
	logger *slog.Logger
	client *Client
}

// Compile-time check to ensure Extractor implements the source.Extractor
// interface.
var _ source.Extractor = (*Extractor)(nil)

// NewExtractor returns a new Extractor instance.
func NewExtractor(logger *slog.Logger, client *Client) *Extractor {
	return &Extractor{
		logger: logger,
		client: client,
	}
}

// Name returns the name of this extractor.
func (*Extractor) Name() string {
	return "Goodreads"
}

// Priority returns the priority for this extractor.
func (*Extractor) Priority() int {
	return 3
}

// Ping performs a health check against the Goodreads website.
//
// This is a no-op for the Goodreads extractor right now, as we don't want to
// get blocked by their operators.
func (*Extractor) Ping(_ context.Context) error {
	return nil
}

// GetBook fetches book information from Goodreads and converts it to a
// book.Metadata object.
func (e *Extractor) GetBook(ctx context.Context, isbn identifier.ISBN) (*book.Metadata, error) {
	bookData, err := e.client.getBook(ctx, isbn.String())
	if err != nil {
		return nil, err
	}

	metadata := book.Metadata{}

	metadata.Identifiers.ISBN = isbn

	metadata.Title.Main = bookData.Title

	metadata.Description.Full = bookData.Description

	metadata.Publication.Cover = bookData.ImageURL
	metadata.Publication.Publisher.Name = bookData.Details.Publisher
	metadata.Publication.Pages = bookData.Details.NumPages
	metadata.Publication.Language = bookData.Details.Language.Name

	mediaType := gendb.MediaType(bookData.Details.Format)
	if mediaType.Valid() {
		metadata.Publication.MediaType = &mediaType
	} else {
		e.logger.Warn("ignoring unknown media type", "format", bookData.Details.Format)
	}

	if bookData.Details.PublicationTime > 0 {
		pubTime := time.UnixMilli(bookData.Details.PublicationTime)
		metadata.Publication.Date = pubTime.Format(time.DateOnly)
	}

	if len(bookData.Contributors) > 0 {
		metadata.Contributors = make([]book.Contributor, 0, len(bookData.Contributors))

		for _, contributor := range bookData.Contributors {
			cr := gendb.ContributorRole(contributor.Role)
			if cr.Valid() {
				metadata.Contributors = append(metadata.Contributors, book.Contributor{
					Name: contributor.Name,
					Role: cr,
				})
			} else {
				e.logger.Warn("ignoring unknown contributor role",
					"role", contributor.Role,
					"name", contributor.Name)
			}
		}
	}

	if len(bookData.Series) > 0 {
		metadata.Series = make([]book.Series, 0, len(bookData.Series))

		for _, entry := range bookData.Series {
			position, parseErr := strconv.ParseFloat(entry.Position, 64)
			if parseErr != nil {
				position = 0
			}

			metadata.Series = append(metadata.Series, book.Series{
				Name:     entry.Title,
				Position: position,
			})
		}
	}

	if len(bookData.Genres) > 0 {
		metadata.Subjects.Genres = make([]book.Tag, 0, len(bookData.Genres))

		for _, genre := range bookData.Genres {
			normalized := book.NormalizeTag(genre)

			if !book.ShouldSkipTag(normalized) {
				metadata.Subjects.Genres = append(metadata.Subjects.Genres, book.Tag{
					Name: normalized,
				})
			}
		}
	}

	if bookData.WebURL != "" {
		metadata.Links = append(metadata.Links, book.Link{
			Name: book.LinkNameGoodreads,
			URL:  bookData.WebURL,
		})
	}

	metadata.Reviews.Rating = bookData.Stats.AverageRating
	metadata.Reviews.RatingsCount = bookData.Stats.RatingsCount
	metadata.Reviews.Count = bookData.Stats.TextReviewsCount

	return &metadata, nil
}
