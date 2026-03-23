// SPDX-FileCopyrightText: 2026 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package config

import (
	"fmt"
	"net/url"
	"strings"

	"git.sr.ht/~jamesponddotco/credential-go"
	"go.cipher.host/cmdkit"
)

const (
	// ErrSourceMissingISBNDBKey is the error returned when the ISBNDB API key
	// is missing.
	ErrSourceMissingISBNDBKey cmdkit.Error = "the ISBNDB source is enabled, but no API key was provided"

	// ErrSourceMissingISBNDBBaseURL is the error returned when the base URL is
	// missing.
	ErrSourceMissingISBNDBBaseURL cmdkit.Error = "the ISBNDB source is enabled, but no base URL was provided"

	// ErrSourceISBNDBInvalidBaseURL is the error returned when the base URL is
	// invalid.
	ErrSourceISBNDBInvalidBaseURL cmdkit.Error = "the provided base URL for ISBNDB is invalid"
)

// Default ISBNDB source values.
const (
	defaultSourceISBNDBBaseURL  string = "https://api2.isbndb.com"
	defaultSourceISBNDBEnabled  bool   = true
	defaultSourceISBNDBPriority int    = 2
)

// ISBNDB represents the ISBNDB source.
type ISBNDB struct {
	// Key is the API key for the ISBNDB API.
	Key string

	// BaseURL is the base URL for the ISBNDB API.
	BaseURL string `json:"baseURL"`

	// Enabled tells the service whether to use this source.
	Enabled bool `json:"enabled"`

	// Priority is the priority of this source.
	Priority int `json:"priority"`
}

// validate validates the source configuration.
func (s *ISBNDB) validate() error {
	if s.Enabled && s.Key == "" {
		return ErrSourceMissingISBNDBKey
	}

	if s.Enabled && s.BaseURL == "" {
		return ErrSourceMissingISBNDBBaseURL
	}

	if _, err := url.Parse(s.BaseURL); s.Enabled && err != nil {
		return fmt.Errorf("%w: %w", ErrSourceISBNDBInvalidBaseURL, err)
	}

	return nil
}

// setSecrets populates the source with the necessary secrets.
func (s *ISBNDB) setSecrets(store credential.Store) error {
	key, err := store.Get("isbndb")
	if err != nil {
		return fmt.Errorf("%w", err)
	}

	s.Key = strings.TrimSpace(key)

	return nil
}

// setDefaults sets the default values for this source.
func (s *ISBNDB) setDefaults() {
	if !s.Enabled {
		s.Enabled = defaultSourceISBNDBEnabled
	}

	if s.Priority == 0 {
		s.Priority = defaultSourceISBNDBPriority
	}

	if s.BaseURL == "" {
		s.BaseURL = defaultSourceISBNDBBaseURL
	}
}
