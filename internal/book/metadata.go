// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package book

import (
	"time"

	"github.com/google/uuid"
	"go.pagina394.com/librario/internal/database/gendb"
	"go.pagina394.com/librario/internal/identifier"
)

// Common print types for publications.
const (
	PrintTypeMagazine string = "Magazine"
	PrintTypeBook     string = "Book"
)

// Common maturity ratings.
const (
	MaturityRatingMature    string = "Mature"
	MaturityRatingNotMature string = "Not Mature"
)

// Common link names.
const (
	LinkNameAnnasArchive string = "Anna's Archive"
	LinkNameGoodreads    string = "Goodreads"
	LinkNameHardcover    string = "Hardcover"
)

// Metadata represents an edition entity with all its metadata and associated
// information. It serves as the root structure containing all book-related
// data including identification, publication details, pricing, and user
// reviews.
type Metadata struct {
	// CreatedAt is the timestamp when this edition record was added to the
	// database.
	IngressDate time.Time `json:"ingressDate"`

	// Edition describes the specific edition (e.g., "3rd Edition", "Revised
	// Edition").
	Edition string `json:"edition,omitzero"`

	// ID is the unique identifier for this edition record in the database.
	ID uuid.UUID `json:"-"`

	// BookID is the unique identifier for the book that this is an edition is of.
	BookID uuid.UUID `json:"-"`

	// Description contains various text descriptions of the book content.
	Description Description `json:"description,omitzero"`

	// Title contains the book's title and subtitle information.
	Title Title `json:"title"`

	// Identifiers contains standard book identification numbers like ISBN.
	Identifiers Identifiers `json:"identifiers"`

	// Publication contains all publication-related metadata and details.
	Publication Publication `json:"publication,omitzero"`

	// Subjects contains categorization information including genres and
	// content warnings.
	Subjects Subjects `json:"subjects,omitzero"`

	// Contributors lists people involved in creating the book, like authors
	// and translators.
	Contributors []Contributor `json:"contributors"`

	// Series contains information about book series this book belongs to. Can
	// be empty if the book is not part of any series.
	Series []Series `json:"series,omitzero"`

	// Links contains links to external resources associated with the book.
	Links []Link `json:"links,omitzero"`

	// Pricing contains current and historical pricing information from
	// vendors.
	Pricing Pricing `json:"pricing,omitzero"`

	// Reviews contains aggregated review statistics and ratings.
	Reviews Reviews `json:"reviews,omitzero"`
}

// Identifiers contains standard book identification numbers used for
// cataloging and sales.
type Identifiers struct {
	// ISBN is the 10- or 13-digit International Standard Book Number.
	ISBN identifier.ISBN `json:"isbn"`
}

// Title contains the book's title information.
type Title struct {
	// Main is the primary title of the book.
	Main string `json:"main"`

	// Subtitle is the secondary title that provides additional context or
	// description. Can be empty if the book has no subtitle.
	Subtitle string `json:"subtitle,omitzero"`
}

// Series represents information about a book series that this book belongs to.
// Books can belong to multiple series (e.g., a subseries within a larger
// series).
type Series struct {
	// Name is the display name of the book series.
	Name string `json:"name,omitzero"`

	// Completed indicates whether the series is completed or ongoing.
	Completed bool `json:"completed,omitzero"`

	// Position indicates the book's position within the series (1-based
	// indexing).
	Position float64 `json:"position,omitzero"`
}

// Contributor represents a person involved in creating or publishing the book.
// This includes authors, editors, translators, illustrators, and other
// contributors.
type Contributor struct {
	// Name is the full display name of the contributor.
	Name string `json:"name"`

	// Role describes the contributor's involvement (e.g., "Author", "Editor",
	// "Translator").
	Role gendb.ContributorRole `json:"role"`
}

