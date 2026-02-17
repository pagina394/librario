// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

// Package config implements the configuration logic for the service.
package config

import (
	"fmt"
	"os"

	"git.sr.ht/~jamesponddotco/credential-go"
	"github.com/bytedance/sonic"
	"go.cipher.host/cmdkit"
	"go.pagina394.com/librario/internal/meta"
)

const (
	// ErrInvalidConfigFile is the error returned when the configuration file is
	// invalid for whatever reason.
	ErrInvalidConfigFile cmdkit.Error = "invalid configuration file"

	// ErrConfigMissingService is the error returned when the service
	// configuration is missing.
	ErrConfigMissingService cmdkit.Error = "missing service configuration"

	// ErrConfigMissingServer is the error returned when the server
	// configuration is missing.
	ErrConfigMissingServer cmdkit.Error = "missing server configuration"

	// ErrConfigMissingDatabase is the error returned when the database
	// configuration is missing.
	ErrConfigMissingDatabase cmdkit.Error = "missing database configuration"

	// ErrConfigMissingStorage is the error returned when the storage
	// configuration is missing.
	ErrConfigMissingStorage cmdkit.Error = "missing storage configuration"

	// ErrConfigMissingSources is the error returned when the sources
	// configuration is missing.
	ErrConfigMissingSources cmdkit.Error = "missing sources configuration"
)

// DefaultConfigLocation is the default location for the configuration file.
const DefaultConfigLocation = "/etc/" + meta.Name + "/config.json"

// Config represents the configuration for the service.
type Config struct {
	// Service is the service configuration.
	Service *Service `json:"service"`

	// Server is the server configuration.
	Server *Server `json:"server"`

	// Database is the database configuration.
	Database *Database `json:"database"`

	// Storage is the storage configuration.
	Storage *Storage `json:"storage"`

	// Sources is the source configuration.
	Sources *Source `json:"sources"`
}

// Load loads the configuration from the given path.
func Load(path string) (*Config, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidConfigFile, err)
	}

	cfg := &Config{
		Service:  &Service{},
		Server:   &Server{},
		Database: &Database{},
		Storage:  &Storage{},
		Sources: &Source{
			Hardcover:   &Hardcover{},
			ISBNDB:      &ISBNDB{},
			GoogleBooks: &GoogleBooks{},
			Goodreads:   &Goodreads{},
		},
	}

	cfg.setDefaults()

	if err = sonic.Unmarshal(file, cfg); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidConfigFile, err)
	}

	if err = cfg.setSecrets(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidConfigFile, err)
	}

	if err = cfg.validate(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidConfigFile, err)
	}

	return cfg, nil
}

// validate goes through the configuration and ensures it is valid.
func (c *Config) validate() error {
	if c.Service == nil {
		return ErrConfigMissingService
	}

	if err := c.Service.validate(); err != nil {
		return fmt.Errorf("%w", err)
	}

	if c.Server == nil {
		return ErrConfigMissingServer
	}

	if err := c.Server.validate(); err != nil {
		return fmt.Errorf("%w", err)
	}

	if c.Database == nil {
		return ErrConfigMissingDatabase
	}

	if err := c.Database.validate(); err != nil {
		return fmt.Errorf("%w", err)
	}

	if c.Storage == nil {
		return ErrConfigMissingStorage
	}

	if err := c.Storage.validate(); err != nil {
		return fmt.Errorf("%w", err)
	}

	if c.Sources == nil {
		return ErrConfigMissingSources
	}

	if err := c.Sources.validate(); err != nil {
		return fmt.Errorf("%w", err)
	}

	return nil
}

// setSecrets populates the configuration with the given secrets.
func (c *Config) setSecrets() error {
	store, err := credential.Open(meta.Name)
	if err != nil {
		return fmt.Errorf("%w", err)
	}

	c.Service.setSecrets(store)

	if err = c.Server.setSecrets(store); err != nil {
		return fmt.Errorf("%w", err)
	}

	if err = c.Database.setSecrets(store); err != nil {
		return fmt.Errorf("%w", err)
	}

	if err = c.Sources.setSecrets(store); err != nil {
		return fmt.Errorf("%w", err)
	}

	return nil
}

// setDefaults populates the configuration with the default values.
func (c *Config) setDefaults() {
	c.Service.setDefaults()
	c.Server.setDefaults()
	c.Database.setDefaults()
	c.Storage.setDefaults()
	c.Sources.setDefaults()
}
