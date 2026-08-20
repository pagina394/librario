// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package fusion

import (
	"go.pagina394.com/librario/internal/book"
	"go.pagina394.com/librario/internal/database/gendb"
	"go.pagina394.com/librario/internal/source"
)

// mergeStringByPriority is a generic strategy that returns the first non-empty
// string from the results, sorted by priority.
func (*Merger) mergeStringByPriority(results []source.ExtractorResult, getField func(*book.Metadata) string) string {
	for _, result := range results {
		if result.Metadata != nil {
			if value := getField(result.Metadata); value != "" {
				return value
			}
		}
	}

	return ""
}

// mergeMediaTypeByPriority is a generic strategy that returns the first
// non-empty, valid MediaType from the results, sorted by priority.
func (*Merger) mergeMediaTypeByPriority(results []source.ExtractorResult, getField func(*book.Metadata) *gendb.MediaType) *gendb.MediaType {
	for _, result := range results {
		if result.Metadata != nil {
			if value := getField(result.Metadata); value != nil {
				return value
			}
		}
	}

	return nil
}

// mergeIntByPriority is a generic strategy that returns the first non-zero int
// from the results, sorted by priority.
func (*Merger) mergeIntByPriority(results []source.ExtractorResult, getField func(*book.Metadata) int) int {
	for _, result := range results {
		if result.Metadata != nil {
			if value := getField(result.Metadata); value > 0 {
				return value
			}
		}
	}

	return 0
}

// mergeOptionalBoolByPriority is a generic strategy that returns the first
// non-nil bool pointer from the results, sorted by priority.
func (*Merger) mergeOptionalBoolByPriority(results []source.ExtractorResult, getField func(*book.Metadata) *bool) *bool {
	for _, result := range results {
		if result.Metadata != nil {
			if value := getField(result.Metadata); value != nil {
				return value
			}
		}
	}

	return nil
}

// mergeLongestString returns the longest string value for a given field from
// all results.
func (*Merger) mergeLongestString(results []source.ExtractorResult, getField func(*book.Metadata) string) string {
	longest := ""

	for _, result := range results {
		if result.Metadata != nil {
			if value := getField(result.Metadata); len(value) > len(longest) {
				longest = value
			}
		}
	}

	return longest
}
