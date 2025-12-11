// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package storage

import "time"

// Object represents a file in the storage.
type Object struct {
	// LastModified is the last modified time of the object.
	LastModified time.Time

	// Name is the name of the object.
	Name string

	// Path is the path to the object.
	Path string

	// Format is the format or extension of the object.
	Format string

	// Data is the content of the object.
	Data []byte
}
