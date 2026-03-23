// SPDX-FileCopyrightText: 2026 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package config

import (
	"fmt"
	"strings"

	"git.sr.ht/~jamesponddotco/credential-go"
	"go.cipher.host/cmdkit"
)

// ErrSourceMissingGoogleBooksKey is the error returned when the Google Books
// API key is missing.
const ErrSourceMissingGoogleBooksKey cmdkit.Error = "the Google Books source is enabled, but no API key was provided"

// Default Hardcover source values.
const (
	defaultSourceGoogleBooksEnabled  bool = true
	defaultSourceGoogleBooksPriority int  = 3
)

// GoogleBooks represents the Google Books source.
type GoogleBooks struct {
	// Key is the API key for the Google Books API.
	Key string

	// Enabled tells the service whether to use this source.
	Enabled bool `json:"enabled"`

	// Priority is the priority of this source.
	Priority int `json:"priority"`
}

// validate validates the source configuration.
func (s *GoogleBooks) validate() error {
	if s.Enabled && s.Key == "" {
		return ErrSourceMissingGoogleBooksKey
	}

	return nil
}

// setSecrets populates the source with the necessary secrets.
func (s *GoogleBooks) setSecrets(store credential.Store) error {
	key, err := store.Get("google-books")
	if err != nil {
		return fmt.Errorf("%w", err)
	}

	s.Key = strings.TrimSpace(key)

	return nil
}

// setDefaults sets the default values for this source.
func (s *GoogleBooks) setDefaults() {
	if !s.Enabled {
		s.Enabled = defaultSourceGoogleBooksEnabled
	}

	if s.Priority == 0 {
		s.Priority = defaultSourceGoogleBooksPriority
	}
}
