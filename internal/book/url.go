// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package book

import (
	"fmt"
	"net/url"
)

const (
	hardcoverURLPrefix    string = "https://hardcover.app/"
	annasArchiveURLPrefix string = "https://annas-archive.org/"
	goodreadsURLPrefix    string = "https://www.goodreads.com/"
)

// HardcoverURL returns the Hardcover.app URL for a book.
func HardcoverURL(slug string) (string, error) {
	uri, err := url.JoinPath(hardcoverURLPrefix, "books", slug)
	if err != nil {
		return "", fmt.Errorf("%w", err)
	}

	return uri, nil
}

// AnnasArchiveURL returns the Anna's Archive search URL for a book.
func AnnasArchiveURL(identifier Identifiers, publisher, author, title, lang string) (string, error) {
	base, err := url.JoinPath(annasArchiveURLPrefix, "search")
	if err != nil {
		return "", fmt.Errorf("building base URL: %w", err)
	}

	uri, err := url.Parse(base)
	if err != nil {
		return "", fmt.Errorf("parsing URL: %w", err)
	}

	query := url.Values{}
	query.Add("termtype_1", "author")
	query.Add("termval_1", author)
	query.Add("termtype_2", "publisher")
	query.Add("termval_2", publisher)
	query.Add("termtype_3", "title")
	query.Add("termval_3", title)
	query.Add("lang", lang)

	if identifier.ISBN13 != "" {
		query.Add("q", identifier.ISBN13)
	} else if identifier.ISBN10 != "" {
		query.Add("q", identifier.ISBN10)
	}

	uri.RawQuery = query.Encode()

	return uri.String(), nil
}

// GoodreadsURL returns the Goodreads URL for a book given its slug.
func GoodreadsURL(slug string) (string, error) {
	uri, err := url.JoinPath(goodreadsURLPrefix, "book", "show", slug)
	if err != nil {
		return "", fmt.Errorf("%w", err)
	}

	return uri, nil
}
