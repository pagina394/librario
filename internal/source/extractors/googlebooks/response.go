// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package googlebooks

import "net/http"

// Response represents a response from the ISBNDB API.
type response struct {
	// Response is the original HTTP response with the body closed.
	response *http.Response

	// Body contains the response body as a byte slice.
	body []byte
}
