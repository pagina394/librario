// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

// Package isbn provides functions and utilities for working with International
// Standard Book Number (ISBN) identifiers.
package isbn

import (
	"strings"

	"go.cipher.host/x/xerrors"
)

const (
	// ErrInvalidISBN is returned when an invalid ISBN identifier is provided.
	ErrInvalidISBN xerrors.Error = "invalid ISBN identifier"
)

// Normalize removes hyphens and spaces from a given ISBN identifier and
// converts any lowercase 'x' to uppercase 'X' (for ISBN-10 check digits).
func Normalize(isbn string) string {
	isbn = strings.ReplaceAll(isbn, "-", "")
	isbn = strings.ReplaceAll(isbn, " ", "")
	isbn = strings.ReplaceAll(isbn, "x", "X")
	isbn = strings.TrimSpace(isbn)

	return isbn
}

// Validate validates an ISBN-10 or an ISBN-13 identifier using the modulo 11
// checksum algorithm for ISBN-10 identifiers and the modulo 10 checksum for
// ISBN-13 identifiers.
func Validate(isbn string) bool {
	isbn = Normalize(isbn)

	if len(isbn) == 10 {
		return validateISBN10(isbn)
	}

	return validateISBN13(isbn)
}

// validateISBN10 validates an ISBN-10 identifier using the modulo 11 checksum
// algorithm.
func validateISBN10(isbn string) bool {
	if len(isbn) != 10 {
		return false
	}

	var (
		digits     [10]byte
		digitCount = 0
	)

	for i := 0; i < len(isbn) && digitCount < len(digits); i++ {
		char := isbn[i]

		// Last digit can be 'X' (representing 10)
		if digitCount == 9 && (char == 'X' || char == 'x') {
			if digitCount < len(digits) {
				digits[digitCount] = 10
			}

			digitCount++

			break
		}

		if char < '0' || char > '9' {
			return false
		}

		if digitCount < len(digits) {
			digits[digitCount] = char - '0'
		}

		digitCount++
	}

	if digitCount != 10 {
		return false
	}

	sum := 0

	for i := range digits {
		sum += int(digits[i]) * (10 - i)
	}

	return sum%11 == 0
}

// validateISBN13 validates an ISBN-13 identifier using the modulo 10 checksum
// algorithm.
func validateISBN13(isbn string) bool {
	if len(isbn) != 13 {
		return false
	}

	var (
		digits     [13]byte
		digitCount = 0
	)

	for i := 0; i < len(isbn) && digitCount < len(digits); i++ {
		char := isbn[i]

		if char < '0' || char > '9' {
			return false
		}

		if digitCount < len(digits) {
			digits[digitCount] = char - '0'
		}

		digitCount++
	}

	if digitCount != 13 {
		return false
	}

	sum := 0

	for i := range digits {
		weight := 1

		if i%2 == 1 {
			weight = 3
		}

		sum += int(digits[i]) * weight
	}

	return sum%10 == 0
}
