// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package identifier

import "fmt"

const (
	// fnvaOffset64 is the 64-bit FNV-1a offset basis.
	fnvaOffset64 uint64 = 14695981039346656037

	// fnvaPrime64 is the 64-bit FNV-1a prime.
	fnvaPrime64 uint64 = 1099511628211
)

// StoragePath returns a 3-level directory path based on the FNV-1a hash of the
// given identifier.
//
// The returned path format is "aa/bb/cc" where each segment is a 2-character
// hexadecimal string derived from the ISBN's hash, which should provide
// excellent distribution even with millions of books.
func (i ISBN) StoragePath() string {
	hash := fnvaOffset64

	for j := range len(i) {
		hash ^= uint64(i[j])
		hash *= fnvaPrime64
	}

	return fmt.Sprintf("%02x/%02x/%02x",
		byte(hash>>56),
		byte(hash>>48),
		byte(hash>>40),
	)
}
