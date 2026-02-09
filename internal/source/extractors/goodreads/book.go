// SPDX-FileCopyrightText: 2026 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package goodreads

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"go.cipher.host/x/xerrors"
	"go.pagina394.com/librario/internal/source"
	"go.pagina394.com/librario/internal/source/extractors/goodreads/internal/apollo"
)

// errMissingISBN is returned when the isbn argument for getBook is empty.
const errMissingISBN xerrors.Error = "isbn cannot be empty"

// getBook retrieves a book from Goodreads by searching for its ISBN.
func (c *Client) getBook(ctx context.Context, isbn string) (*apollo.BookData, error) {
	if isbn == "" {
		return nil, errMissingISBN
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, searchURL+url.QueryEscape(isbn), http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return nil, err
	}

	switch resp.statusCode {
	case http.StatusOK:
		// Continue below.
	case http.StatusNotFound:
		return nil, fmt.Errorf("%w: ISBN %s", source.ErrBookNotFound, isbn)
	case http.StatusTooManyRequests:
		return nil, fmt.Errorf("%w: ISBN %s", source.ErrRateLimited, isbn)
	case http.StatusForbidden:
		return nil, fmt.Errorf("%w: ISBN %s", source.ErrBlocked, isbn)
	default:
		return nil, fmt.Errorf("%w: unexpected status %d", source.ErrFetchDataFailed, resp.statusCode)
	}

	book, err := apollo.ParseState(resp.body)
	if err != nil {
		if errors.Is(err, apollo.ErrNoBook) {
			return nil, fmt.Errorf("%w: ISBN %s: %w", source.ErrBookNotFound, isbn, err)
		}

		return nil, fmt.Errorf("%w: %w", source.ErrFetchDataFailed, err)
	}

	return book, nil
}
