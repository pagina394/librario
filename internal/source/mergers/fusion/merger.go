// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package fusion

import (
	"context"
	"log/slog"
	"sort"

	"go.pagina394.com/librario/internal/book"
	"go.pagina394.com/librario/internal/cover"
	"go.pagina394.com/librario/internal/source"
	"go.pagina394.com/librario/internal/storage"
)

// Merger implements the source.Merger interface with a simple, and somewhat
// naive, field-specific strategy.
type Merger struct {
	logger          *slog.Logger
	coverFetcher    cover.Fetcher
	storageProvider storage.Provider
	baseURL         string
}

// Compile-time check to ensure Extractor implements the source.Merger
// interface.
var _ source.Merger = (*Merger)(nil)

// NewMerger returns a new Merger instance.
func NewMerger(logger *slog.Logger, coverFetcher cover.Fetcher, storageProvider storage.Provider, baseURL string) *Merger {
	return &Merger{
		logger:          logger,
		coverFetcher:    coverFetcher,
		storageProvider: storageProvider,
		baseURL:         baseURL,
	}
}

// Merge takes a slice of ExtractorResult and intelligently combines them into a
// single, high-quality book.Metadata record using field-specific strategies.
func (m *Merger) Merge(ctx context.Context, results []source.ExtractorResult) *book.Metadata {
	if len(results) == 0 {
		return nil
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Priority < results[j].Priority
	})

	merged := &book.Metadata{}

	merged.Title = m.mergeTitle(results)
	merged.Identifiers = m.mergeIdentifiers(results)
	merged.Description = m.mergeDescription(results)

	merged.Publication.Publisher.Name = m.mergeStringByPriority(results, func(meta *book.Metadata) string {
		return meta.Publication.Publisher.Name
	})
	merged.Publication.Date = m.mergePublicationDate(results)
	merged.Publication.Edition = m.mergeStringByPriority(results, func(meta *book.Metadata) string {
		return meta.Publication.Edition
	})
	merged.Publication.Format = m.mergeStringByPriority(results, func(meta *book.Metadata) string {
		return meta.Publication.Format
	})
	merged.Publication.PrintType = m.mergeStringByPriority(results, func(meta *book.Metadata) string {
		return meta.Publication.PrintType
	})
	merged.Publication.Language = m.mergeStringByPriority(results, func(meta *book.Metadata) string {
		return meta.Publication.Language
	})
	merged.Publication.MaturityRating = m.mergeStringByPriority(results, func(meta *book.Metadata) string {
		return meta.Publication.MaturityRating
	})
	merged.Publication.Pages = m.mergeIntByPriority(results, func(meta *book.Metadata) int {
		return meta.Publication.Pages
	})
	merged.Publication.Cover = m.mergeCover(ctx, merged.Identifiers, results)

	merged.Contributors = m.mergeContributors(results)
	merged.Series = m.mergeSeries(results)
	merged.Subjects.Genres = m.mergeGenres(results, func(meta *book.Metadata) []book.Tag {
		return meta.Subjects.Genres
	})
	merged.Subjects.Moods = m.mergeTags(results, func(meta *book.Metadata) []book.Tag {
		return meta.Subjects.Moods
	})
	merged.Subjects.ContentWarnings = m.mergeTags(results, func(meta *book.Metadata) []book.Tag {
		return meta.Subjects.ContentWarnings
	})

	merged.Reviews = m.mergeReviews(results)
	merged.Pricing = m.mergePricing(results)
	merged.Links = m.mergeLinks(results)

	return merged
}
