// SPDX-FileCopyrightText: 2026 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

// Package apollo parses Goodreads Apollo State JSON embedded in Next.js pages.
package apollo

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/bytedance/sonic"
	"go.cipher.host/x/xerrors"
)

const (
	// ErrParseJSON is returned when the JSON cannot be parsed.
	ErrParseJSON xerrors.Error = "failed to parse JSON"

	// ErrNoState is returned when the Apollo State JSON is not found in the
	// page.
	ErrNoState xerrors.Error = "Apollo State not found in page"

	// ErrNoBook is returned when no book is found in the Apollo State.
	ErrNoBook xerrors.Error = "no book found in Apollo State"
)

// bookKeyPrefix is the prefix for Book keys in Apollo State. Keys follow the
// pattern "Book:kca://book/amzn1.gr.book.<id>" which are Goodreads' internal
// book identifiers.
const bookKeyPrefix string = "Book:kca://book/amzn1.gr.book."

// rawBookData represents a book from Apollo State before reference resolution.
type rawBookData struct {
	Title                     string            `json:"title"`
	Description               string            `json:"description"`
	ImageURL                  string            `json:"imageUrl"`
	WebURL                    string            `json:"webUrl"`
	PrimaryContributorEdge    json.RawMessage   `json:"primaryContributorEdge"`
	SecondaryContributorEdges []json.RawMessage `json:"secondaryContributorEdges"`
	BookGenres                []bookGenre       `json:"bookGenres"`
	BookSeries                []json.RawMessage `json:"bookSeries"`
	Work                      json.RawMessage   `json:"work"`
	Details                   Details           `json:"details"`
}

// Details contains publication details from the Apollo State.
type Details struct {
	// Language contains the book's language information.
	Language Language `json:"language"`

	// Format is the book's format (e.g., "Hardcover", "Paperback", "ebook").
	Format string `json:"format"`

	// Publisher is the name of the book's publisher.
	Publisher string `json:"publisher"`

	// ISBN is the 10-digit ISBN.
	ISBN string `json:"isbn"`

	// ISBN13 is the 13-digit ISBN.
	ISBN13 string `json:"isbn13"`

	// PublicationTime is the publication date as Unix milliseconds.
	PublicationTime int64 `json:"publicationTime"`

	// NumPages is the number of pages in the book.
	NumPages int `json:"numPages"`
}

// Language represents the language information.
type Language struct {
	// Name is the language name (e.g., "English", "Spanish").
	Name string `json:"name"`
}

// genreInfo represents the genre nested object.
type genreInfo struct {
	Name string `json:"name"`
}

// bookGenre represents a genre from Goodreads.
type bookGenre struct {
	Genre genreInfo `json:"genre"`
}

// seriesInfo represents series info with optional reference.
type seriesInfo struct {
	Ref   string `json:"__ref"`
	Title string `json:"title"`
}

// bookSeriesData represents series information after resolving references.
type bookSeriesData struct {
	UserPosition string     `json:"userPosition"`
	Series       seriesInfo `json:"series"`
}

// Stats contains rating and review statistics.
type Stats struct {
	// AverageRating is the average rating from 0 to 5.
	AverageRating float64 `json:"averageRating"`

	// RatingsCount is the total number of ratings.
	RatingsCount int `json:"ratingsCount"`

	// TextReviewsCount is the number of written reviews.
	TextReviewsCount int `json:"textReviewsCount"`
}

// contributorNode represents a contributor node with optional reference.
type contributorNode struct {
	Ref  string `json:"__ref"`
	Name string `json:"name"`
}

// contributorEdgeData represents a contributor edge with potential reference.
type contributorEdgeData struct {
	Role string          `json:"role"`
	Node contributorNode `json:"node"`
}

// BookData contains all resolved book data from Apollo State.
type BookData struct {
	// Title is the book's main title.
	Title string

	// Description is the full book description or synopsis.
	Description string

	// ImageURL is the URL to the book's cover image.
	ImageURL string

	// WebURL is the canonical Goodreads URL for the book page.
	WebURL string

	// Contributors contains all resolved contributors (authors, editors, etc.).
	Contributors []Contributor

	// Genres contains the list of genre names associated with the book.
	Genres []string

	// Series contains all series this book belongs to with positions.
	Series []Series

	// Details contains publication details like ISBN, publisher, and page count.
	Details Details

	// Stats contains rating and review statistics from the Work object.
	Stats Stats
}

// Contributor contains resolved contributor information.
type Contributor struct {
	// Name is the contributor's full name.
	Name string

	// Role is the contributor's role (e.g., "Author", "Editor", "Illustrator").
	Role string
}

// Series contains resolved series information.
type Series struct {
	// Title is the series name.
	Title string

	// Position is the book's position within the series (e.g., "1", "2.5").
	Position string
}

