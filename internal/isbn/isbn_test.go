// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package isbn_test

import (
	"strings"
	"testing"

	"go.pagina394.com/librario/internal/isbn"
	"pgregory.net/rapid"
)

func TestNormalize(t *testing.T) {
	t.Parallel()

	t.Run("Idempotence", func(t *testing.T) {
		t.Parallel()

		rapid.Check(t, func(t *rapid.T) {
			var (
				input           = rapid.String().Draw(t, "input")
				normalized      = isbn.Normalize(input)
				normalizedTwice = isbn.Normalize(normalized)
			)

			if normalized != normalizedTwice {
				t.Fatalf("Normalize is not idempotent: Normalize(%q) = %q, but Normalize(Normalize(%q)) = %q",
					input, normalized, input, normalizedTwice)
			}
		})
	})

	t.Run("NoHyphens", func(t *testing.T) {
		t.Parallel()

		rapid.Check(t, func(t *rapid.T) {
			var (
				input      = rapid.String().Draw(t, "input")
				normalized = isbn.Normalize(input)
			)

			if strings.Contains(normalized, "-") {
				t.Fatalf("Normalize(%q) = %q contains hyphens", input, normalized)
			}
		})
	})

	t.Run("NoLeadingTrailingSpaces", func(t *testing.T) {
		t.Parallel()

		rapid.Check(t, func(t *rapid.T) {
			var (
				input      = rapid.String().Draw(t, "input")
				normalized = isbn.Normalize(input)
			)

			if normalized != strings.TrimSpace(normalized) {
				t.Fatalf("Normalize(%q) = %q has leading or trailing spaces", input, normalized)
			}
		})
	})

	t.Run("UppercaseX", func(t *testing.T) {
		t.Parallel()

		rapid.Check(t, func(t *rapid.T) {
			var (
				input      = rapid.String().Draw(t, "input")
				normalized = isbn.Normalize(input)
			)

			if strings.Contains(normalized, "x") {
				t.Fatalf("Normalize(%q) = %q contains lowercase 'x', expected uppercase 'X'", input, normalized)
			}
		})
	})
}

