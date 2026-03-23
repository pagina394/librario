// SPDX-FileCopyrightText: 2026 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package config

import (
	"fmt"
	"net/url"

	"go.cipher.host/cmdkit"
)

// ErrSourceGoodreadsInvalidProxy is the error returned when the Goodreads
// proxy is invalid.
const ErrSourceGoodreadsInvalidProxy cmdkit.Error = "the provided proxy URL for Goodreads is invalid"

// Default Goodreads source values.
const (
	defaultSourceGoodreadsEnabled  bool = true
	defaultSourceGoodreadsPriority int  = 4
)

// Goodreads represents the Goodreads source.
type Goodreads struct {
	// Proxy is the proxy to use when making requests to Goodreads.
	Proxy string `json:"proxy"`

	// Enabled tells the service whether to use this source.
	Enabled bool `json:"enabled"`

	// Priority is the priority of this source.
	Priority int `json:"priority"`
}

// validate validates the source configuration.
func (s *Goodreads) validate() error {
	_, err := url.Parse(s.Proxy)
	if s.Enabled && err != nil {
		return fmt.Errorf("%w: %w", ErrSourceGoodreadsInvalidProxy, err)
	}

	return nil
}

// setDefaults sets the default values for this source.
func (s *Goodreads) setDefaults() {
	if !s.Enabled {
		s.Enabled = defaultSourceGoodreadsEnabled
	}

	if s.Priority == 0 {
		s.Priority = defaultSourceGoodreadsPriority
	}
}
