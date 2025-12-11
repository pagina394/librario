// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package book_test

import (
	"strings"
	"testing"
	"unicode"

	"go.pagina394.com/librario/internal/book"
	"pgregory.net/rapid"
)

func TestNormalizeTag(t *testing.T) {
	t.Parallel()

	t.Run("Idempotence", func(t *testing.T) {
		t.Parallel()

		rapid.Check(t, func(t *rapid.T) {
			var (
				input           = rapid.String().Draw(t, "input")
				normalized      = book.NormalizeTag(input)
				normalizedTwice = book.NormalizeTag(normalized)
			)

			if normalized != normalizedTwice {
				t.Fatalf("NormalizeTag is not idempotent: NormalizeTag(%q) = %q, but NormalizeTag(NormalizeTag(%q)) = %q",
					input, normalized, input, normalizedTwice)
			}
		})
	})

	t.Run("NoLeadingTrailingSpaces", func(t *testing.T) {
		t.Parallel()

		rapid.Check(t, func(t *rapid.T) {
			var (
				input      = rapid.String().Draw(t, "input")
				normalized = book.NormalizeTag(input)
			)

			if normalized != strings.TrimSpace(normalized) {
				t.Fatalf("NormalizeTag(%q) = %q has leading or trailing spaces", input, normalized)
			}
		})
	})

	t.Run("NoConsecutiveSpaces", func(t *testing.T) {
		t.Parallel()

		rapid.Check(t, func(t *rapid.T) {
			var (
				input      = rapid.String().Draw(t, "input")
				normalized = book.NormalizeTag(input)
			)

			if strings.Contains(normalized, "  ") {
				t.Fatalf("NormalizeTag(%q) = %q contains consecutive spaces", input, normalized)
			}
		})
	})

	t.Run("OnlyAllowedCharacters", func(t *testing.T) {
		t.Parallel()

		rapid.Check(t, func(t *rapid.T) {
			var (
				input      = rapid.String().Draw(t, "input")
				normalized = book.NormalizeTag(input)
			)

			for _, r := range normalized {
				if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != ' ' && r != '-' && r != '/' {
					t.Fatalf("NormalizeTag(%q) = %q contains disallowed character %q", input, normalized, r)
				}
			}
		})
	})

	t.Run("EmptyInput", func(t *testing.T) {
		t.Parallel()

		if result := book.NormalizeTag(""); result != "" {
			t.Fatalf("NormalizeTag(\"\") = %q, want \"\"", result)
		}
	})

	t.Run("WhitespaceNormalization", func(t *testing.T) {
		t.Parallel()

		rapid.Check(t, func(t *rapid.T) {
			base := rapid.StringMatching(`[a-zA-Z0-9]+`).Draw(t, "base")
			if base == "" {
				t.Skip("empty base string")
			}

			var (
				withSpace         = strings.Join(strings.Fields(base), " ")
				withTab           = strings.Join(strings.Fields(base), "\t")
				withNewline       = strings.Join(strings.Fields(base), "\n")
				withMixed         = strings.Join(strings.Fields(base), " \t\n")
				normalizedSpace   = book.NormalizeTag(withSpace)
				normalizedTab     = book.NormalizeTag(withTab)
				normalizedNewline = book.NormalizeTag(withNewline)
				normalizedMixed   = book.NormalizeTag(withMixed)
			)

			if normalizedSpace != normalizedTab || normalizedSpace != normalizedNewline || normalizedSpace != normalizedMixed {
				t.Fatalf("Different whitespace types produced different results:\n"+
					"  space: %q\n"+
					"  tab: %q\n"+
					"  newline: %q\n"+
					"  mixed: %q",
					normalizedSpace, normalizedTab, normalizedNewline, normalizedMixed)
			}
		})
	})
}

func TestShouldSkipTag(t *testing.T) {
	t.Parallel()

	t.Run("ShortTags", func(t *testing.T) {
		t.Parallel()

		rapid.Check(t, func(t *rapid.T) {
			var (
				length = rapid.IntRange(0, 2).Draw(t, "length")
				tag    = rapid.StringN(length, length, length).Draw(t, "tag")
			)

			if !book.ShouldSkipTag(tag) {
				t.Fatalf("ShouldSkipTag(%q) = false, want true for tag with length %d", tag, len(tag))
			}
		})
	})

	t.Run("NumericOnly", func(t *testing.T) {
		t.Parallel()

		rapid.Check(t, func(t *rapid.T) {
			var (
				length = rapid.IntRange(3, 100).Draw(t, "length")
				tag    = rapid.StringMatching(`[0-9]+`).
					Filter(func(s string) bool { return len(s) >= length }).
					Draw(t, "tag")
			)

			if !book.ShouldSkipTag(tag) {
				t.Fatalf("ShouldSkipTag(%q) = false, want true for numeric-only tag", tag)
			}
		})
	})

	t.Run("ValidTags", func(t *testing.T) {
		t.Parallel()

		rapid.Check(t, func(t *rapid.T) {
			tag := rapid.StringMatching(`[a-zA-Z0-9]+`).
				Filter(func(s string) bool {
					if len(s) < 3 {
						return false
					}

					for _, r := range s {
						if r < '0' || r > '9' {
							return true
						}
					}

					return false
				}).
				Draw(t, "tag")

			if book.ShouldSkipTag(tag) {
				t.Fatalf("ShouldSkipTag(%q) = true, want false for valid tag", tag)
			}
		})
	})
}
