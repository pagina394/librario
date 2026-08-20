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
	"go.pagina394.com/librario/internal/identifier"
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

	// ErrVendorNotFound is returned when a vendor is not found in the ID map.
	ErrVendorNotFound xerrors.Error = "internal inconsistency: vendor not found in idMap"

	// ErrSeriesNotFound is returned when a series is not found in the ID map.
	ErrSeriesNotFound xerrors.Error = "internal inconsistency: series not found in idMap"
)

var ErrBookNotFound = errors.New("book not found")

// Store defines the interface for high-level database operations.
type Store interface {
	// GetBookByISBN retrieves a book by its ISBN.
	GetBookByISBN(ctx context.Context, isbn identifier.ISBN) (*book.Metadata, error)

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
func (s *bookStore) GetBookByISBN(ctx context.Context, isbn identifier.ISBN) (*book.Metadata, error) {
	dbBook, err := s.db.queries.GetEditionByISBN(ctx, isbn)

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
	var createdEdition gendb.Edition

	txErr := s.db.ExecTx(ctx, func(queries *gendb.Queries) error {
		bookIDs, err := s.resolveBookID(ctx, queries, meta)
		if err != nil {
			return fmt.Errorf("resolving book ID: %w", err)
		}

		meta.ID = bookIDs.EditionID
		meta.BookID = bookIDs.BookID

		// Process all entities in batch operations.
		publisherID, err := s.batchGetOrCreatePublisher(ctx, queries, meta.Publication.Publisher.Name)
		if err != nil {
			return fmt.Errorf("upserting publisher: %w", err)
		}

		contributorMap, err := s.batchGetOrCreateContributors(ctx, queries, meta.Contributors)
		if err != nil {
			return fmt.Errorf("upserting contributors: %w", err)
		}

		vendorMap, err := s.batchGetOrCreateVendors(ctx, queries, meta.Pricing.CurrentPrices)
		if err != nil {
			return fmt.Errorf("upserting vendors: %w", err)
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

		mediaType := gendb.NullMediaType{}
		if meta.Publication.MediaType != nil {
			mediaType.Valid = true
			mediaType.MediaType = *meta.Publication.MediaType
		}

		isMature := pgtype.Bool{}
		if meta.Publication.IsMature != nil {
			isMature.Valid = true
			isMature.Bool = *meta.Publication.IsMature
		}

		isTranslation := pgtype.Bool{}
		if meta.Publication.IsTranslation != nil {
			isTranslation.Valid = true
			isTranslation.Bool = *meta.Publication.IsTranslation
		}

		bookParams := gendb.UpsertEditionParams{
			EditionID:                meta.ID,
			BookID:                   meta.BookID,
			EditionName:              pgtype.Text{String: meta.Edition, Valid: meta.Edition != ""},
			PublisherID:              publisherID,
			Title:                    meta.Title.Main,
			Subtitle:                 pgtype.Text{String: meta.Title.Subtitle, Valid: meta.Title.Subtitle != ""},
			PublicationDate:          pgtype.Date{Time: pubDate, Valid: !pubDate.IsZero()},
			PublicationDatePrecision: gendb.NullDatePrecision{Valid: !pubDate.IsZero(), DatePrecision: gendb.DatePrecisionY}, // TODO howto determin precision
			MediaType:                mediaType,
			Isbn:                     meta.Identifiers.ISBN,
			// TODO Asin: ,
			// TODO Oclc: ,
			DescriptionShort:   pgtype.Text{String: meta.Description.Short, Valid: meta.Description.Short != ""},
			DescriptionFull:    pgtype.Text{String: meta.Description.Full, Valid: meta.Description.Full != ""},
			DescriptionExcerpt: pgtype.Text{String: meta.Description.Excerpt, Valid: meta.Description.Excerpt != ""},
			PageCount:          pgtype.Int8{Int64: int64(meta.Publication.Pages), Valid: meta.Publication.Pages > 0},
			Lang:               pgtype.Text{String: meta.Publication.Language, Valid: meta.Publication.Language != ""},
			IsTranslation:      isTranslation,
			// TODO Country: ,
			Msrp:          pgtype.Int8{Int64: int64(meta.Pricing.MSRP), Valid: meta.Pricing.MSRP > 0},
			MsrpCurrency:  pgtype.Text{String: meta.Pricing.Currency, Valid: meta.Pricing.Currency != ""},
			IsMature:      isMature,
			ReviewCount:   pgtype.Int8{Int64: int64(meta.Reviews.Count), Valid: meta.Reviews.Count != 0},
			RatingCount:   pgtype.Int8{Int64: int64(meta.Reviews.RatingsCount), Valid: meta.Reviews.RatingsCount != 0},
			RatingAverage: pgtype.Float4{Float32: float32(meta.Reviews.Rating), Valid: meta.Reviews.RatingsCount != 0},
		}

		if err = bookParams.RatingAverage.Scan(fmt.Sprintf("%f", meta.Reviews.Rating)); err != nil {
			s.logger.Warn(
				"failed to scan rating, proceeding with nil",
				"rating",
				meta.Reviews.Rating,
				"error",
				err,
			)
		}

		createdEdition, err = queries.UpsertEdition(ctx, bookParams)
		if err != nil {
			return fmt.Errorf("upserting book: %w", err)
		}

		// Use batch operations for all relationships.
		if err = s.batchLinkContributors(ctx, queries, meta.ID, meta.Contributors, contributorMap); err != nil {
			return fmt.Errorf("linking contributors: %w", err)
		}

		if err = s.batchLinkSeries(ctx, queries, meta.BookID, meta.Series, seriesMap); err != nil {
			return fmt.Errorf("linking series: %w", err)
		}

		if err = s.batchLinkSubjects(ctx, queries, meta.BookID, subjectMap); err != nil {
			return fmt.Errorf("linking subjects: %w", err)
		}

		if err = s.batchAddVendorPrices(ctx, queries, meta.ID, meta.BookID, vendorMap, meta.Pricing.CurrentPrices); err != nil {
			return fmt.Errorf("adding vendor prices: %w", err)
		}

		if err = queries.DeleteBookLinksByBook(ctx, meta.BookID); err != nil {
			return fmt.Errorf("deleting old book links: %w", err)
		}

		if err = s.batchAddBookLinks(ctx, queries, meta.ID, meta.BookID, meta.Links); err != nil {
			return fmt.Errorf("adding book links: %w", err)
		}

		return nil
	})
	if txErr != nil {
		return nil, txErr
	}

	meta.IngressDate = createdEdition.IngressDate

	return meta, nil
}

func (*bookStore) batchGetOrCreatePublisher(
	ctx context.Context,
	queries *gendb.Queries,
	name string,
) (uuid.NullUUID, error) {
	if name == "" {
		return uuid.NullUUID{}, nil
	}

	id, err := queries.GetOrCreatePublisherByName(ctx, name)
	if err != nil {
		return uuid.NullUUID{}, fmt.Errorf("getting or creating publisher %q: %w", name, err)
	}

	return uuid.NullUUID{Valid: true, UUID: id}, nil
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
		idMap[row.ContributorName] = row.ID
	}

	return idMap, nil
}

func (*bookStore) batchGetOrCreateVendors(
	ctx context.Context,
	queries *gendb.Queries,
	prices []book.Price,
) (map[string]uuid.UUID, error) {
	if len(prices) == 0 {
		return make(map[string]uuid.UUID), nil
	}

	names := make([]string, 0, len(prices))
	seen := make(map[string]bool)

	for _, c := range prices {
		if c.Vendor != "" && !seen[c.Vendor] {
			names = append(names, c.Vendor)
			seen[c.Vendor] = true
		}
	}

	if len(names) == 0 {
		return make(map[string]uuid.UUID), nil
	}

	rows, err := queries.GetOrCreateVendorsByNames(ctx, names)
	if err != nil {
		return nil, fmt.Errorf("batch creating vendors: %w", err)
	}

	idMap := make(map[string]uuid.UUID, len(rows))
	for _, row := range rows {
		idMap[row.VendorName] = row.ID
	}

	return idMap, nil
}

func (*bookStore) batchLinkContributors(
	ctx context.Context,
	queries *gendb.Queries,
	editionID uuid.UUID,
	contribs []book.Contributor,
	idMap map[string]uuid.UUID,
) error {
	if len(contribs) == 0 {
		return nil
	}

	contributorIDs := make([]uuid.UUID, 0, len(contribs))
	roles := make([]gendb.ContributorRole, 0, len(contribs))
	displayOrders := make([]int64, 0, len(contribs))

	for i, c := range contribs {
		if c.Name == "" {
			continue
		}

		contributorID, ok := idMap[c.Name]
		if !ok {
			return fmt.Errorf("%w: %q", ErrContributorNotFound, c.Name)
		}

		contributorIDs = append(contributorIDs, contributorID)
		roles = append(roles, c.Role)
		displayOrders = append(displayOrders, int64(i))
	}

	if len(contributorIDs) == 0 {
		return nil
	}

	if err := queries.AddEditionContributorsBatch(ctx, gendb.AddEditionContributorsBatchParams{
		EditionID:       editionID,
		ContributorID:   contributorIDs,
		ContributorRole: roles,
		OrderIndex:      displayOrders,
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

	rows, err := queries.GetOrCreateCollectionBatch(ctx, gendb.GetOrCreateCollectionBatchParams{
		CollectionName: names,
		Complete:       completes,
	})
	if err != nil {
		return nil, fmt.Errorf("batch creating series: %w", err)
	}

	idMap := make(map[string]uuid.UUID, len(rows))
	for _, row := range rows {
		idMap[row.CollectionName] = row.ID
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

	seriesIDs := make([]uuid.UUID, 0, len(seriesList))
	positions := make([]float64, 0, len(seriesList))

	for _, series := range seriesList {
		if series.Name == "" {
			continue
		}

		seriesID, ok := idMap[series.Name]
		if !ok {
			return fmt.Errorf("%w: %q", ErrSeriesNotFound, series.Name)
		}

		seriesIDs = append(seriesIDs, seriesID)
		positions = append(positions, series.Position)
	}

	if len(seriesIDs) == 0 {
		return nil
	}

	if err := queries.AddBookCollectionBatch(ctx, gendb.AddBookCollectionBatchParams{
		BookID:          bookID,
		CollectionID:    seriesIDs,
		CollectionIndex: positions,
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
		types []gendb.SubjectType
	)

	for _, tag := range subjects.Genres {
		if tag.Name != "" {
			names = append(names, tag.Name)
			types = append(types, gendb.SubjectTypeGenre)
		}
	}

	for _, tag := range subjects.Moods {
		if tag.Name != "" {
			names = append(names, tag.Name)
			types = append(types, gendb.SubjectTypeMood)
		}
	}

	for _, tag := range subjects.ContentWarnings {
		if tag.Name != "" {
			names = append(names, tag.Name)
			types = append(types, gendb.SubjectTypeContentWarning)
		}
	}

	if len(names) == 0 {
		return make(map[string]uuid.UUID), nil
	}

	rows, err := queries.GetOrCreateSubjectBatch(ctx, gendb.GetOrCreateSubjectBatchParams{
		SubjectName: names,
		SubjectType: types,
	})
	if err != nil {
		return nil, fmt.Errorf("batch creating subject categories: %w", err)
	}

	idMap := make(map[string]uuid.UUID, len(rows))
	for _, row := range rows {
		key := fmt.Sprintf("%s:%s", row.SubjectType, row.SubjectName)
		idMap[key] = row.ID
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

	subjectIDs := make([]uuid.UUID, 0, len(subjectIDMap))
	for _, subjectID := range subjectIDMap {
		subjectIDs = append(subjectIDs, subjectID)
	}

	if err := queries.AddBookSubjectsBatch(ctx, gendb.AddBookSubjectsBatchParams{
		BookID:    bookID,
		SubjectID: subjectIDs,
	}); err != nil {
		return fmt.Errorf("batch linking subjects: %w", err)
	}

	return nil
}

func (*bookStore) batchAddVendorPrices(
	ctx context.Context,
	queries *gendb.Queries,
	editionID uuid.UUID,
	bookID uuid.UUID,
	vendorIDMap map[string]uuid.UUID,
	prices []book.Price,
) error {
	if len(prices) == 0 {
		return nil
	}

	vendorIDs := make([]uuid.UUID, 0, len(prices))
	priceCents := make([]int64, 0, len(prices))
	conditions := make([]gendb.NullProductCondition, 0, len(prices))
	currencies := make([]string, 0, len(prices))
	urls := make([]string, 0, len(prices))
	lastChecked := make([]time.Time, 0, len(prices))

	for _, p := range prices {
		vendorID, ok := vendorIDMap[p.Vendor]
		if !ok {
			return fmt.Errorf("%w: %q", ErrVendorNotFound, p.Vendor)
		}

		condition := gendb.NullProductCondition{
			Valid: false,
		}
		if p.Condition != nil {
			condition.Valid = true
			condition.ProductCondition = *p.Condition
		}

		vendorIDs = append(vendorIDs, vendorID)
		priceCents = append(priceCents, int64(p.Price))
		currencies = append(currencies, p.Currency)
		conditions = append(conditions, condition)
		urls = append(urls, p.URL)
		lastChecked = append(lastChecked, p.SampleDate)
	}

	if err := queries.AddVendorPricesBatch(ctx, gendb.AddVendorPricesBatchParams{
		BookID:     bookID,
		EditionID:  editionID,
		VendorID:   vendorIDs,
		Price:      priceCents,
		Currency:   currencies,
		Condition:  conditions,
		Url:        urls,
		SampleDate: lastChecked,
	}); err != nil {
		return fmt.Errorf("batch adding vendor prices: %w", err)
	}

	return nil
}

func (*bookStore) batchAddBookLinks(
	ctx context.Context,
	queries *gendb.Queries,
	editionID uuid.UUID,
	bookID uuid.UUID,
	links []book.Link,
) error {
	if len(links) == 0 {
		return nil
	}

	names := make([]string, 0, len(links))
	urls := make([]string, 0, len(links))

	for _, link := range links {
		if link.Name == "" || link.URL == "" {
			continue
		}

		names = append(names, link.Name)
		urls = append(urls, link.URL)
	}

	if len(names) == 0 {
		return nil
	}

	if err := queries.AddBookLinksBatch(ctx, gendb.AddBookLinksBatchParams{
		BookID:    bookID,
		EditionID: editionID,
		Title:     names,
		Url:       urls,
	}); err != nil {
		return fmt.Errorf("batch adding book links: %w", err)
	}

	return nil
}

type bookIDs struct {
	EditionID uuid.UUID
	BookID    uuid.UUID
}

func (*bookStore) resolveBookID(ctx context.Context, queries *gendb.Queries, meta *book.Metadata) (bookIDs, error) {
	if meta.Identifiers.ISBN != identifier.EmptyISBN {
		dbEdition, err := queries.GetEditionByISBN(ctx, meta.Identifiers.ISBN)
		if err == nil {
			return bookIDs{
				EditionID: dbEdition.ID,
				BookID:    dbEdition.BookID,
			}, nil
		}

		if !errors.Is(err, pgx.ErrNoRows) {
			return bookIDs{}, fmt.Errorf("getting edition by ISBN: %w", err)
		}
	}

	// Not in DB yet, create a book ID for this in this transaction
	bookID, err := queries.CreateBook(ctx)
	if err != nil {
		return bookIDs{}, fmt.Errorf("creating book: %w", err)
	}

	return bookIDs{
		EditionID: uuid.Must(uuid.NewV7()),
		BookID:    bookID,
	}, nil
}

func (s *bookStore) reconstructBookMetadata(ctx context.Context, dbEdition gendb.Edition) (*book.Metadata, error) { //nolint:gocognit,gocritic,maintidx // this entire package needs to be refactored
	meta := &book.Metadata{
		ID:      dbEdition.ID,
		BookID:  dbEdition.BookID,
		Edition: dbEdition.EditionName.String,
		Identifiers: book.Identifiers{
			ISBN: dbEdition.Isbn,
		},
		Title: book.Title{
			Main:     dbEdition.Title,
			Subtitle: dbEdition.Subtitle.String,
		},
		Description: book.Description{
			Short:   dbEdition.DescriptionShort.String,
			Full:    dbEdition.DescriptionFull.String,
			Excerpt: dbEdition.DescriptionExcerpt.String,
		},
		Reviews: book.Reviews{
			Count:        int(dbEdition.ReviewCount.Int64),
			RatingsCount: int(dbEdition.RatingCount.Int64),
		},
		Pricing: book.Pricing{
			Currency: dbEdition.MsrpCurrency.String,
			MSRP:     int(dbEdition.Msrp.Int64),
		},
		IngressDate: dbEdition.IngressDate,
	}

	if dbEdition.RatingAverage.Valid {
		rating, err := dbEdition.RatingAverage.Float64Value()
		if err != nil {
			return nil, fmt.Errorf("scanning rating: %w", err)
		}

		meta.Reviews.Rating = rating.Float64
	}

	if dbEdition.PublisherID.Valid {
		publisher, err := s.db.queries.GetPublisherByID(ctx, dbEdition.PublisherID.UUID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			s.logger.Warn(
				"failed to fetch publisher",
				slog.String("book_id", meta.ID.String()),
				slog.String("publisher_id", dbEdition.PublisherID.UUID.String()),
				slog.String("error", err.Error()),
			)
		} else if err == nil {
			meta.Publication.Publisher = book.Publisher{
				Name: publisher.PublisherName,
			}
		}
	}

	if dbEdition.PublicationDate.Valid {
		meta.Publication.Date = dbEdition.PublicationDate.Time.Format(time.DateOnly)
	}

	if dbEdition.MediaType.Valid {
		meta.Publication.MediaType = &dbEdition.MediaType.MediaType
	}

	if dbEdition.PageCount.Valid {
		meta.Publication.Pages = int(dbEdition.PageCount.Int64)
	}

	if dbEdition.Lang.Valid {
		meta.Publication.Language = dbEdition.Lang.String
	}

	if dbEdition.IsTranslation.Valid {
		meta.Publication.IsTranslation = &dbEdition.IsTranslation.Bool
	}

	if dbEdition.IsMature.Valid {
		meta.Publication.IsMature = &dbEdition.IsMature.Bool
	}

	// TODO get from book
	// meta.Publication.Cover = dbE.CoverUrl.String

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

	results := make(chan fetchResult, 7)

	go func() {
		var result fetchResult

		rows, err := s.db.queries.GetEditionContributors(ctx, dbEdition.ID)
		if err != nil {
			result.err = fmt.Errorf("fetching contributors: %w", err)
		} else {
			result.contributors = make([]book.Contributor, 0, len(rows))

			for _, row := range rows {
				result.contributors = append(result.contributors, book.Contributor{
					Name: row.ContributorName,
					Role: row.ContributorRole,
				})
			}
		}

		results <- result
	}()

	go func() {
		var result fetchResult

		rows, err := s.db.queries.GetBookCollection(ctx, dbEdition.BookID)
		if err != nil {
			result.err = fmt.Errorf("fetching series: %w", err)
		} else {
			result.series = make([]book.Series, 0, len(rows))

			for _, row := range rows {
				result.series = append(result.series, book.Series{
					Name:      row.CollectionName,
					Position:  float64(row.CollectionIndex.Float64),
					Completed: row.Complete,
				})
			}
		}

		results <- result
	}()

	go func() {
		var result fetchResult

		rows, err := s.db.queries.GetBookGenres(ctx, dbEdition.BookID)
		if err != nil {
			result.err = fmt.Errorf("fetching genres: %w", err)
		} else {
			result.genres = make([]book.Tag, 0, len(rows))

			for _, row := range rows {
				result.genres = append(result.genres, book.Tag{
					Name: row.SubjectName,
				})
			}
		}

		results <- result
	}()

	go func() {
		var result fetchResult

		rows, err := s.db.queries.GetBookMoods(ctx, dbEdition.BookID)
		if err != nil {
			result.err = fmt.Errorf("fetching moods: %w", err)
		} else {
			result.moods = make([]book.Tag, 0, len(rows))

			for _, row := range rows {
				result.moods = append(result.moods, book.Tag{
					Name: row.SubjectName,
				})
			}
		}

		results <- result
	}()

	go func() {
		var result fetchResult

		rows, err := s.db.queries.GetBookContentWarnings(ctx, dbEdition.BookID)
		if err != nil {
			result.err = fmt.Errorf("fetching content warnings: %w", err)
		} else {
			result.warnings = make([]book.Tag, 0, len(rows))

			for _, row := range rows {
				result.warnings = append(result.warnings, book.Tag{
					Name: row.SubjectName,
				})
			}
		}

		results <- result
	}()

	go func() {
		var result fetchResult

		rows, err := s.db.queries.GetBookCurrentPrices(ctx, dbEdition.BookID)
		if err != nil {
			result.err = fmt.Errorf("fetching prices: %w", err)
		} else {
			result.prices = make([]book.Price, 0, len(rows))

			for i := range rows {
				var condition *gendb.ProductCondition
				if rows[i].Condition.Valid {
					condition = &rows[i].Condition.ProductCondition
				}

				result.prices = append(result.prices, book.Price{
					Vendor:     rows[i].VendorName.String,
					Price:      int(rows[i].Price),
					Condition:  condition,
					URL:        rows[i].Url,
					SampleDate: rows[i].SampleDate,
				})
			}
		}

		results <- result
	}()

	go func() {
		var result fetchResult

		rows, err := s.db.queries.GetBookLinks(ctx, dbEdition.BookID)
		if err != nil {
			result.err = fmt.Errorf("fetching links: %w", err)
		} else {
			result.links = make([]book.Link, 0, len(rows))

			for _, row := range rows {
				result.links = append(result.links, book.Link{
					Name: row.Title,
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
				slog.String("book_id", meta.ID.String()),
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
