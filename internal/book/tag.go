// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package book

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// NormalizeTag normalizes a book tag by keeping only letters, numbers, spaces,
// slashes, and hyphens, while normalizing whitespace and converting it to the
// English title case.
func NormalizeTag(tag string) string {
	if tag == "" {
		return tag
	}

	var result strings.Builder
	result.Grow(len(tag))

	lastWasSpace := true

	for i := range len(tag) {
		r, _ := utf8.DecodeRuneInString(tag[i:])

		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			lastWasSpace = false

			result.WriteRune(r)
		case r == '-':
			lastWasSpace = false

			result.WriteByte('-')
		case r == '/':
			lastWasSpace = false

			result.WriteByte('/')
		case unicode.IsSpace(r):
			if !lastWasSpace {
				result.WriteByte(' ')

				lastWasSpace = true
			}
		}
	}

	str := result.String()
	str = strings.TrimSpace(str)

	return cases.Title(language.English, nil...).String(str)
}

// ShouldSkipTag returns true if the tag should be skipped.
//
// For now, tags should be skipped if:
// - The tag is less than 3 characters long.
// - The tag contains only numeric digits.
func ShouldSkipTag(tag string) bool {
	if len(tag) < 3 {
		return true
	}

	for i := range len(tag) {
		if tag[i] < '0' || tag[i] > '9' {
			return false
		}
	}

	return true
}
