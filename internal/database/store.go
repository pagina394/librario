// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package database

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"go.cipher.host/x/xerrors"
	"go.pagina394.com/librario/internal/book"
	"go.pagina394.com/librario/internal/database/gendb"
	"go.pagina394.com/librario/internal/isbn"
)

const (
	SubjectCategoryTypeGenre          = "genre"
	SubjectCategoryTypeMood           = "mood"
	SubjectCategoryTypeContentWarning = "content_warning"
)

const (
	PriceConditionNew         = "new"
	PriceConditionUsed        = "used"
	PriceConditionRefurbished = "refurbished"
)

const (
	// ErrInvalidISBNLength is returned when an ISBN has an invalid length.
	ErrInvalidISBNLength xerrors.Error = "invalid ISBN length (expected 10 or 13)"

	// ErrContributorNotFound is returned when a contributor is not found in the ID map.
	ErrContributorNotFound xerrors.Error = "internal inconsistency: contributor not found in idMap"

	// ErrSeriesNotFound is returned when a series is not found in the ID map.
	ErrSeriesNotFound xerrors.Error = "internal inconsistency: series not found in idMap"
)

var ErrBookNotFound = errors.New("book not found")

// Store defines the interface for high-level database operations.
type Store interface {
	// GetBookByISBN retrieves a book by its ISBN.
	GetBookByISBN(ctx context.Context, identifier string) (*book.Metadata, error)

	// UpsertBook takes a book.Metadata object and persists it to the database.
	UpsertBook(ctx context.Context, meta *book.Metadata) (*book.Metadata, error)
}

// bookStore implements the Store interface.
type bookStore struct {
	db     *DB
	logger *slog.Logger
}

// newBookStore creates a new bookStore instance.
func newBookStore(db *DB, logger *slog.Logger) *bookStore {
	return &bookStore{
		db:     db,
		logger: logger.With(slog.String("component", "bookStore")),
	}
}

// GetBookByISBN retrieves a complete book.Metadata object by ISBN.
func (s *bookStore) GetBookByISBN(ctx context.Context, identifier string) (*book.Metadata, error) {
	identifier = isbn.Normalize(identifier)

	var (
		dbBook gendb.Book
		err    error
	)

	switch {
	case len(identifier) == 13:
		dbBook, err = s.db.queries.GetBookByISBN13(ctx, pgtype.Text{String: identifier, Valid: true})
	case len(identifier) == 10:
		dbBook, err = s.db.queries.GetBookByISBN10(ctx, pgtype.Text{String: identifier, Valid: true})
	default:
		return nil, fmt.Errorf("%w: %d", ErrInvalidISBNLength, len(identifier))
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrBookNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("querying book by ISBN: %w", err)
	}

	return s.reconstructBookMetadata(ctx, dbBook)
}

