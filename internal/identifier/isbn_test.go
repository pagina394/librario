// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package identifier_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"go.pagina394.com/librario/internal/identifier"
	"pgregory.net/rapid"
)

func TestNewISBN10(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		give  string
		want  string
		valid bool
	}{
		// Valid ISBN-10s
		{
			name:  "valid ISBN-10 standard",
			give:  "0306406152",
			want:  "0306406152",
			valid: true,
		},
		{
			name:  "valid ISBN-10 with uppercase X check digit",
			give:  "043942089X",
			want:  "043942089X",
			valid: true,
		},
		{
			name:  "valid ISBN-10 with lowercase x check digit",
			give:  "043942089x",
			want:  "043942089X",
			valid: true,
		},
		{
			name:  "valid ISBN-10 The Pragmatic Programmer",
			give:  "0135957052",
			want:  "0135957052",
			valid: true,
		},
		{
			name:  "valid ISBN-10 with X check digit (second example)",
			give:  "155860832X",
			want:  "155860832X",
			valid: true,
		},

		// Valid but not normalized ISBN-10s
		{
			name:  "valid ISBN-10 standard with hyphens",
			give:  "030-6406-152",
			want:  "0306406152",
			valid: true,
		},
		{
			name:  "valid ISBN-10 standard with spaces",
			give:  "030 6406 152",
			want:  "0306406152",
			valid: true,
		},
		{
			name:  "valid ISBN-10 standard with surrounding whitespace",
			give:  "\t030 6406 152\t",
			want:  "0306406152",
			valid: true,
		},

		// Invalid ISBN-10s - wrong checksum
		{
			name:  "invalid ISBN-10 wrong checksum",
			give:  "0306406153",
			valid: false,
		},
		{
			name:  "invalid ISBN-10 wrong checksum with X",
			give:  "0439420891",
			valid: false,
		},

		// Invalid ISBN-10s - wrong length (hits uncovered branches)
		{
			name:  "invalid ISBN-10 too short (9 digits)",
			give:  "030640615",
			valid: false,
		},
		{
			name:  "invalid ISBN-10 too long (11 digits)",
			give:  "03064061522",
			valid: false,
		},
		{
			name:  "invalid ISBN-10 empty string",
			give:  "",
			valid: false,
		},
		{
			name:  "invalid ISBN-10 way too short (3 digits)",
			give:  "123",
			valid: false,
		},
		{
			name:  "invalid ISBN-10 single character",
			give:  "1",
			valid: false,
		},

		// Invalid ISBN-10s - non-numeric characters
		{
			name:  "invalid ISBN-10 contains letters (AB)",
			give:  "03064061AB",
			valid: false,
		},
		{
			name:  "invalid ISBN-10 Y instead of X check digit",
			give:  "043942089Y",
			valid: false,
		},
		{
			name:  "invalid ISBN-10 X in wrong position (not last)",
			give:  "030640615X",
			valid: false,
		},
		{
			name:  "invalid ISBN-10 X at start",
			give:  "X306406152",
			valid: false,
		},
		{
			name:  "invalid ISBN-10 contains space",
			give:  "0306406 52",
			valid: false,
		},
		{
			name:  "invalid ISBN-10 contains hyphen",
			give:  "0-30640615",
			valid: false,
		},
		{
			name:  "invalid ISBN-10 all letters",
			give:  "ABCDEFGHIJ",
			valid: false,
		},

		// Invalid ISBN-10s - special cases
		{
			name:  "invalid ISBN-10 lowercase x in middle position",
			give:  "03064x6152",
			valid: false,
		},
		{
			name:  "valid ISBN-10 all zeros (mathematically valid checksum)",
			give:  "0000000000",
			want:  "0000000000",
			valid: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			isbn, err := identifier.NewISBN(tt.give)
			if err != nil {
				if tt.valid {
					t.Errorf("ISBN-10 found invalid, expected valid: %s", tt.give)
				}
			} else {
				if !tt.valid {
					t.Errorf("ISBN-10 found valid, expected invalid: %s", tt.give)
				}

				got := isbn.String()

				if got != tt.want {
					t.Errorf("unexpected ISBN-10: %s (%q), expected: %s", got, isbn, tt.want)
				}
			}
		})
	}
}

