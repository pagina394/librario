// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package identifier

func ValidateTest(isbn string) bool {
	return validate(isbn)
}

func NormalizeTest(isbn string) string {
	return normalize(isbn)
}