// UpsertBook persists a complete book.Metadata object and its relations within
// a single transaction using batch operations.
func (s *bookStore) UpsertBook(ctx context.Context, meta *book.Metadata) (*book.Metadata, error) { //nolint:gocognit // this entire package needs to be refactored
	var createdBook gendb.Book

	txErr := s.db.ExecTx(ctx, func(queries *gendb.Queries) error {
		bookID, err := s.resolveBookID(ctx, queries, meta)
		if err != nil {
			return fmt.Errorf("resolving book ID: %w", err)
		}

		meta.ID = bookID.String()

		// Process all entities in batch operations.
		publisherID, err := s.batchGetOrCreatePublisher(ctx, queries, meta.Publication.Publisher.Name)
		if err != nil {
			return fmt.Errorf("upserting publisher: %w", err)
		}

		contributorMap, err := s.batchGetOrCreateContributors(ctx, queries, meta.Contributors)
		if err != nil {
			return fmt.Errorf("upserting contributors: %w", err)
		}

		seriesMap, err := s.batchGetOrCreateSeries(ctx, queries, meta.Series)
		if err != nil {
			return fmt.Errorf("upserting series: %w", err)
		}

		subjectMap, err := s.batchGetOrCreateSubjects(ctx, queries, &meta.Subjects)
		if err != nil {
			return fmt.Errorf("upserting subjects: %w", err)
		}

		var pubDate time.Time

		if meta.Publication.Date != "" {
			pubDate, err = time.Parse(time.DateOnly, meta.Publication.Date)
			if err != nil {
				return fmt.Errorf("parsing publication date: %w", err)
			}
		}

		bookParams := gendb.UpsertBookParams{
			ID:                 pgtype.UUID{Bytes: bookID, Valid: true},
			Isbn13:             pgtype.Text{String: meta.Identifiers.ISBN13, Valid: meta.Identifiers.ISBN13 != ""},
			Isbn10:             pgtype.Text{String: meta.Identifiers.ISBN10, Valid: meta.Identifiers.ISBN10 != ""},
			Title:              meta.Title.Main,
			Subtitle:           pgtype.Text{String: meta.Title.Subtitle, Valid: meta.Title.Subtitle != ""},
			PublisherID:        publisherID,
			PublicationDate:    pgtype.Date{Time: pubDate, Valid: !pubDate.IsZero()},
			Edition:            pgtype.Text{String: meta.Publication.Edition, Valid: meta.Publication.Edition != ""},
			Format:             pgtype.Text{String: meta.Publication.Format, Valid: meta.Publication.Format != ""},
			PrintType:          pgtype.Text{String: meta.Publication.PrintType, Valid: meta.Publication.PrintType != ""},
			Pages:              pgtype.Int8{Int64: int64(meta.Publication.Pages), Valid: meta.Publication.Pages > 0},
			Language:           pgtype.Text{String: meta.Publication.Language, Valid: meta.Publication.Language != ""},
			MaturityRating:     pgtype.Text{String: meta.Publication.MaturityRating, Valid: meta.Publication.MaturityRating != ""},
			CoverUrl:           pgtype.Text{String: meta.Publication.Cover, Valid: meta.Publication.Cover != ""},
			DescriptionShort:   pgtype.Text{String: meta.Description.Short, Valid: meta.Description.Short != ""},
			DescriptionFull:    pgtype.Text{String: meta.Description.Full, Valid: meta.Description.Full != ""},
			DescriptionExcerpt: pgtype.Text{String: meta.Description.Excerpt, Valid: meta.Description.Excerpt != ""},
			ReviewCount:        pgtype.Int8{Int64: int64(meta.Reviews.Count), Valid: true},
			RatingsCount:       pgtype.Int8{Int64: int64(meta.Reviews.RatingsCount), Valid: true},
			MsrpCents:          pgtype.Int8{Int64: int64(meta.Pricing.MSRP), Valid: meta.Pricing.MSRP > 0},
			Currency:           pgtype.Text{String: meta.Pricing.Currency, Valid: meta.Pricing.Currency != ""},
		}

		if err = bookParams.Rating.Scan(fmt.Sprintf("%f", meta.Reviews.Rating)); err != nil {
			s.logger.Warn(
				"failed to scan rating, proceeding with nil",
				"rating",
				meta.Reviews.Rating,
				"error",
				err,
			)
		}

		createdBook, err = queries.UpsertBook(ctx, bookParams)
		if err != nil {
			return fmt.Errorf("upserting book: %w", err)
		}

		// Use batch operations for all relationships.
		if err = s.batchLinkContributors(ctx, queries, bookID, meta.Contributors, contributorMap); err != nil {
			return fmt.Errorf("linking contributors: %w", err)
		}

		if err = s.batchLinkSeries(ctx, queries, bookID, meta.Series, seriesMap); err != nil {
			return fmt.Errorf("linking series: %w", err)
		}

		if err = s.batchLinkSubjects(ctx, queries, bookID, subjectMap); err != nil {
			return fmt.Errorf("linking subjects: %w", err)
		}

		if err = s.batchAddVendorPrices(ctx, queries, bookID, meta.Pricing.CurrentPrices); err != nil {
			return fmt.Errorf("adding vendor prices: %w", err)
		}

		if err = queries.DeleteBookLinks(ctx, pgtype.UUID{Bytes: bookID, Valid: true}); err != nil {
			return fmt.Errorf("deleting old book links: %w", err)
		}

		if err = s.batchAddBookLinks(ctx, queries, bookID, meta.Links); err != nil {
			return fmt.Errorf("adding book links: %w", err)
		}

		return nil
	})
	if txErr != nil {
		return nil, txErr
	}

	meta.CreatedAt = createdBook.CreatedAt.Time
	meta.UpdatedAt = createdBook.UpdatedAt.Time

	return meta, nil
}