func TestNewISBN13(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		give  string
		want  string
		valid bool
	}{
		// Valid ISBN-13s
		{
			name:  "valid ISBN-13 standard",
			give:  "9780306406157",
			want:  "0306406152",
			valid: true,
		},
		{
			name:  "valid ISBN-13 The Pragmatic Programmer",
			give:  "9780135957059",
			want:  "0135957052",
			valid: true,
		},
		{
			name:  "valid ISBN-13 Clean Code",
			give:  "9780132350884",
			want:  "0132350882",
			valid: true,
		},

		// Invalid ISBN-13s - wrong checksum
		{
			name:  "invalid ISBN-13 wrong checksum (last digit off by 1)",
			give:  "9780306406158",
			valid: false,
		},
		{
			name:  "invalid ISBN-13 wrong checksum (different last digit)",
			give:  "9780135957050",
			valid: false,
		},

		// Invalid ISBN-13s - wrong length (hits uncovered branches)
		{
			name:  "invalid ISBN-13 too short (12 digits)",
			give:  "978030640615",
			valid: false,
		},
		{
			name:  "invalid ISBN-13 too long (14 digits)",
			give:  "97803064061577",
			valid: false,
		},
		{
			name:  "invalid ISBN-13 empty string",
			give:  "",
			valid: false,
		},
		{
			name:  "invalid ISBN-13 way too short (5 digits)",
			give:  "12345",
			valid: false,
		},
		{
			name:  "invalid ISBN-13 single character",
			give:  "1",
			valid: false,
		},

		// Invalid ISBN-13s - non-numeric characters
		{
			name:  "invalid ISBN-13 contains letter A at end",
			give:  "978030640615A",
			valid: false,
		},
		{
			name:  "invalid ISBN-13 contains X in middle",
			give:  "97803064X6157",
			valid: false,
		},
		{
			name:  "invalid ISBN-13 all letters (13 chars)",
			give:  "ABCDEFGHIJKLM",
			valid: false,
		},
		{
			name:  "invalid ISBN-13 contains space",
			give:  "9780306406 57",
			valid: false,
		},
		{
			name:  "invalid ISBN-13 contains hyphen",
			give:  "978-030640615",
			valid: false,
		},
		{
			name:  "invalid ISBN-13 mixed alphanumeric",
			give:  "978ABC0406157",
			valid: false,
		},

		// Invalid ISBN-13s - special cases
		{
			name:  "valid ISBN-13 all zeros (mathematically valid checksum)",
			give:  "0000000000000",
			want:  "0000000000000",
			valid: true,
		},
		{
			name:  "invalid ISBN-13 with incorrect checksum",
			give:  "1234567890123",
			valid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			isbn, err := identifier.NewISBN(tt.give)

			if errors.Is(err, identifier.ErrInvalidISBN) {
				if tt.valid {
					t.Errorf("ISBN-13 found invalid, expected valid: %s", tt.give)
				}

				return
			}

			if err != nil {
				t.Errorf("unexpected error: %s", err)
			} else {
				if !tt.valid {
					t.Errorf("ISBN-13 found valid, expected invalid: %s", tt.give)
				}

				got := isbn.String()

				if got != tt.want {
					t.Errorf("unexpected ISBN-13: %s (%v), expected: %s", got, isbn, tt.want)
				}
			}
		})
	}
}

func TestString(t *testing.T) {
	t.Parallel()

	isbn10 := "0306406152"
	isbn13 := "9780306406157"

	tests := []struct {
		name string
		give string
		want string
	}{
		{
			name: "ISBN-10",
			give: "0306406152",
			want: "0306406152",
		},
		{
			name: "ISBN-10 from 987 ISBN-13",
			give: "9780306406157",
			want: "0306406152",
		},
		{
			name: "inconvertible ISBN-13",
			give: "979-8-886-45174-0",
			want: "9798886451740",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			isbn, err := identifier.NewISBN(tt.give)
			if err != nil {
				t.Errorf("invalid ISBN: %s", tt.give)
			}

			got := isbn.String()
			if got != tt.want {
				t.Errorf("unexpected ISBN string: %s (%v), expected: %s", got, isbn, tt.want)
			}
		})
	}

	isbn, err := identifier.NewISBN(isbn10)
	if err != nil {
		t.Errorf("invalid ISBN: %s", isbn10)
	}

	s := isbn.String()

	if s != isbn10 {
		t.Errorf("Expected ISBN to display as %s, got %s", isbn10, s)
	}

	isbn, err = identifier.NewISBN(isbn13)
	if err != nil {
		t.Errorf("invalid ISBN: %s", isbn13)
	}

	s = isbn.String()

	if s != isbn10 {
		t.Errorf("Expected ISBN to display as %s, got %s", isbn10, s)
	}
}

func TestFormat(t *testing.T) {
	t.Parallel()

	isbn10 := "0306406152"
	isbn13 := "9780306406157"

	isbn, err := identifier.NewISBN(isbn10)
	if err != nil {
		t.Errorf("invalid ISBN: %s", isbn10)
	}

	tests := []struct {
		name string
		give string
		want string
	}{
		{
			name: "ISBN as ISBN-10 string",
			give: "%s",
			want: isbn10,
		},
		{
			name: "ISBN as ISBN-13 string",
			give: "%#s",
			want: isbn13,
		},
		{
			name: "ISBN as ISBN-10 string with width",
			give: "%.04s",
			want: isbn10[0:4],
		},
		{
			name: "ISBN as ISBN-13 string with width",
			give: "%#.04s",
			want: isbn13[0:4],
		},
		{
			name: "ISBN as ISBN-13 default format",
			give: "%v",
			want: isbn13,
		},
		{
			name: "ISBN as Go code",
			give: "%#v",
			want: "\"" + isbn13 + "\"",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := fmt.Sprintf(tt.give, isbn)
			if got != tt.want {
				t.Errorf("unexpected ISBN formatting: %s (%v), expected: %s", got, isbn, tt.want)
			}
		})
	}
}