// ParseState extracts and parses the Apollo State JSON from HTML body bytes.
//
// It locates the __NEXT_DATA__ script tag using a raw byte search rather than
// building a full DOM tree; naive, but it is much faster and works for now.
func ParseState(body []byte) (*BookData, error) {
	var (
		nextDataMarker = []byte("__NEXT_DATA__")
		closeScriptTag = []byte("</script>")
	)

	idx := bytes.Index(body, nextDataMarker)
	if idx == -1 {
		return nil, ErrNoState
	}

	tagEnd := bytes.IndexByte(body[idx:], '>')
	if tagEnd == -1 {
		return nil, ErrNoState
	}

	contentStart := idx + tagEnd + 1

	contentEnd := bytes.Index(body[contentStart:], closeScriptTag)
	if contentEnd == -1 {
		return nil, ErrNoState
	}

	apolloJSON := body[contentStart : contentStart+contentEnd]

	stateNode, err := sonic.Get(apolloJSON, "props", "pageProps", "apolloState")
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrParseJSON, err)
	}

	stateJSON, err := stateNode.Raw()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrParseJSON, err)
	}

	var apolloState map[string]json.RawMessage

	err = sonic.UnmarshalString(stateJSON, &apolloState)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrParseJSON, err)
	}

	var (
		book      rawBookData
		foundBook bool
	)

	for key, value := range apolloState {
		if strings.HasPrefix(key, bookKeyPrefix) {
			err = sonic.Unmarshal(value, &book)
			if err != nil {
				return nil, fmt.Errorf("%w: %w", ErrParseJSON, err)
			}

			foundBook = true

			break
		}
	}

	if !foundBook {
		return nil, ErrNoBook
	}

	result := &BookData{
		Title:       book.Title,
		Description: book.Description,
		ImageURL:    book.ImageURL,
		WebURL:      book.WebURL,
		Details:     book.Details,
	}

	result.Contributors = resolveContributors(apolloState, book.PrimaryContributorEdge, book.SecondaryContributorEdges)

	if len(book.BookGenres) > 0 {
		result.Genres = make([]string, 0, len(book.BookGenres))

		for _, g := range book.BookGenres {
			if g.Genre.Name != "" {
				result.Genres = append(result.Genres, g.Genre.Name)
			}
		}
	}

	result.Series = resolveSeries(apolloState, book.BookSeries)
	result.Stats = resolveWorkStats(apolloState, book.Work)

	return result, nil
}

// resolveContributors resolves contributor references from Apollo State.
func resolveContributors(state map[string]json.RawMessage, primary json.RawMessage, secondary []json.RawMessage) []Contributor {
	contributors := make([]Contributor, 0, 1+len(secondary))

	if len(primary) > 0 {
		if c, ok := resolveContributor(state, primary, "Author"); ok {
			contributors = append(contributors, c)
		}
	}

	for _, raw := range secondary {
		if c, ok := resolveContributor(state, raw, ""); ok {
			contributors = append(contributors, c)
		}
	}

	return contributors
}

// resolveContributor resolves a single contributor edge from Apollo State.
//
// The defaultRole is used when the edge has no explicit role. If both the edge
// role and defaultRole are empty, the contributor is skipped.
func resolveContributor(state map[string]json.RawMessage, raw json.RawMessage, defaultRole string) (Contributor, bool) {
	var edge contributorEdgeData

	if err := sonic.Unmarshal(raw, &edge); err != nil {
		return Contributor{}, false
	}

	name := edge.Node.Name
	if name == "" && edge.Node.Ref != "" {
		name = resolveContributorName(state, edge.Node.Ref)
	}

	if name == "" {
		return Contributor{}, false
	}

	role := cmp.Or(edge.Role, defaultRole)
	if role == "" {
		return Contributor{}, false
	}

	return Contributor{
		Name: name,
		Role: role,
	}, true
}

// resolveContributorName resolves a contributor name from a reference.
func resolveContributorName(state map[string]json.RawMessage, ref string) string {
	data, ok := state[ref]
	if !ok {
		return ""
	}

	node, err := sonic.Get(data, "name")
	if err != nil {
		return ""
	}

	name, err := node.String()
	if err != nil {
		return ""
	}

	return name
}

// resolveSeries resolves series references from Apollo State.
func resolveSeries(state map[string]json.RawMessage, seriesRaw []json.RawMessage) []Series {
	series := make([]Series, 0, len(seriesRaw))

	for _, raw := range seriesRaw {
		var seriesEdge bookSeriesData

		if err := sonic.Unmarshal(raw, &seriesEdge); err != nil {
			continue
		}

		title := seriesEdge.Series.Title

		if title == "" && seriesEdge.Series.Ref != "" {
			title = resolveSeriesTitle(state, seriesEdge.Series.Ref)
		}

		if title != "" {
			series = append(series, Series{
				Title:    title,
				Position: seriesEdge.UserPosition,
			})
		}
	}

	return series
}

// resolveSeriesTitle resolves a series title from a reference.
func resolveSeriesTitle(state map[string]json.RawMessage, ref string) string {
	data, ok := state[ref]
	if !ok {
		return ""
	}

	node, err := sonic.Get(data, "title")
	if err != nil {
		return ""
	}

	title, err := node.String()
	if err != nil {
		return ""
	}

	return title
}

// resolveWorkStats resolves work stats from a Work reference.
func resolveWorkStats(state map[string]json.RawMessage, workRaw json.RawMessage) Stats {
	if len(workRaw) == 0 {
		return Stats{}
	}

	refNode, err := sonic.Get(workRaw, "__ref")
	if err != nil {
		return Stats{}
	}

	ref, err := refNode.String()
	if err != nil || ref == "" {
		return Stats{}
	}

	data, ok := state[ref]
	if !ok {
		return Stats{}
	}

	statsNode, err := sonic.Get(data, "stats")
	if err != nil {
		return Stats{}
	}

	var (
		avgRating, _        = statsNode.Get("averageRating").Float64()  //nolint:errcheck // zero value is acceptable for missing stats
		ratingsCount, _     = statsNode.Get("ratingsCount").Int64()     //nolint:errcheck // see above
		textReviewsCount, _ = statsNode.Get("textReviewsCount").Int64() //nolint:errcheck // see above
	)

	return Stats{
		AverageRating:    avgRating,
		RatingsCount:     int(ratingsCount),
		TextReviewsCount: int(textReviewsCount),
	}
}
