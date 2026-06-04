// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

// Package identifier provides functions and utilities for working with International
// Standard Book Numbers (ISBN) and similar identifiers.
package identifier

import (
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	"go.cipher.host/x/xerrors"
)

const (
	// ErrInvalidISBN is returned when an invalid ISBN identifier is provided.
	ErrInvalidISBN xerrors.Error = "invalid ISBN identifier"

	// EmptyISBN is the zero value ISBN.
	EmptyISBN ISBN = ISBN("")
)

// ISBN represents a valid, normalized ISBN, either 10 or 13.
//
// Internally, it is always represented as ISBN-13, using the 978 prefix if
// applicable. However, ISBN implements [fmt.Stringer] and [fmt.Formatter] so
// that an ISBN-10 is output if possible for [ISBN.String()] and [fmt.Printf]
// invocations using `%s`. Use `%#s` instead to always print the internal
// ISBN-13 representation.
type ISBN string

var (
	_ fmt.Stringer       = (*ISBN)(nil)
	_ fmt.Formatter      = (*ISBN)(nil)
	_ pgtype.TextScanner = (*ISBN)(nil)
	_ pgtype.TextValuer  = (*ISBN)(nil)
)

// NewISBN returns a new [ISBN] or [ErrInvalidISBN] if the input is not a valid
// ISBN.
func NewISBN(isbn string) (ISBN, error) {
	isbn = normalize(isbn)
	if !validate(isbn) {
		return ISBN(""), ErrInvalidISBN
	}

	return ISBN(convertToISBN13(isbn)), nil
}

// String implements the [fmt.Stringer] interface.
func (i ISBN) String() string {
	if len(i) == 13 && strings.HasPrefix(string(i), "978") {
		isbn10 := string(i)[3:13]
		return isbn10[0:9] + string(checksumISBN10(isbn10))
	}

	return string(i)
}

// Format implements the [fmt.Formatter] interface.
func (i ISBN) Format(f fmt.State, verb rune) {
	fs := fmt.FormatString(f, verb)
	if verb == 's' && !f.Flag('#') {
		fmt.Fprintf(f, fs, i.String())
	} else {
		fmt.Fprintf(f, fs, string(i))
	}
}

// TextValue implements the [pgtype.TextValuer] interface.
func (i ISBN) TextValue() (pgtype.Text, error) {
	str := string(i)

	return pgtype.Text{
		String: str,
		Valid:  str != "",
	}, nil
}

// ScanText implements the [pgtype.TextScanner] interface.
func (i *ISBN) ScanText(v pgtype.Text) error {
	var err error

	if v.Valid {
		*i, err = NewISBN(v.String)
	}

	return err
}

// normalize removes hyphens and spaces from a given ISBN identifier and
// converts any lowercase 'x' to uppercase 'X' (for ISBN-10 check digits).
func normalize(isbn string) string {
	r := strings.NewReplacer("-", "", " ", "", "x", "X")
	isbn = r.Replace(isbn)

	return strings.TrimSpace(isbn)
}

// validate validates an ISBN-10 or an ISBN-13 identifier using the modulo 11
// checksum algorithm for ISBN-10 identifiers and the modulo 10 checksum for
// ISBN-13 identifiers. Returns true if the input is a valid, normalized ISBN.
func validate(isbn string) bool {
	if len(isbn) == 10 {
		return validateISBN10(isbn)
	}

	return validateISBN13(isbn)
}

// validateISBN10 validates an ISBN-10 identifier using the modulo 11 checksum
// algorithm. Returns true if the input is a valid, normalized ISBN-10.
func validateISBN10(isbn string) bool {
	check := checksumISBN10(isbn)
	if check == 0 {
		return false
	}

	return check == isbn[9]
}

func checksumISBN10(isbn string) byte {
	if len(isbn) != 10 {
		return 0
	}

	var sum int

	for i := range 9 {
		char := isbn[i]
		if char < '0' || char > '9' {
			return 0
		}

		sum += (10 - i) * (int(char) - '0')
	}

	result := '0' + byte(11-(sum%11))%11

	if result == ':' {
		result = 'X'
	}

	return result
}

// validateISBN13 validates an ISBN-13 identifier using the modulo 10 checksum
// algorithm. Returns true if the input is a valid, normalized ISBN-13.
func validateISBN13(isbn string) bool {
	check := checksumISBN13(isbn)
	if check == 0 {
		return false
	}

	return check == isbn[12]
}

func checksumISBN13(isbn string) byte {
	if len(isbn) != 13 {
		return 0
	}

	var sum int

	for i := range 12 {
		char := isbn[i]
		if char < '0' || char > '9' {
			return 0
		}

		weight := 1
		if i%2 == 1 {
			weight = 3
		}

		sum += (int(char) - '0') * weight
	}

	return '0' + byte(10-(sum%10))%10
}

// convertToISBN13 converts a _valid_ ISBN10 to ISBN13 by prepending 978 and
// recalculating the checksum. If the argument is already an ISBN13 it is
// returned unmodified (and unchecked). If the argument is an invalid ISBN10 the
// result is undefined (and potentially an empty string).
func convertToISBN13(isbn string) string {
	if len(isbn) == 13 {
		return isbn
	}

	if len(isbn) != 10 {
		return ""
	}

	result := "978" + isbn

	return fmt.Sprintf("%s%c", result[0:12], checksumISBN13(result))
}