func (*bookStore) batchGetOrCreatePublisher(
	ctx context.Context,
	queries *gendb.Queries,
	name string,
) (uuid.UUID, error) {
	if name == "" {
		return uuid.Nil, nil
	}

	id, err := queries.GetOrCreatePublisherByName(ctx, name)
	if err != nil {
		return uuid.Nil, fmt.Errorf("getting or creating publisher %q: %w", name, err)
	}

	return id.Bytes, nil
}

func (*bookStore) batchGetOrCreateContributors(
	ctx context.Context,
	queries *gendb.Queries,
	contribs []book.Contributor,
) (map[string]uuid.UUID, error) {
	if len(contribs) == 0 {
		return make(map[string]uuid.UUID), nil
	}

	names := make([]string, 0, len(contribs))
	seen := make(map[string]bool)

	for _, c := range contribs {
		if c.Name != "" && !seen[c.Name] {
			names = append(names, c.Name)
			seen[c.Name] = true
		}
	}

	if len(names) == 0 {
		return make(map[string]uuid.UUID), nil
	}

	rows, err := queries.GetOrCreateContributorsByNames(ctx, names)
	if err != nil {
		return nil, fmt.Errorf("batch creating contributors: %w", err)
	}

	idMap := make(map[string]uuid.UUID, len(rows))
	for _, row := range rows {
		idMap[row.Name] = row.ID.Bytes
	}

	return idMap, nil
}

func (*bookStore) batchLinkContributors(
	ctx context.Context,
	queries *gendb.Queries,
	bookID uuid.UUID,
	contribs []book.Contributor,
	idMap map[string]uuid.UUID,
) error {
	if len(contribs) == 0 {
		return nil
	}

	contributorIDs := make([]pgtype.UUID, 0, len(contribs))
	roles := make([]string, 0, len(contribs))
	displayOrders := make([]int64, 0, len(contribs))

	for i, c := range contribs {
		if c.Name == "" {
			continue
		}

		contributorID, ok := idMap[c.Name]
		if !ok {
			return fmt.Errorf("%w: %q", ErrContributorNotFound, c.Name)
		}

		contributorIDs = append(contributorIDs, pgtype.UUID{Bytes: contributorID, Valid: true})
		roles = append(roles, c.Role)
		displayOrders = append(displayOrders, int64(i))
	}

	if len(contributorIDs) == 0 {
		return nil
	}

	if err := queries.AddBookContributorsBatch(ctx, gendb.AddBookContributorsBatchParams{
		Column1: pgtype.UUID{Bytes: bookID, Valid: true},
		Column2: contributorIDs,
		Column3: roles,
		Column4: displayOrders,
	}); err != nil {
		return fmt.Errorf("batch linking contributors: %w", err)
	}

	return nil
}

func (*bookStore) batchGetOrCreateSeries(
	ctx context.Context,
	queries *gendb.Queries,
	seriesList []book.Series,
) (map[string]uuid.UUID, error) {
	if len(seriesList) == 0 {
		return make(map[string]uuid.UUID), nil
	}

	names := make([]string, 0, len(seriesList))
	completes := make([]bool, 0, len(seriesList))

	for _, series := range seriesList {
		if series.Name != "" {
			names = append(names, series.Name)
			completes = append(completes, series.Completed)
		}
	}

	if len(names) == 0 {
		return make(map[string]uuid.UUID), nil
	}

	rows, err := queries.GetOrCreateSeriesBatch(ctx, gendb.GetOrCreateSeriesBatchParams{
		Column1: names,
		Column2: completes,
	})
	if err != nil {
		return nil, fmt.Errorf("batch creating series: %w", err)
	}

	idMap := make(map[string]uuid.UUID, len(rows))
	for _, row := range rows {
		idMap[row.Name] = row.ID.Bytes
	}

	return idMap, nil
}

func (*bookStore) batchLinkSeries(
	ctx context.Context,
	queries *gendb.Queries,
	bookID uuid.UUID,
	seriesList []book.Series,
	idMap map[string]uuid.UUID,
) error {
	if len(seriesList) == 0 {
		return nil
	}

	seriesIDs := make([]pgtype.UUID, 0, len(seriesList))
	positions := make([]float64, 0, len(seriesList))

	for _, series := range seriesList {
		if series.Name == "" {
			continue
		}

		seriesID, ok := idMap[series.Name]
		if !ok {
			return fmt.Errorf("%w: %q", ErrSeriesNotFound, series.Name)
		}

		seriesIDs = append(seriesIDs, pgtype.UUID{Bytes: seriesID, Valid: true})
		positions = append(positions, series.Position)
	}

	if len(seriesIDs) == 0 {
		return nil
	}

	if err := queries.AddBookSeriesBatch(ctx, gendb.AddBookSeriesBatchParams{
		Column1: pgtype.UUID{Bytes: bookID, Valid: true},
		Column2: seriesIDs,
		Column3: positions,
	}); err != nil {
		return fmt.Errorf("batch linking series: %w", err)
	}

	return nil
}

