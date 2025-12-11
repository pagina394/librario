// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package config

import (
	"fmt"
	"strings"

	"git.sr.ht/~jamesponddotco/credential-go"
	"go.cipher.host/cmdkit"
	"go.pagina394.com/librario/internal/key"
	"go.pagina394.com/librario/internal/meta"
)

const (
	// ErrSecretsMissingServiceKey is the error returned when the service
	// key is missing.
	ErrSecretsMissingServiceKey cmdkit.Error = "missing service key"

	// ErrSecretsMissingHardcoverKey is the error returned when the Hardcover.app
	// API key is missing.
	ErrSecretsMissingHardcoverKey cmdkit.Error = "missing Hardcover.app API key"

	// ErrSecretsMissingISBNDBKey is the error returned when the ISBNDB API key
	// is missing.
	ErrSecretsMissingISBNDBKey cmdkit.Error = "missing ISBNDB API key" //nolint:gosec // false positive

	// ErrSecretsMissingGoogleBooksKey is the error returned when the Google
	// Books API key is missing.
	ErrSecretsMissingGoogleBooksKey cmdkit.Error = "missing Google Books API key"

	// ErrSecretsInvalidServiceKey is the error returned when the service
	// key is invalid.
	ErrSecretsInvalidServiceKey cmdkit.Error = "invalid service key; must be at least 64 characters long and start with 'librario_'"

	// ErrSecretsHardcoverKey is the error returned when the Hardcover.app
	// API key cannot be found.
	ErrSecretsHardcoverKey cmdkit.Error = "failed to get Hardcover.app API key"

	// ErrSecretsISBNDBKey is the error returned when the ISBNDB API key
	// cannot be found.
	ErrSecretsISBNDBKey cmdkit.Error = "failed to get ISBNDB API key"

	// ErrSecretsGoogleBooksKey is the error returned when the Google
	// Books API key cannot be found.
	ErrSecretsGoogleBooksKey cmdkit.Error = "failed to get Google Books API key"
)

const defaultSecretsServiceKeyLength int = 64

// Secrets represent the secrets used by the service.
type Secrets struct {
	// ServiceKey is an API key the service can use to protect sensitive
	// routes.
	ServiceKey string

	// HardcoverKey is an API key for the Hardcover.app API.
	HardcoverKey string

	// ISBNDBKey is an API key for the ISBNDB API.
	ISBNDBKey string

	// GoogleBooksKey is an API key for the Google Books API.
	GoogleBooksKey string

	// generatedServiceKey tells the service if Key has been generated
	// automatically.
	generatedServiceKey bool
}

// IsServiceKeyGenerated returns true if the service key was generated
// automatically.
func (s *Secrets) IsServiceKeyGenerated() bool {
	return s.generatedServiceKey
}

// validate validates the secrets configuration.
func (s *Secrets) validate() error {
	if s.ServiceKey == "" {
		return ErrSecretsMissingServiceKey
	}

	if len(s.ServiceKey) < defaultSecretsServiceKeyLength {
		return ErrSecretsInvalidServiceKey
	}

	if !strings.HasPrefix(s.ServiceKey, meta.Name+"_") {
		return ErrSecretsInvalidServiceKey
	}

	if s.HardcoverKey == "" {
		return ErrSecretsMissingHardcoverKey
	}

	if s.ISBNDBKey == "" {
		return ErrSecretsMissingISBNDBKey
	}

	if s.GoogleBooksKey == "" {
		return ErrSecretsMissingGoogleBooksKey
	}

	return nil
}

// setSecrets populates the configuration with the necessary secrets.
func (s *Secrets) setSecrets(store credential.Store) error {
	hardcoverKey, err := store.Get("hardcover")
	if err != nil {
		return fmt.Errorf("%w: %w", ErrSecretsHardcoverKey, err)
	}

	isbndbKey, err := store.Get("isbndb")
	if err != nil {
		return fmt.Errorf("%w: %w", ErrSecretsISBNDBKey, err)
	}

	googleBooksKey, err := store.Get("google-books")
	if err != nil {
		return fmt.Errorf("%w: %w", ErrSecretsGoogleBooksKey, err)
	}

	serviceKey, err := store.Get("key")
	if err != nil {
		serviceKey = key.Generate()

		s.generatedServiceKey = true
	}

	s.HardcoverKey = strings.TrimSpace(hardcoverKey)
	s.ISBNDBKey = strings.TrimSpace(isbndbKey)
	s.GoogleBooksKey = strings.TrimSpace(googleBooksKey)
	s.ServiceKey = strings.TrimSpace(serviceKey)

	return nil
}
