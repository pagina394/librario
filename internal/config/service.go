// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package config

import (
	"net/mail"
	"net/url"
	"strings"

	"git.sr.ht/~jamesponddotco/credential-go"
	"go.cipher.host/cmdkit"
	"go.pagina394.com/librario/internal/key"
	"go.pagina394.com/librario/internal/meta"
)

const (
	// ErrServiceMissingServiceKey is the error returned when the service key is
	// missing.
	ErrServiceMissingServiceKey cmdkit.Error = "missing service key"

	// ErrServiceInvalidContact is the error returned when the contact information is invalid.
	ErrServiceInvalidContact cmdkit.Error = "invalid contact information"

	// ErrServiceInvalidBaseURL is the error returned when the base URL is invalid.
	ErrServiceInvalidBaseURL cmdkit.Error = "invalid base URL"

	// ErrServiceInvalidHomepage is the error returned when the homepage URL is invalid.
	ErrServiceInvalidHomepage cmdkit.Error = "invalid homepage URL"

	// ErrServiceInvalidServiceKey is the error returned when the service key is
	// invalid.
	ErrServiceInvalidServiceKey cmdkit.Error = "invalid service key; must be at least 64 characters long and start with 'librario_'"
)

// Default service configuration values.
const (
	defaultServiceName                 = meta.Name
	defaultServiceBaseURL              = meta.BaseURL
	defaultServiceContact              = meta.Contact
	defaultServiceHomepage             = meta.Homepage
	defaultServiceServiceKeyLength int = 64
)

// Service represents the service configuration.
type Service struct {
	// ServiceKey is an API key the service can use to protect sensitive routes.
	ServiceKey string

	// Name is the name of the service.
	Name string `json:"name"`

	// BaseURL is the base URL for the service.
	BaseURL string `json:"baseURL"`

	// Contact is the contact information for the service.
	Contact string `json:"contact"`

	// Homepage is the link to the service's homepage.
	Homepage string `json:"homepage"`

	// generatedServiceKey tells the service if Key has been generated
	// automatically.
	generatedServiceKey bool
}

// IsServiceKeyGenerated returns true if the service key was generated
// automatically.
func (s *Service) IsServiceKeyGenerated() bool {
	return s.generatedServiceKey
}

// validate validates the service configuration.
func (s *Service) validate() error {
	if s.ServiceKey == "" {
		return ErrServiceMissingServiceKey
	}

	if len(s.ServiceKey) < defaultServiceServiceKeyLength {
		return ErrServiceInvalidServiceKey
	}

	if !strings.HasPrefix(s.ServiceKey, meta.Name+"_") {
		return ErrServiceInvalidServiceKey
	}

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

// setSecrets populates the configuration with the necessary secrets.
func (s *Service) setSecrets(store credential.Store) {
	serviceKey, err := store.Get("key")
	if err != nil {
		serviceKey = key.Generate()

		s.generatedServiceKey = true
	}

	s.ServiceKey = strings.TrimSpace(serviceKey)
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
