// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package cover

// Image holds the data and metadata for a cover image.
type Image struct {
	// Format is the image format, e.g. "png".
	Format string

	// URL is the URL of the image.
	URL string

	// Data is the raw image data.
	Data []byte

	// Width is the width of the image in pixels.
	Width int

	// Height is the height of the image in pixels.
	Height int
}

// imageMetadata holds metadata about an image.
type imageMetadata struct {
	err    error
	url    string
	format string
	width  int
	height int
}
