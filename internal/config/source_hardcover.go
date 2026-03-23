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

// ErrSourceMissingHardcoverKey is the error returned when the Hardcover.app API
// key is missing.
const ErrSourceMissingHardcoverKey cmdkit.Error = "the Hardcover source is enabled, but no API key was provided"

// Default Hardcover source values.
const (
	defaultSourceHardcoverEnabled  bool = true
	defaultSourceHardcoverPriority int  = 1
)

// Hardcover represents the Hardcover.app source.
type Hardcover struct {
	// Key is the API key for the Hardcover.app API.
	Key string

	// Enabled tells the service whether to use this source.
	Enabled bool `json:"enabled"`

	// Priority is the priority of this source.
	Priority int `json:"priority"`
}

// validate validates the source configuration.
func (s *Hardcover) validate() error {
	if s.Enabled && s.Key == "" {
		return ErrSourceMissingHardcoverKey
	}

	return nil
}

// setSecrets populates the source with the necessary secrets.
func (s *Hardcover) setSecrets(store credential.Store) error {
	key, err := store.Get("hardcover")
	if err != nil {
		return fmt.Errorf("%w", err)
	}

	s.Key = strings.TrimSpace(key)

	return nil
}

// setDefaults sets the default values for this source.
func (s *Hardcover) setDefaults() {
	if !s.Enabled {
		s.Enabled = defaultSourceHardcoverEnabled
	}

	if s.Priority == 0 {
		s.Priority = defaultSourceHardcoverPriority
	}
}