func (*bookStore) batchGetOrCreateSubjects(
	ctx context.Context,
	queries *gendb.Queries,
	subjects *book.Subjects,
) (map[string]uuid.UUID, error) {
	var (
		names []string
		types []string
	)

	for _, tag := range subjects.Genres {
		if tag.Name != "" {
			names = append(names, tag.Name)
			types = append(types, SubjectCategoryTypeGenre)
		}
	}

	for _, tag := range subjects.Moods {
		if tag.Name != "" {
			names = append(names, tag.Name)
			types = append(types, SubjectCategoryTypeMood)
		}
	}

	for _, tag := range subjects.ContentWarnings {
		if tag.Name != "" {
			names = append(names, tag.Name)
			types = append(types, SubjectCategoryTypeContentWarning)
		}
	}

	if len(names) == 0 {
		return make(map[string]uuid.UUID), nil
	}

	rows, err := queries.GetOrCreateSubjectCategoriesBatch(ctx, gendb.GetOrCreateSubjectCategoriesBatchParams{
		Column1: names,
		Column2: types,
	})
	if err != nil {
		return nil, fmt.Errorf("batch creating subject categories: %w", err)
	}

	idMap := make(map[string]uuid.UUID, len(rows))
	for _, row := range rows {
		key := fmt.Sprintf("%s:%s", row.CategoryType, row.Name)
		idMap[key] = row.ID.Bytes
	}

	return idMap, nil
}

func (*bookStore) batchLinkSubjects(
	ctx context.Context,
	queries *gendb.Queries,
	bookID uuid.UUID,
	subjectIDMap map[string]uuid.UUID,
) error {
	if len(subjectIDMap) == 0 {
		return nil
	}

	subjectIDs := make([]pgtype.UUID, 0, len(subjectIDMap))
	for _, subjectID := range subjectIDMap {
		subjectIDs = append(subjectIDs, pgtype.UUID{Bytes: subjectID, Valid: true})
	}

	if err := queries.AddBookSubjectsBatch(ctx, gendb.AddBookSubjectsBatchParams{
		Column1: pgtype.UUID{Bytes: bookID, Valid: true},
		Column2: subjectIDs,
	}); err != nil {
		return fmt.Errorf("batch linking subjects: %w", err)
	}

	return nil
}

func (*bookStore) batchAddVendorPrices(
	ctx context.Context,
	queries *gendb.Queries,
	bookID uuid.UUID,
	prices []book.Price,
) error {
	if len(prices) == 0 {
		return nil
	}

	vendorNames := make([]string, 0, len(prices))
	priceCents := make([]int64, 0, len(prices))
	conditions := make([]string, 0, len(prices))
	urls := make([]string, 0, len(prices))
	lastChecked := make([]time.Time, 0, len(prices))
	isCurrent := make([]bool, 0, len(prices))

	for _, p := range prices {
		vendorNames = append(vendorNames, p.Vendor)
		priceCents = append(priceCents, int64(p.Price))
		conditions = append(conditions, p.Condition)
		urls = append(urls, p.URL)
		lastChecked = append(lastChecked, p.LastChecked)
		isCurrent = append(isCurrent, true)
	}

	if err := queries.AddVendorPricesBatch(ctx, gendb.AddVendorPricesBatchParams{
		Column1: pgtype.UUID{Bytes: bookID, Valid: true},
		Column2: vendorNames,
		Column3: priceCents,
		Column4: conditions,
		Column5: urls,
		Column6: lastChecked,
		Column7: isCurrent,
	}); err != nil {
		return fmt.Errorf("batch adding vendor prices: %w", err)
	}

	return nil
}

