// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package storage

import "context"

// Provider defines a common interface for storing and retrieving data
// from a persistent storage.
type Provider interface {
	// Name returns the human-readable name of the storage provider.
	Name() string

	// Store stores the given data under the given given path and name.
	Store(ctx context.Context, path, name string, data []byte) error

	// Retrieve returns the Object stored under the given path and name.
	Retrieve(ctx context.Context, path, name string) (*Object, error)

	// Delete deletes the Object stored under the given path and name.
	Delete(ctx context.Context, path, name string) error
}
