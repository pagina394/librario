// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package source

import (
	"context"

	"go.pagina394.com/librario/internal/book"
)

// Merger defines the interface for merging book information from external
// sources into a more complete book.Metadata record.
type Merger interface {
	// Merge takes a slice of ExtractorResult and intelligently combines them into
	// a single, high-quality book.Metadata record.
	Merge(ctx context.Context, results []ExtractorResult) *book.Metadata
}
