// SPDX-FileCopyrightText: 2026 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package cacheutil

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/cespare/xxhash/v2"
)

// Key generates a cache key by concatenating information from the given
// *http.Request. It hashes results with the xxHash algorithm for fast hashing.
//
// The generated key is of the form:
//
//	"method:METHOD:url:URL".
//
// Returns an empty string if req or req.URL is nil.
func Key(req *http.Request) string {
	if req == nil || req.URL == nil {
		return ""
	}

	u := *req.URL
	u.RawQuery = u.Query().Encode()

	uri := u.String()

	var key strings.Builder
	key.Grow(len("method::url:") + len(req.Method) + len(uri))

	key.WriteString("method:")
	key.WriteString(req.Method)
	key.WriteString(":url:")
	key.WriteString(uri)

	hash := xxhash.Sum64String(key.String())

	return strconv.FormatUint(hash, 16)
}