func (*bookStore) batchAddBookLinks(
	ctx context.Context,
	queries *gendb.Queries,
	bookID uuid.UUID,
	links []book.Link,
) error {
	if len(links) == 0 {
		return nil
	}

	names := make([]string, 0, len(links))
	urls := make([]string, 0, len(links))
	displayOrders := make([]int64, 0, len(links))

	for i, link := range links {
		if link.Name == "" || link.URL == "" {
			continue
		}

		names = append(names, link.Name)
		urls = append(urls, link.URL)
		displayOrders = append(displayOrders, int64(i))
	}

	if len(names) == 0 {
		return nil
	}

	if err := queries.AddBookLinksBatch(ctx, gendb.AddBookLinksBatchParams{
		Column1: pgtype.UUID{Bytes: bookID, Valid: true},
		Column2: names,
		Column3: urls,
		Column4: displayOrders,
	}); err != nil {
		return fmt.Errorf("batch adding book links: %w", err)
	}

	return nil
}

func (*bookStore) resolveBookID(ctx context.Context, queries *gendb.Queries, meta *book.Metadata) (uuid.UUID, error) {
	if meta.Identifiers.ISBN13 != "" {
		dbBook, err := queries.GetBookByISBN13(ctx, pgtype.Text{
			String: meta.Identifiers.ISBN13,
			Valid:  true,
		})
		if err == nil {
			return dbBook.ID.Bytes, nil
		}

		if !errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, fmt.Errorf("getting book by ISBN13: %w", err)
		}
	}

	if meta.Identifiers.ISBN10 != "" {
		dbBook, err := queries.GetBookByISBN10(ctx, pgtype.Text{
			String: meta.Identifiers.ISBN10,
			Valid:  true,
		})
		if err == nil {
			return dbBook.ID.Bytes, nil
		}

		if !errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, fmt.Errorf("getting book by ISBN10: %w", err)
		}
	}

	return uuid.Must(uuid.NewV7()), nil
}

