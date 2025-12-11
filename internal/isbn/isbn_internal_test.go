// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package isbn

import "testing"

func Test_validateISBN10(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		give string
		want bool
	}{
		// Valid ISBN-10s
		{
			name: "valid ISBN-10 standard",
			give: "0306406152",
			want: true,
		},
		{
			name: "valid ISBN-10 with uppercase X check digit",
			give: "043942089X",
			want: true,
		},
		{
			name: "valid ISBN-10 with lowercase x check digit",
			give: "043942089x",
			want: true,
		},
		{
			name: "valid ISBN-10 The Pragmatic Programmer",
			give: "0135957052",
			want: true,
		},
		{
			name: "valid ISBN-10 with X check digit (second example)",
			give: "155860832X",
			want: true,
		},

		// Invalid ISBN-10s - wrong checksum
		{
			name: "invalid ISBN-10 wrong checksum",
			give: "0306406153",
			want: false,
		},
		{
			name: "invalid ISBN-10 wrong checksum with X",
			give: "0439420891",
			want: false,
		},

		// Invalid ISBN-10s - wrong length (hits uncovered branches)
		{
			name: "invalid ISBN-10 too short (9 digits)",
			give: "030640615",
			want: false,
		},
		{
			name: "invalid ISBN-10 too long (11 digits)",
			give: "03064061522",
			want: false,
		},
		{
			name: "invalid ISBN-10 empty string",
			give: "",
			want: false,
		},
		{
			name: "invalid ISBN-10 way too short (3 digits)",
			give: "123",
			want: false,
		},
		{
			name: "invalid ISBN-10 single character",
			give: "1",
			want: false,
		},

		// Invalid ISBN-10s - non-numeric characters
		{
			name: "invalid ISBN-10 contains letters (AB)",
			give: "03064061AB",
			want: false,
		},
		{
			name: "invalid ISBN-10 Y instead of X check digit",
			give: "043942089Y",
			want: false,
		},
		{
			name: "invalid ISBN-10 X in wrong position (not last)",
			give: "030640615X",
			want: false,
		},
		{
			name: "invalid ISBN-10 X at start",
			give: "X306406152",
			want: false,
		},
		{
			name: "invalid ISBN-10 contains space",
			give: "0306406 52",
			want: false,
		},
		{
			name: "invalid ISBN-10 contains hyphen",
			give: "0-30640615",
			want: false,
		},
		{
			name: "invalid ISBN-10 all letters",
			give: "ABCDEFGHIJ",
			want: false,
		},

		// Invalid ISBN-10s - special cases
		{
			name: "invalid ISBN-10 lowercase x in middle position",
			give: "03064x6152",
			want: false,
		},
		{
			name: "valid ISBN-10 all zeros (mathematically valid checksum)",
			give: "0000000000",
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := validateISBN10(tt.give)

			if got != tt.want {
				t.Errorf("validateISBN10(%q) = %v, want %v", tt.give, got, tt.want)
			}
		})
	}
}

func Test_validateISBN13(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		give string
		want bool
	}{
		// Valid ISBN-13s
		{
			name: "valid ISBN-13 standard",
			give: "9780306406157",
			want: true,
		},
		{
			name: "valid ISBN-13 The Pragmatic Programmer",
			give: "9780135957059",
			want: true,
		},
		{
			name: "valid ISBN-13 Clean Code",
			give: "9780132350884",
			want: true,
		},

		// Invalid ISBN-13s - wrong checksum
		{
			name: "invalid ISBN-13 wrong checksum (last digit off by 1)",
			give: "9780306406158",
			want: false,
		},
		{
			name: "invalid ISBN-13 wrong checksum (different last digit)",
			give: "9780135957050",
			want: false,
		},

		// Invalid ISBN-13s - wrong length (hits uncovered branches)
		{
			name: "invalid ISBN-13 too short (12 digits)",
			give: "978030640615",
			want: false,
		},
		{
			name: "invalid ISBN-13 too long (14 digits)",
			give: "97803064061577",
			want: false,
		},
		{
			name: "invalid ISBN-13 empty string",
			give: "",
			want: false,
		},
		{
			name: "invalid ISBN-13 way too short (5 digits)",
			give: "12345",
			want: false,
		},
		{
			name: "invalid ISBN-13 single character",
			give: "1",
			want: false,
		},

		// Invalid ISBN-13s - non-numeric characters
		{
			name: "invalid ISBN-13 contains letter A at end",
			give: "978030640615A",
			want: false,
		},
		{
			name: "invalid ISBN-13 contains X in middle",
			give: "97803064X6157",
			want: false,
		},
		{
			name: "invalid ISBN-13 all letters (13 chars)",
			give: "ABCDEFGHIJKLM",
			want: false,
		},
		{
			name: "invalid ISBN-13 contains space",
			give: "9780306406 57",
			want: false,
		},
		{
			name: "invalid ISBN-13 contains hyphen",
			give: "978-030640615",
			want: false,
		},
		{
			name: "invalid ISBN-13 mixed alphanumeric",
			give: "978ABC0406157",
			want: false,
		},

		// Invalid ISBN-13s - special cases
		{
			name: "valid ISBN-13 all zeros (mathematically valid checksum)",
			give: "0000000000000",
			want: true,
		},
		{
			name: "invalid ISBN-13 with incorrect checksum",
			give: "1234567890123",
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := validateISBN13(tt.give)

			if got != tt.want {
				t.Errorf("validateISBN13(%q) = %v, want %v", tt.give, got, tt.want)
			}
		})
	}
}
