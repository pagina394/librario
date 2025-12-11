// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

// Package key contains functions for generating API keys.
package key

import (
	"git.sr.ht/~jamesponddotco/acopw-go"
	"go.pagina394.com/librario/internal/meta"
)

const (
	separator       string = "_"
	randomKeyLength int    = 55
)

// Generate generates a new API key.
func Generate() string {
	var (
		prefix = meta.Name
		random = &acopw.Random{
			Length:     randomKeyLength,
			UseLower:   true,
			UseUpper:   true,
			UseNumbers: true,
			ExcludedCharset: []string{
				"i",
				"l",
				"o",
				"I",
				"L",
				"O",
			},
		}
		secret = random.Generate()
		key    = prefix + separator + secret
	)

	return key
}