func TestScanText(t *testing.T) {
	t.Parallel()

	var isbn identifier.ISBN

	if isbn != identifier.EmptyISBN {
		t.Errorf("Expected uninitialized ISBN to match EmptyISBN")
	}

	value := pgtype.Text{
		String: "invalid",
		Valid:  false,
	}

	err := isbn.ScanText(value)
	if err != nil {
		t.Errorf("ScanText error: %s", err)
	}

	if isbn != identifier.EmptyISBN {
		t.Errorf("Expected ISBN to match EmptyISBN after scanning invalid value")
	}

	value = pgtype.Text{
		String: "9780306406157",
		Valid:  true,
	}

	err = isbn.ScanText(value)
	if err != nil {
		t.Errorf("ScanText error: %s", err)
	}

	if isbn.String() != "0306406152" {
		t.Errorf("Expected ISBN to match 0306406152 after scanning valid value")
	}
}

func TestTextValue(t *testing.T) {
	t.Parallel()

	istr := "9780306406157"

	isbn, err := identifier.NewISBN(istr)
	if err != nil {
		t.Errorf("Invalid ISBN: %s: %s", istr, err)
	}

	value, err := isbn.TextValue()
	if err != nil {
		t.Errorf("TextValue failed: %s", err)
	}

	if value.String != istr {
		t.Errorf("TextValue wrong string: %s, expected %s", value.String, istr)
	}

	if !value.Valid {
		t.Errorf("TextValue not valid, expected valid")
	}

	value, err = identifier.EmptyISBN.TextValue()
	if err != nil {
		t.Errorf("TextValue failed: %s", err)
	}

	if value.String != "" {
		t.Errorf("TextValue wrong string: %s, expected empty", value.String)
	}

	if value.Valid {
		t.Errorf("TextValue valid, expected not valid")
	}
}

func TestNormalize(t *testing.T) {
	t.Parallel()

	t.Run("Idempotence", func(t *testing.T) {
		t.Parallel()

		rapid.Check(t, func(t *rapid.T) {
			var (
				input           = rapid.String().Draw(t, "input")
				normalized      = identifier.NormalizeTest(input)
				normalizedTwice = identifier.NormalizeTest(normalized)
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
				normalized = identifier.NormalizeTest(input)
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
				normalized = identifier.NormalizeTest(input)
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
				normalized = identifier.NormalizeTest(input)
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
				normalizedOnce  = identifier.NormalizeTest(input)
				normalizedTwice = identifier.NormalizeTest(normalizedOnce)
				validateOnce    = identifier.ValidateTest(normalizedOnce)
				validateTwice   = identifier.ValidateTest(normalizedTwice)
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
				originalValid   = identifier.ValidateTest(baseISBN)
				normalizedValid = identifier.ValidateTest(identifier.NormalizeTest(input))
			)

			if originalValid && !normalizedValid {
				t.Fatalf("Normalize broke valid ISBN: Validate(%q) = %v, but Validate(Normalize(%q)) = %v (normalized: %q)",
					baseISBN, originalValid, input, normalizedValid, identifier.NormalizeTest(input))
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
				originalValid   = identifier.ValidateTest(baseISBN)
				normalizedValid = identifier.ValidateTest(identifier.NormalizeTest(input))
			)

			if originalValid && !normalizedValid {
				t.Fatalf("Normalize broke valid ISBN: Validate(%q) = %v, but Validate(Normalize(%q)) = %v (normalized: %q)",
					baseISBN, originalValid, input, normalizedValid, identifier.NormalizeTest(input))
			}
		})
	})

	t.Run("AcceptsISBN10WithBothXCasesAfterNormalize", func(t *testing.T) {
		t.Parallel()

		validISBN10WithX := []string{
			"043942089X",
			"155860832X",
		}

		rapid.Check(t, func(t *rapid.T) {
			var (
				baseISBN       = rapid.SampledFrom(validISBN10WithX).Draw(t, "baseISBN")
				lowercaseISBN  = strings.Replace(baseISBN, "X", "x", 1)
				uppercaseValid = identifier.ValidateTest(identifier.NormalizeTest(baseISBN))
				lowercaseValid = identifier.ValidateTest(identifier.NormalizeTest(lowercaseISBN))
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

			if identifier.ValidateTest(input) {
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

			if identifier.ValidateTest(input) {
				t.Fatalf("Validate(%q) = true, expected false for ISBN-13 with non-numeric characters", input)
			}
		})
	})
}
