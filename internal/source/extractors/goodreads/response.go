// SPDX-FileCopyrightText: 2026 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package goodreads

// response represents a response from the Goodreads website.
type response struct {
	// body contains the response body as a byte slice.
	body []byte

	// statusCode is the HTTP status code from the response.
	statusCode int
}