func TestValidate(t *testing.T) {
	t.Parallel()

	t.Run("ConsistentAfterNormalization", func(t *testing.T) {
		t.Parallel()

		rapid.Check(t, func(t *rapid.T) {
			var (
				input           = rapid.String().Draw(t, "input")
				normalizedOnce  = isbn.Normalize(input)
				normalizedTwice = isbn.Normalize(normalizedOnce)
				validateOnce    = isbn.Validate(normalizedOnce)
				validateTwice   = isbn.Validate(normalizedTwice)
			)

			if validateOnce != validateTwice {
				t.Fatalf("Validate is not consistent after normalization: Validate(Normalize(%q)) = %v, but Validate(Normalize(Normalize(%q))) = %v",
					input, validateOnce, input, validateTwice)
			}
		})
	})

	t.Run("PreservesValidISBN10", func(t *testing.T) {
		t.Parallel()

		validISBN10s := []string{
			"0306406152",
			"043942089X",
			"0135957052",
		}

		rapid.Check(t, func(t *rapid.T) {
			var (
				baseISBN        = rapid.SampledFrom(validISBN10s).Draw(t, "baseISBN")
				hyphenPositions = rapid.IntRange(0, 3).Draw(t, "hyphenCount")
				builder         strings.Builder
			)

			builder.WriteString(baseISBN)

			for range hyphenPositions {
				var (
					pos = rapid.IntRange(1, len(builder.String())-1).Draw(t, "hyphenPos")
					s   = builder.String()
				)

				builder.Reset()
				builder.WriteString(s[:pos])

				if rapid.Bool().Draw(t, "useHyphen") {
					builder.WriteString("-")
				} else {
					builder.WriteString(" ")
				}

				builder.WriteString(s[pos:])
			}

			var (
				leadingSpaces   = rapid.IntRange(0, 3).Draw(t, "leadingSpaces")
				trailingSpaces  = rapid.IntRange(0, 3).Draw(t, "trailingSpaces")
				input           = strings.Repeat(" ", leadingSpaces) + builder.String() + strings.Repeat(" ", trailingSpaces)
				originalValid   = isbn.Validate(baseISBN)
				normalizedValid = isbn.Validate(isbn.Normalize(input))
			)

			if originalValid && !normalizedValid {
				t.Fatalf("Normalize broke valid ISBN: Validate(%q) = %v, but Validate(Normalize(%q)) = %v (normalized: %q)",
					baseISBN, originalValid, input, normalizedValid, isbn.Normalize(input))
			}
		})
	})

	t.Run("PreservesValidISBN13", func(t *testing.T) {
		t.Parallel()

		validISBN13s := []string{
			"9780306406157",
			"9780135957059",
			"9780132350884",
		}

		rapid.Check(t, func(t *rapid.T) {
			var (
				baseISBN        = rapid.SampledFrom(validISBN13s).Draw(t, "baseISBN")
				hyphenPositions = rapid.IntRange(0, 4).Draw(t, "hyphenCount")
				builder         strings.Builder
			)

			builder.WriteString(baseISBN)

			for range hyphenPositions {
				var (
					pos = rapid.IntRange(1, len(builder.String())-1).Draw(t, "hyphenPos")
					s   = builder.String()
				)

				builder.Reset()
				builder.WriteString(s[:pos])

				if rapid.Bool().Draw(t, "useHyphen") {
					builder.WriteString("-")
				} else {
					builder.WriteString(" ")
				}

				builder.WriteString(s[pos:])
			}

			var (
				leadingSpaces   = rapid.IntRange(0, 3).Draw(t, "leadingSpaces")
				trailingSpaces  = rapid.IntRange(0, 3).Draw(t, "trailingSpaces")
				input           = strings.Repeat(" ", leadingSpaces) + builder.String() + strings.Repeat(" ", trailingSpaces)
				originalValid   = isbn.Validate(baseISBN)
				normalizedValid = isbn.Validate(isbn.Normalize(input))
			)

			if originalValid && !normalizedValid {
				t.Fatalf("Normalize broke valid ISBN: Validate(%q) = %v, but Validate(Normalize(%q)) = %v (normalized: %q)",
					baseISBN, originalValid, input, normalizedValid, isbn.Normalize(input))
			}
		})
	})

	t.Run("AcceptsISBN10WithBothXCases", func(t *testing.T) {
		t.Parallel()

		validISBN10WithX := []string{
			"043942089X",
			"155860832X",
		}

		rapid.Check(t, func(t *rapid.T) {
			var (
				baseISBN       = rapid.SampledFrom(validISBN10WithX).Draw(t, "baseISBN")
				lowercaseISBN  = strings.Replace(baseISBN, "X", "x", 1)
				uppercaseValid = isbn.Validate(baseISBN)
				lowercaseValid = isbn.Validate(lowercaseISBN)
			)

			if uppercaseValid != lowercaseValid {
				t.Fatalf("Validate treats X differently by case: Validate(%q) = %v, but Validate(%q) = %v",
					baseISBN, uppercaseValid, lowercaseISBN, lowercaseValid)
			}

			if !uppercaseValid {
				t.Fatalf("Validate(%q) = false, expected true for known valid ISBN-10", baseISBN)
			}
		})
	})

	t.Run("InvalidLengthRejectsISBN", func(t *testing.T) {
		t.Parallel()

		rapid.Check(t, func(t *rapid.T) {
			var (
				length = rapid.IntRange(0, 30).
					Filter(func(n int) bool { return n != 10 && n != 13 }).
					Draw(t, "length")
				input = rapid.StringMatching(`[0-9]+`).
					Filter(func(s string) bool { return len(s) == length }).
					Draw(t, "input")
			)

			if isbn.Validate(input) {
				t.Fatalf("Validate(%q) = true, expected false for ISBN with length %d", input, length)
			}
		})
	})

	t.Run("NonNumericCharactersRejectISBN13", func(t *testing.T) {
		t.Parallel()

		rapid.Check(t, func(t *rapid.T) {
			input := rapid.String().
				Filter(func(s string) bool {
					if len(s) != 13 {
						return false
					}

					hasNonDigit := false

					for _, r := range s {
						if r < '0' || r > '9' {
							hasNonDigit = true
							break
						}
					}

					return hasNonDigit
				}).
				Draw(t, "input")

			if isbn.Validate(input) {
				t.Fatalf("Validate(%q) = true, expected false for ISBN-13 with non-numeric characters", input)
			}
		})
	})
}
