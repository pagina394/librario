// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package isbn

import "fmt"

const (
	// fnvaOffset64 is the 64-bit FNV-1a offset basis.
	fnvaOffset64 uint64 = 14695981039346656037

	// fnvaPrime64 is the 64-bit FNV-1a prime.
	fnvaPrime64 uint64 = 1099511628211
)

// StoragePath returns a 3-level directory path based on the FNV-1a hash of the
// given ISBN.
//
// The returned path format is "aa/bb/cc" where each segment is a 2-character
// hexadecimal string derived from the ISBN's hash, which should provide
// excellent distribution even with millions of books.
func StoragePath(isbn string) string {
	isbn = Normalize(isbn)

	hash := fnvaOffset64

	for i := range len(isbn) {
		hash ^= uint64(isbn[i])
		hash *= fnvaPrime64
	}

	return fmt.Sprintf("%02x/%02x/%02x",
		byte(hash>>56),
		byte(hash>>48),
		byte(hash>>40),
	)
}
