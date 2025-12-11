// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package fusion

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"path/filepath"
	"sort"
	"strings"

	"go.pagina394.com/librario/internal/book"
	"go.pagina394.com/librario/internal/isbn"
	"go.pagina394.com/librario/internal/source"
)

func (*Merger) mergeTitle(results []source.ExtractorResult) book.Title {
	type scoredTitle struct {
		value string
		score float64
	}

	var bestMain, bestSubtitle scoredTitle

	for _, result := range results {
		if result.Metadata == nil {
			continue
		}

		if main := result.Metadata.Title.Main; main != "" {
			score := 100.0 - float64(result.Priority*10)

			// We penalize titles with parentheses because they are often
			// used to indicate a subtitle, which we have a specific field for
			// anyway.
			if strings.ContainsAny(main, "()[]") {
				score -= 20
			}

			// We penalize long main titles because that might indicate extra
			// information we have fields for, like edition, subtitle, etc.
			if len(main) > 80 {
				score -= 10
			}

			if score > bestMain.score {
				bestMain = scoredTitle{
					value: main,
					score: score,
				}
			}
		}

		if sub := result.Metadata.Title.Subtitle; sub != "" {
			score := 100.0 - float64(result.Priority*10)

			// We prefer longer subtitles because they are more likely to be
			// more specific.
			if len(sub) > len(bestSubtitle.value) {
				score += 5
			}

			if score > bestSubtitle.score {
				bestSubtitle = scoredTitle{
					value: sub,
					score: score,
				}
			}
		}
	}

	return book.Title{
		Main:     bestMain.value,
		Subtitle: bestSubtitle.value,
	}
}

func (*Merger) mergeIdentifiers(results []source.ExtractorResult) book.Identifiers {
	var identifiers book.Identifiers

	for _, result := range results {
		if result.Metadata == nil {
			continue
		}

		if identifiers.ISBN10 == "" && result.Metadata.Identifiers.ISBN10 != "" {
			identifiers.ISBN10 = result.Metadata.Identifiers.ISBN10
		}

		if identifiers.ISBN13 == "" && result.Metadata.Identifiers.ISBN13 != "" {
			identifiers.ISBN13 = result.Metadata.Identifiers.ISBN13
		}

		if identifiers.ISBN10 != "" && identifiers.ISBN13 != "" {
			break
		}
	}

	return identifiers
}

func (m *Merger) mergeDescription(results []source.ExtractorResult) book.Description {
	return book.Description{
		Short: m.mergeLongestString(results, func(meta *book.Metadata) string {
			return meta.Description.Short
		}),
		Full: m.mergeLongestString(results, func(meta *book.Metadata) string {
			return meta.Description.Full
		}),
		Excerpt: m.mergeLongestString(results, func(meta *book.Metadata) string {
			return meta.Description.Excerpt
		}),
	}
}

func (*Merger) mergePublicationDate(results []source.ExtractorResult) string {
	bestDate := ""

	for _, result := range results {
		if result.Metadata != nil {
			date := result.Metadata.Publication.Date

			if len(date) > len(bestDate) {
				bestDate = date
			}
		}
	}

	if len(bestDate) == 4 {
		return bestDate + "-01-01"
	}

	return bestDate
}

func (m *Merger) mergeCover(ctx context.Context, identifiers book.Identifiers, results []source.ExtractorResult) string {
	var (
		seenURLs   = make(map[string]struct{})
		uniqueURLs = make([]string, 0, len(results))
	)

	for _, result := range results {
		if result.Metadata != nil {
			if coverURL := result.Metadata.Publication.Cover; coverURL != "" {
				if _, seen := seenURLs[coverURL]; !seen {
					seenURLs[coverURL] = struct{}{}

					uniqueURLs = append(uniqueURLs, coverURL)
				}
			}
		}
	}

	if len(uniqueURLs) == 0 {
		return ""
	}

	identifier := identifiers.ISBN13
	if identifier == "" {
		identifier = identifiers.ISBN10
	}

	// This should never happen, but just in case.
	if identifier == "" {
		m.logger.WarnContext(ctx,
			"cannot process cover due to missing identifier; returning empty URL",
		)

		return ""
	}

	image, err := m.coverFetcher.Fetch(ctx, uniqueURLs)
	if err != nil {
		m.logger.WarnContext(ctx,
			"failed to fetch best cover image; returning empty URL",
			slog.Any("error", err),
		)

		return ""
	}

	var (
		fileName    = identifier + ".jpg"
		storagePath = filepath.Join("covers", isbn.StoragePath(identifier))
	)

	if err = m.storageProvider.Store(ctx, storagePath, fileName, image.Data); err != nil {
		m.logger.ErrorContext(ctx,
			"failed to store cover image",
			slog.String("path", storagePath),
			slog.String("name", fileName),
			slog.Any("error", err),
		)

		return ""
	}

	finalURL, err := url.JoinPath(m.baseURL, "/v1/book/", identifier, "/cover")
	if err != nil {
		m.logger.ErrorContext(ctx,
			"failed to construct final cover URL",
			slog.String("base_url", m.baseURL),
			slog.String("identifier", identifier),
			slog.Any("error", err),
		)

		return ""
	}

	return finalURL
}

