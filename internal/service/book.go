// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"go.cipher.host/x/xerrors"
	"go.pagina394.com/librario/internal/book"
	"go.pagina394.com/librario/internal/database"
	"go.pagina394.com/librario/internal/identifier"
	"go.pagina394.com/librario/internal/source"
	"golang.org/x/sync/singleflight"
)

const (
	// ErrAllExtractors is returned when all configured extractors fail to fetch
	// book data.
	ErrAllExtractors xerrors.Error = "all extractors failed for ISBN"

	// ErrFetchCoalesced is returned when a coalesced fetch operation fails.
	ErrFetchCoalesced xerrors.Error = "coalesced fetch failed"

	// ErrNoExtractors is returned when no extractors are configured.
	ErrNoExtractors xerrors.Error = "no extractors configured"

	// ErrMergerReturnedNil is returned when the merger returns nil metadata.
	ErrMergerReturnedNil xerrors.Error = "merger returned nil metadata for ISBN"
)

// Book provides application logic for book-related operations. It orchestrates
// data flow between sources and the database.
type Book struct {
	fetchGroup singleflight.Group
	db         database.Store
	merger     source.Merger
	logger     *slog.Logger
	extractors []source.Extractor
}

// NewBook creates a new Book instance with the given extractors and merger.
// Extractors should be provided in priority order (highest priority first) for
// optimal merging results.
func NewBook(logger *slog.Logger, db database.Store, merger source.Merger, extractors ...source.Extractor) *Book {
	return &Book{
		db:         db,
		extractors: extractors,
		merger:     merger,
		logger: logger.With(
			slog.String("component", "BookService"),
		),
	}
}

// GetBook retrieves book data by ISBN following the optimized flow:
// 1. Check database for existing book data.
// 2. If found, return it immediately.
// 3. If not found, fetch from external sources, store, and return.
func (s *Book) GetBook(ctx context.Context, isbn identifier.ISBN) (*book.Metadata, error) {
	s.logger.Info("checking database for book", "isbn", isbn)

	databaseOperationTime := time.Now()

	metadata, err := s.db.GetBookByISBN(ctx, isbn)
	if err == nil {
		s.logger.Info("book found in database",
			slog.String("isbn", isbn.String()),
			slog.String("edition_id", metadata.ID.String()),
			slog.String("duration", time.Since(databaseOperationTime).String()),
		)

		return metadata, nil
	}

	if !errors.Is(err, database.ErrBookNotFound) {
		return nil, fmt.Errorf("failed to check database for ISBN %s: %w", isbn, err)
	}

	s.logger.Info("book not found in database, fetching from external sources", "isbn", isbn)

	result, err, _ := s.fetchGroup.Do(isbn.String(), func() (any, error) {
		return s.FetchAndStoreBook(ctx, isbn)
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrFetchCoalesced, err)
	}

	metadata, ok := result.(*book.Metadata)
	if !ok {
		return nil, fmt.Errorf("%w: unexpected result type", ErrFetchCoalesced)
	}

	return metadata, nil
}

// FetchAndStoreBook fetches book data for a given ISBN from all configured
// extractors, merges the results, and stores the merged metadata in the
// database.
func (s *Book) FetchAndStoreBook(ctx context.Context, isbn identifier.ISBN) (*book.Metadata, error) {
	if len(s.extractors) == 0 {
		return nil, fmt.Errorf("%w", ErrNoExtractors)
	}

	s.logger.InfoContext(ctx, "fetching book data from external sources",
		slog.String("isbn", isbn.String()),
		slog.Int("extractor_count", len(s.extractors)),
	)

	var (
		operationTime = time.Now()
		results       = s.fetchFromAllExtractors(ctx, isbn)
	)

	if len(results) == 0 {
		return nil, fmt.Errorf("%w %q", ErrAllExtractors, isbn)
	}

	s.logger.InfoContext(ctx, "merging book data from sources",
		slog.String("isbn", isbn.String()),
		slog.Int("successful_sources", len(results)),
		slog.Int("total_sources", len(s.extractors)),
	)

	metadata := s.merger.Merge(ctx, results)
	if metadata == nil {
		return nil, fmt.Errorf("%w: %s", ErrMergerReturnedNil, isbn)
	}

	s.logger.InfoContext(ctx, "storing merged book metadata to database",
		slog.String("isbn", isbn.String()),
	)

	storedMeta, err := s.db.UpsertBook(ctx, metadata)
	if err != nil {
		return nil, fmt.Errorf("storing book metadata for ISBN %s: %w", isbn, err)
	}

	s.logger.InfoContext(ctx, "successfully fetched, merged, and stored book",
		slog.String("isbn", isbn.String()),
		slog.String("edition_id", storedMeta.ID.String()),
		slog.String("duration", time.Since(operationTime).String()),
	)

	return storedMeta, nil
}

// fetchFromAllExtractors fetches book data from all configured extractors
// concurrently and returns only the successful results.
func (s *Book) fetchFromAllExtractors(ctx context.Context, isbn identifier.ISBN) []source.ExtractorResult {
	type fetchResult struct {
		err    error
		result source.ExtractorResult
	}

	var (
		resultsChan = make(chan fetchResult, len(s.extractors))
		wg          sync.WaitGroup
	)

	wg.Add(len(s.extractors))

	for _, extractor := range s.extractors {
		go func(e source.Extractor) {
			defer wg.Done()

			var (
				metadata, err = e.GetBook(ctx, isbn)
				result        = fetchResult{
					result: source.ExtractorResult{
						Source:   e.Name(),
						Priority: e.Priority(),
						Metadata: metadata,
					},
					err: err,
				}
			)

			select {
			case resultsChan <- result:
			case <-ctx.Done():
				return
			}
		}(extractor)
	}

	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	var successfulResults []source.ExtractorResult

	for result := range resultsChan {
		if result.err != nil {
			s.logger.WarnContext(ctx, "extractor failed",
				slog.String("source", result.result.Source),
				slog.String("isbn", isbn.String()),
				slog.Any("error", result.err),
			)

			continue
		}

		if result.result.Metadata != nil {
			successfulResults = append(successfulResults, result.result)
		}
	}

	return successfulResults
}