// Publication contains publication details and metadata.
type Publication struct {
	// Publisher contains information about the company that published the
	// book.
	Publisher Publisher `json:"publisher,omitzero"`

	// Date is the publication date in YYYY-MM-DD format.
	Date string `json:"date,omitzero"`

	// Format describes the physical format of the publication (e.g., "Paperback",
	// "Hardcover", "eBook").
	MediaType *gendb.MediaType `json:"format,omitzero"`

	// Language is the primary language code (ISO 639-3 format, e.g., "eng" for
	// English).
	Language string `json:"language,omitzero"`

	// IsTranslation indicates whether this is a translation of a work in a
	// different language. Nil if unknown.
	IsTranslation *bool `json:"isTranslation"`

	// IsMature indicates whether content is appropriate only for mature audience.
	// Nil if unknown.
	IsMature *bool `json:"isMature,omitzero"`

	// Cover is the URL to the book's cover image.
	Cover string `json:"cover,omitzero"`

	// Pages is the total number of pages in the book.
	Pages int `json:"pages,omitzero"`
}

// Publisher represents the company or organization that published the book.
type Publisher struct {
	// Name is the display name of the publisher.
	Name string `json:"name"`
}

// Vendor represents a retailer or marketplace selling a book.
type Vendor struct {
	// Name is the name of the retailer or marketplace.
	Name string `json:"name"`
}

// Description contains various textual descriptions of the book content.
type Description struct {
	// Short is a brief, one-sentence description suitable for list displays.
	Short string `json:"short,omitzero"`

	// Full is a comprehensive description providing detailed information about
	// the book.
	Full string `json:"full,omitzero"`

	// Excerpt is a sample passage from the book content.
	Excerpt string `json:"excerpt,omitzero"`
}

// Subjects contains categorization and classification information for the
// book.
type Subjects struct {
	// Genres are the primary categories the book belongs to (e.g., "Fiction",
	// "Programming").
	Genres []Tag `json:"genres"`

	// Moods describe the emotional tone or atmosphere of the book content. Can
	// be empty if mood classification is not applicable.
	Moods []Tag `json:"moods,omitzero"`

	// ContentWarnings alert readers to potentially sensitive or triggering
	// content. Can be empty if no content warnings are needed.
	ContentWarnings []Tag `json:"contentWarnings,omitzero"`
}

// Tag represents a categorization element used for genres, moods, or content
// warnings. This structure is reused across different classification types for
// consistency.
type Tag struct {
	// Name is the display name of the genre/category.
	Name string `json:"name"`
}

// Reviews contains aggregated statistics from user reviews and ratings.
type Reviews struct {
	// Count is the total number of written reviews submitted by users.
	Count int `json:"count,omitzero"`

	// Rating is the average rating score across all user ratings.
	Rating float64 `json:"rating,omitzero"`

	// RatingsCount is the total number of ratings (including ratings without
	// written reviews).
	RatingsCount int `json:"ratingsCount,omitzero"`
}

// Pricing contains comprehensive pricing information for the book across
// different vendors. Prices are stored in the smallest currency unit to avoid
// floating-point precision issues.
type Pricing struct {
	// Currency is the three-letter currency code (ISO 4217 format, e.g.,
	// "USD").
	Currency string `json:"currency,omitzero"`

	// CurrentPrices contains the current pricing information from various
	// vendors.
	CurrentPrices []Price `json:"currentPrices,omitzero"`

	// MSRP is the Manufacturer's Suggested Retail Price in smallest currency
	// unit (e.g., cents).
	MSRP int `json:"msrp,omitzero"`
}

// Price represents a vendor's current price offering for the book.
type Price struct {
	// Vendor is the name of the retailer or marketplace offering this price.
	Vendor string `json:"vendor,omitzero"`

	// URL is the direct link to the book's purchase page at this vendor.
	URL string `json:"url,omitzero"`

	// Condition describes the condition of the book (e.g., "new", "used",
	// "refurbished"). Nil if unknown.
	Condition *gendb.ProductCondition `json:"condition,omitzero"`

	// Currency is the ISO 4217 currency code
	Currency string `json:"currency,omitzero"`

	// SampleDate is the timestamp when this price was last verified or
	// updated.
	SampleDate time.Time `json:"lastChecked,omitzero"`

	// Price is the current price in smallest currency unit (e.g., cents for
	// USD).
	Price int `json:"price,omitzero"`
}

// Link represents a link to a external resource associated with the book.
type Link struct {
	// Name is the display name of the link.
	Name string `json:"name,omitzero"`

	// URL is the direct link to the external resource.
	URL string `json:"url,omitzero"`
}
