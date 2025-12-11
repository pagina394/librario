// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package source

import "go.cipher.host/x/xerrors"

// Common errors for extractors.
const (
	// ErrFetchDataFailed is returned when the source fails to fetch data.
	ErrFetchDataFailed xerrors.Error = "failed to fetch book data from source"

	// ErrBookNotFound is returned when a book is not found in the source.
	ErrBookNotFound xerrors.Error = "no book found with ISBN"

	// ErrRateLimited is returned when the source's rate limit has been
	// exceeded.
	ErrRateLimited xerrors.Error = "source rate limit exceeded"

	// ErrBlocked is returned when access to the source is blocked. This may be
	// due to an invalid API key, IP ban, or other permission issues.
	ErrBlocked xerrors.Error = "access to source is blocked"
)
