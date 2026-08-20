// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package hardcover

import (
	"context"
	"fmt"
	"log/slog"

	"go.pagina394.com/librario/internal/book"
	"go.pagina394.com/librario/internal/database/gendb"
	"go.pagina394.com/librario/internal/identifier"
	"go.pagina394.com/librario/internal/source"
	"go.pagina394.com/librario/internal/source/extractors/hardcover/gengraphql"
)

// Extractor implements the source.Extractor interface to fetch book data from
// the Hardcover.app API and convert it to a book.Metadata object.
type Extractor struct {
	logger *slog.Logger
	client *Client
}

// Compile-time check to ensure Extractor implements the source.Extractor
// interface.
var _ source.Extractor = (*Extractor)(nil)

// NewExtractor returns a new Extractor instance.
func NewExtractor(logger *slog.Logger, hardcoverClient *Client) *Extractor {
	return &Extractor{
		logger: logger,
		client: hardcoverClient,
	}
}

// Name returns the name of this extractor.
func (*Extractor) Name() string {
	return "Hardcover"
}

// Priority returns the priority for this extractor, which should be the highest
// of all extractors.
func (*Extractor) Priority() int {
	return 0
}

// Ping performs a health check against the Hardcover.app API.
//
// This is a no-op for the Hardcover.app extractor right now, as the API client
// doesn't return HTTP status codes.
func (*Extractor) Ping(_ context.Context) error {
	return nil
}

// GetBook fetches book information from the Hardcover.app API and converts it
// to a book.Metadata object.
func (e *Extractor) GetBook(ctx context.Context, isbn identifier.ISBN) (*book.Metadata, error) {
	if err := e.client.Wait(ctx); err != nil {
		return nil, err
	}

	bookData, err := gengraphql.GetEditionByISBN(ctx, e.client.graphqlClient, isbn.String())
	if err != nil {
		return nil, fmt.Errorf("%w (%s): %w", source.ErrFetchDataFailed, e.Name(), err)
	}

	editions := bookData.GetEditions()
	if len(editions) == 0 {
		return nil, fmt.Errorf("%w %q", source.ErrBookNotFound, isbn.String())
	}

	var (
		edition  = editions[0]
		metadata = book.Metadata{
			Edition: edition.Edition_information,
			Identifiers: book.Identifiers{
				ISBN: isbn,
			},
			Title: book.Title{
				Main:     edition.Title,
				Subtitle: edition.Subtitle,
			},
			Publication: book.Publication{
				Publisher: book.Publisher{
					Name: edition.Publisher.Name,
				},
				Date:     edition.Release_date,
				Pages:    edition.Pages,
				Language: edition.Language.Code2,
				Cover:    edition.Image.Url,
			},
			Reviews: book.Reviews{
				Count:        edition.Book.Reviews_count,
				Rating:       edition.Book.Rating,
				RatingsCount: edition.Book.Ratings_count,
			},
		}
	)

	mediaType := gendb.MediaType(edition.Edition_format)
	if mediaType.Valid() {
		metadata.Publication.MediaType = &mediaType
	} else {
		e.logger.Warn("ignoring unknown media type",
			"format", edition.Edition_format)
	}

	metadata.Series = make([]book.Series, 0, len(edition.Book.Book_series))
	for _, series := range edition.Book.Book_series {
		metadata.Series = append(metadata.Series, book.Series{
			Position:  series.Position,
			Completed: series.Series.Is_completed,
			Name:      series.Series.Name,
		})
	}

	metadata.Contributors = make([]book.Contributor, 0, len(edition.Contributions))
	for _, contribution := range edition.Contributions {
		role := contribution.Contribution

		if role == "" {
			role = "Author"
		}

		cr := gendb.ContributorRole(role)
		if cr.Valid() {
			contributor := book.Contributor{
				Name: contribution.Author.Name,
				Role: cr,
			}

			metadata.Contributors = append(metadata.Contributors, contributor)
		} else {
			e.logger.Warn("ignoring unknown contributor role",
				"role", role,
				"name", contribution.Author.Name)
		}
	}

	metadata.Links = make([]book.Link, 0, 2)

	hardcoverURI, err := book.HardcoverURL(edition.Book.Slug)
	if err == nil {
		metadata.Links = append(metadata.Links, book.Link{
			Name: book.LinkNameHardcover,
			URL:  hardcoverURI,
		})
	}

	var author string

	if len(metadata.Contributors) > 0 {
		for _, contributor := range metadata.Contributors {
			if contributor.Role == "Author" {
				author = contributor.Name

				break
			}
		}
	}

	annasArchiveURL, err := book.AnnasArchiveURL(metadata.Identifiers, metadata.Publication.Publisher.Name, author, metadata.Title.Main, metadata.Publication.Language)
	if err == nil {
		metadata.Links = append(metadata.Links, book.Link{
			Name: book.LinkNameAnnasArchive,
			URL:  annasArchiveURL,
		})
	}

	var genres, moods, contentWarnings []book.Tag

	for _, tagging := range edition.Book.Taggings {
		tag := tagging.Tag

		if book.ShouldSkipTag(tag.Tag) {
			continue
		}

		switch tag.Tag_category.Category {
		case "Genre":
			genres = append(genres, book.Tag{
				Name: book.NormalizeTag(tag.Tag),
			})
		case "Mood":
			moods = append(moods, book.Tag{
				Name: book.NormalizeTag(tag.Tag),
			})
		case "Content Warning":
			contentWarnings = append(contentWarnings, book.Tag{
				Name: book.NormalizeTag(tag.Tag),
			})
		}
	}

	metadata.Subjects = book.Subjects{
		Genres:          genres,
		Moods:           moods,
		ContentWarnings: contentWarnings,
	}

	return &metadata, nil
}