func (*Merger) mergeContributors(results []source.ExtractorResult) []book.Contributor {
	var (
		seen   = make(map[string]struct{})
		merged []book.Contributor
	)

	for _, result := range results {
		if result.Metadata == nil {
			continue
		}

		for _, contributor := range result.Metadata.Contributors {
			key := strings.ToLower(contributor.Name) + ":" + strings.ToLower(contributor.Role)

			if _, exists := seen[key]; !exists {
				merged = append(merged, contributor)

				seen[key] = struct{}{}
			}
		}
	}

	return merged
}

func (*Merger) mergeTags(results []source.ExtractorResult, getField func(*book.Metadata) []book.Tag) []book.Tag {
	var (
		seen   = make(map[string]struct{})
		merged []book.Tag
	)

	for _, result := range results {
		if result.Metadata == nil {
			continue
		}

		for _, tag := range getField(result.Metadata) {
			// We don't want to add a tag if it's too short.
			if len(tag.Name) < 4 {
				continue
			}

			if _, exists := seen[tag.Name]; !exists {
				merged = append(merged, book.Tag{
					Name: tag.Name,
				})

				seen[tag.Name] = struct{}{}
			}
		}
	}

	return merged
}

func (*Merger) mergeGenres(results []source.ExtractorResult, getField func(*book.Metadata) []book.Tag) []book.Tag {
	var (
		seen   = make(map[string]struct{})
		merged []book.Tag
	)

	for _, result := range results {
		if result.Metadata == nil {
			continue
		}

		for _, tag := range getField(result.Metadata) {
			// We don't want to add a tag if it's too short.
			if len(tag.Name) < 4 {
				continue
			}

			canonical := book.CanonicalGenre(tag.Name)
			if canonical == "" {
				continue
			}

			if _, exists := seen[canonical]; !exists {
				merged = append(merged, book.Tag{
					Name: canonical,
				})

				seen[canonical] = struct{}{}
			}
		}
	}

	return merged
}

func (*Merger) mergeSeries(results []source.ExtractorResult) []book.Series {
	seriesMap := make(map[string]book.Series)

	for _, result := range results {
		if result.Metadata == nil {
			continue
		}

		for _, serie := range result.Metadata.Series {
			if serie.Name == "" {
				continue
			}

			existing, ok := seriesMap[serie.Name]
			if !ok || serie.Position > 0 && existing.Position == 0 {
				seriesMap[serie.Name] = serie
			}
		}
	}

	merged := make([]book.Series, 0, len(seriesMap))

	for _, serie := range seriesMap {
		merged = append(merged, serie)
	}

	sort.Slice(merged, func(i, j int) bool {
		return merged[i].Position < merged[j].Position
	})

	return merged
}

func (*Merger) mergeReviews(results []source.ExtractorResult) book.Reviews {
	// We only care about reviews from Hardcover.app, but this is kept in case
	// we introduce another interesting source in the future.
	var best book.Reviews

	for _, result := range results {
		if result.Metadata != nil {
			if result.Metadata.Reviews.RatingsCount > best.RatingsCount {
				best = result.Metadata.Reviews
			}
		}
	}

	return best
}

func (m *Merger) mergePricing(results []source.ExtractorResult) book.Pricing {
	var pricing book.Pricing

	pricing.MSRP = m.mergeIntByPriority(results, func(meta *book.Metadata) int {
		return meta.Pricing.MSRP
	})

	if pricing.MSRP > 0 {
		pricing.Currency = m.mergeStringByPriority(results, func(meta *book.Metadata) string {
			return meta.Pricing.Currency
		})
	}

	var (
		seen          = make(map[string]struct{})
		currentPrices []book.Price
	)

	for _, result := range results {
		if result.Metadata == nil {
			continue
		}

		for _, price := range result.Metadata.Pricing.CurrentPrices {
			key := fmt.Sprintf("%s:%s:%d", price.Vendor, price.Condition, price.Price)

			if _, exists := seen[key]; !exists {
				currentPrices = append(currentPrices, price)

				seen[key] = struct{}{}
			}
		}
	}

	pricing.CurrentPrices = currentPrices

	return pricing
}

func (*Merger) mergeLinks(results []source.ExtractorResult) []book.Link {
	var (
		seen   = make(map[string]struct{})
		merged []book.Link
	)

	for _, result := range results {
		if result.Metadata == nil {
			continue
		}

		for _, link := range result.Metadata.Links {
			if link.URL == "" {
				continue
			}

			if _, exists := seen[link.URL]; !exists {
				merged = append(merged, link)

				seen[link.URL] = struct{}{}
			}
		}
	}

	return merged
}