func (s *bookStore) reconstructBookMetadata(ctx context.Context, dbBook gendb.Book) (*book.Metadata, error) { //nolint:gocognit,gocritic,maintidx // this entire package needs to be refactored
	meta := &book.Metadata{
		ID: uuid.UUID(dbBook.ID.Bytes).String(),
		Identifiers: book.Identifiers{
			ISBN13: dbBook.Isbn13.String,
			ISBN10: dbBook.Isbn10.String,
		},
		Title: book.Title{
			Main:     dbBook.Title,
			Subtitle: dbBook.Subtitle.String,
		},
		Description: book.Description{
			Short:   dbBook.DescriptionShort.String,
			Full:    dbBook.DescriptionFull.String,
			Excerpt: dbBook.DescriptionExcerpt.String,
		},
		Reviews: book.Reviews{
			Count:        int(dbBook.ReviewCount.Int64),
			RatingsCount: int(dbBook.RatingsCount.Int64),
		},
		Pricing: book.Pricing{
			Currency: dbBook.Currency.String,
			MSRP:     int(dbBook.MsrpCents.Int64),
		},
		CreatedAt: dbBook.CreatedAt.Time,
		UpdatedAt: dbBook.UpdatedAt.Time,
	}

	if dbBook.Rating.Valid {
		rating, err := dbBook.Rating.Float64Value()
		if err != nil {
			return nil, fmt.Errorf("scanning rating: %w", err)
		}

		meta.Reviews.Rating = rating.Float64
	}

	if dbBook.PublisherID != uuid.Nil {
		publisher, err := s.db.queries.GetPublisherByID(ctx, pgtype.UUID{Bytes: dbBook.PublisherID, Valid: true})
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			s.logger.Warn(
				"failed to fetch publisher",
				slog.String("book_id", meta.ID),
				slog.String("publisher_id", dbBook.PublisherID.String()),
				slog.String("error", err.Error()),
			)
		} else if err == nil {
			meta.Publication.Publisher = book.Publisher{
				Name: publisher.Name,
			}
		}
	}

	meta.Publication.Date = dbBook.PublicationDate.Time.Format(time.DateOnly)
	meta.Publication.Edition = dbBook.Edition.String
	meta.Publication.Format = dbBook.Format.String
	meta.Publication.PrintType = dbBook.PrintType.String
	meta.Publication.Pages = int(dbBook.Pages.Int64)
	meta.Publication.Language = dbBook.Language.String
	meta.Publication.MaturityRating = dbBook.MaturityRating.String
	meta.Publication.Cover = dbBook.CoverUrl.String

	type fetchResult struct {
		err          error
		contributors []book.Contributor
		series       []book.Series
		genres       []book.Tag
		moods        []book.Tag
		warnings     []book.Tag
		prices       []book.Price
		links        []book.Link
	}

	var (
		results  = make(chan fetchResult, 7)
		bookUUID = pgtype.UUID{
			Bytes: dbBook.ID.Bytes,
			Valid: true,
		}
	)

	go func() {
		var result fetchResult

		rows, err := s.db.queries.GetBookContributors(ctx, bookUUID)
		if err != nil {
			result.err = fmt.Errorf("fetching contributors: %w", err)
		} else {
			result.contributors = make([]book.Contributor, 0, len(rows))

			for _, row := range rows {
				result.contributors = append(result.contributors, book.Contributor{
					Name: row.Name,
					Role: row.Role,
				})
			}
		}

		results <- result
	}()

	go func() {
		var result fetchResult

		rows, err := s.db.queries.GetBookSeries(ctx, bookUUID)
		if err != nil {
			result.err = fmt.Errorf("fetching series: %w", err)
		} else {
			result.series = make([]book.Series, 0, len(rows))

			for _, row := range rows {
				result.series = append(result.series, book.Series{
					Name:      row.Name,
					Position:  row.Position.Float64,
					Completed: row.Complete,
				})
			}
		}

		results <- result
	}()

	go func() {
		var result fetchResult

		rows, err := s.db.queries.GetBookGenres(ctx, bookUUID)
		if err != nil {
			result.err = fmt.Errorf("fetching genres: %w", err)
		} else {
			result.genres = make([]book.Tag, 0, len(rows))

			for _, row := range rows {
				result.genres = append(result.genres, book.Tag{
					Name: row.Name,
				})
			}
		}

		results <- result
	}()

	go func() {
		var result fetchResult

		rows, err := s.db.queries.GetBookMoods(ctx, bookUUID)
		if err != nil {
			result.err = fmt.Errorf("fetching moods: %w", err)
		} else {
			result.moods = make([]book.Tag, 0, len(rows))

			for _, row := range rows {
				result.moods = append(result.moods, book.Tag{
					Name: row.Name,
				})
			}
		}

		results <- result
	}()

	go func() {
		var result fetchResult

		rows, err := s.db.queries.GetBookContentWarnings(ctx, bookUUID)
		if err != nil {
			result.err = fmt.Errorf("fetching content warnings: %w", err)
		} else {
			result.warnings = make([]book.Tag, 0, len(rows))

			for _, row := range rows {
				result.warnings = append(result.warnings, book.Tag{
					Name: row.Name,
				})
			}
		}

		results <- result
	}()

	go func() {
		var result fetchResult

		rows, err := s.db.queries.GetBookCurrentPrices(ctx, bookUUID)
		if err != nil {
			result.err = fmt.Errorf("fetching prices: %w", err)
		} else {
			result.prices = make([]book.Price, 0, len(rows))

			for _, row := range rows {
				result.prices = append(result.prices, book.Price{
					Vendor:      row.VendorName,
					Price:       int(row.PriceCents),
					Condition:   row.Condition.String,
					URL:         row.Url.String,
					LastChecked: row.LastChecked,
				})
			}
		}

		results <- result
	}()

	go func() {
		var result fetchResult

		rows, err := s.db.queries.GetBookLinks(ctx, bookUUID)
		if err != nil {
			result.err = fmt.Errorf("fetching links: %w", err)
		} else {
			result.links = make([]book.Link, 0, len(rows))

			for _, row := range rows {
				result.links = append(result.links, book.Link{
					Name: row.Name,
					URL:  row.Url,
				})
			}
		}

		results <- result
	}()

	for range 7 {
		result := <-results
		if result.err != nil {
			// Partial data is better than no data.
			s.logger.Warn(
				"error fetching related data",
				slog.String("book_id", meta.ID),
				slog.String("error", result.err.Error()),
			)

			continue
		}

		if result.contributors != nil {
			meta.Contributors = result.contributors
		}

		if result.series != nil {
			meta.Series = result.series
		}

		if result.genres != nil {
			meta.Subjects.Genres = result.genres
		}

		if result.moods != nil {
			meta.Subjects.Moods = result.moods
		}

		if result.warnings != nil {
			meta.Subjects.ContentWarnings = result.warnings
		}

		if result.prices != nil {
			meta.Pricing.CurrentPrices = result.prices
		}

		if result.links != nil {
			meta.Links = result.links
		}
	}

	return meta, nil
}
