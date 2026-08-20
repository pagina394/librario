// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package source

import (
	"context"

	"go.pagina394.com/librario/internal/book"
	"go.pagina394.com/librario/internal/identifier"
)

// PingISBN is a convenience ISBN for the Ping method. It belongs to the book
// "TCP/IP Illustrated" by W. Richard Stevens, because I'm very funny.
const PingISBN string = "9780321336316"

// Extractor defines the interface for fetching book information from external
// sources. Each implementation should handle its own authentication, rate
// limiting, and data transformation to the common book.Metadata format.
type Extractor interface {
	// Name returns the human-readable name of the source (e.g., "Google
	// Books").
	Name() string

	// Priority returns the priority of this source when merging data. Lower
	// values indicate higher priority. This helps determine which source's
	// data to prefer when merging conflicting information.
	Priority() int

	// Ping tests the connection to the source and returns an error if it
	// cannot be reached for whatever reason.
	Ping(ctx context.Context) error

	// GetBook retrieves book information using the provided identifier, which
	// can be either an ISBN-10 or an ISBN-13.
	//
	// Implementations should attempt to fetch as much data as possible and
	// populate the book.Metadata struct accordingly. Missing fields should be
	// left as zero values.
	GetBook(ctx context.Context, isbn identifier.ISBN) (*book.Metadata, error)
}

// ExtractorResult represents the data fetched from a single Extractor.
type ExtractorResult struct {
	// Metadata is the book metadata extracted from the source.
	Metadata *book.Metadata

	// Source is the name of the human-readable name of the source.
	Source string

	// Priority is the priority of the source when merging data.
	Priority int
}
