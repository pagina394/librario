// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package config

import (
	"net/mail"
	"net/url"

	"go.cipher.host/cmdkit"
	"go.pagina394.com/librario/internal/meta"
)

const (
	// ErrServiceInvalidContact is the error returned when the contact information is invalid.
	ErrServiceInvalidContact cmdkit.Error = "invalid contact information"

	// ErrServiceInvalidBaseURL is the error returned when the base URL is invalid.
	ErrServiceInvalidBaseURL cmdkit.Error = "invalid base URL"

	// ErrServiceInvalidHomepage is the error returned when the homepage URL is invalid.
	ErrServiceInvalidHomepage cmdkit.Error = "invalid homepage URL"
)

// Default service configuration values.
const (
	defaultServiceName     = meta.Name
	defaultServiceBaseURL  = meta.BaseURL
	defaultServiceContact  = meta.Contact
	defaultServiceHomepage = meta.Homepage
)

// Service represents the service configuration.
type Service struct {
	// Name is the name of the service.
	Name string `json:"name"`

	// BaseURL is the base URL for the service.
	BaseURL string `json:"baseURL"`

	// Contact is the contact information for the service.
	Contact string `json:"contact"`

	// Homepage is the link to the service's homepage.
	Homepage string `json:"homepage"`
}

// validate validates the service configuration.
func (s *Service) validate() error {
	if _, err := url.Parse(s.BaseURL); err != nil {
		return ErrServiceInvalidBaseURL
	}

	if _, err := mail.ParseAddress(s.Contact); err != nil {
		return ErrServiceInvalidContact
	}

	if _, err := url.Parse(s.Homepage); err != nil {
		return ErrServiceInvalidHomepage
	}

	return nil
}

// setDefaults sets the default values for the service configuration.
func (s *Service) setDefaults() {
	if s.Name == "" {
		s.Name = defaultServiceName
	}

	if s.BaseURL == "" {
		s.BaseURL = defaultServiceBaseURL
	}

	if s.Contact == "" {
		s.Contact = defaultServiceContact
	}

	if s.Homepage == "" {
		s.Homepage = defaultServiceHomepage
	}
}
