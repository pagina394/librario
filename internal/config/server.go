// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package config

import (
	"fmt"
	"time"

	"git.sr.ht/~jamesponddotco/credential-go"
	"go.cipher.host/cmdkit"
	"go.cipher.host/x/xerrors"
	"go.cipher.host/x/xtime"
	"go.pagina394.com/librario/internal/meta"
)

const (
	// ErrServerMissingTLSCertificate is the error returned when the TLS certificate is missing.
	ErrServerMissingTLSCertificate xerrors.Error = "missing TLS certificate"

	// ErrServerMissingTLSKey is the error returned when the TLS key is missing.
	ErrServerMissingTLSKey xerrors.Error = "missing TLS key"

	// ErrServerMissingTLSConfig is the error returned when the TLS configuration is missing.
	ErrServerMissingTLSConfig xerrors.Error = "missing TLS configuration"

	// ErrCacheInvalidCapacity is returned when the cache capacity is invalid.
	ErrCacheInvalidCapacity cmdkit.Error = "cache capacity must be greater than zero when caching is enabled"
)

// Default server configuration values.
const (
	defaultServerCacheEnabled  bool   = true
	defaultServerCacheCapacity int    = 10000
	defaultServerAddress       string = ":1984"
	defaultServerPID           string = "/var/run/" + meta.Name + "/" + meta.Name + ".pid"
	defaultServerReadTimeout          = xtime.Duration(5 * time.Second)
	defaultServerWriteTimeout         = xtime.Duration(10 * time.Second)
	defaultServerIdleTimeout          = xtime.Duration(30 * time.Second)
)

// TLS represents the TLS configuration.
type TLS struct {
	// Certificate is the path to the TLS certificate.
	Certificate []byte

	// Key is the path to the TLS key.
	Key []byte
}

// Cache represents the cache configuration.
type Cache struct {
	// Enabled determines whether response caching is active.
	Enabled bool `json:"enabled"`

	// Capacity is the maximum number of items the cache can hold.
	Capacity int `json:"capacity"`
}

// Server represents the basic server configuration.
type Server struct {
	// TLS is the TLS configuration.
	TLS *TLS

	// Cache is the response cache configuration.
	Cache *Cache `json:"cache"`

	// Address is the address to listen on.
	Address string `json:"address"`

	// PID is the path to the PID file.
	PID string `json:"pid"`

	// ReadTimeout is the read timeout for the server.
	ReadTimeout xtime.Duration `json:"readTimeout"`

	// WriteTimeout is the write timeout for the server.
	WriteTimeout xtime.Duration `json:"writeTimeout"`

	// IdleTimeout is the idle timeout for the server.
	IdleTimeout xtime.Duration `json:"idleTimeout"`
}

// validate validates the server configuration.
func (s *Server) validate() error {
	if s.TLS != nil {
		if s.TLS.Certificate == nil {
			return ErrServerMissingTLSCertificate
		}

		if s.TLS.Key == nil {
			return ErrServerMissingTLSKey
		}
	}

	if s.TLS == nil {
		return ErrServerMissingTLSConfig
	}

	if s.Cache != nil && s.Cache.Enabled && s.Cache.Capacity <= 0 {
		return ErrCacheInvalidCapacity
	}

	return nil
}

// setSecrets populates the configuration with the necessary secrets.
func (s *Server) setSecrets(store credential.Store) error {
	certificate, err := store.GetBytes("tlscertificate")
	if err != nil {
		return fmt.Errorf("%w", err)
	}

	key, err := store.GetBytes("tlskey")
	if err != nil {
		return fmt.Errorf("%w", err)
	}

	s.TLS = &TLS{
		Certificate: certificate,
		Key:         key,
	}

	return nil
}

// setDefaults sets the default values for the server configuration.
func (s *Server) setDefaults() {
	if s.Address == "" {
		s.Address = defaultServerAddress
	}

	if s.PID == "" {
		s.PID = defaultServerPID
	}

	if s.ReadTimeout == 0 {
		s.ReadTimeout = defaultServerReadTimeout
	}

	if s.WriteTimeout == 0 {
		s.WriteTimeout = defaultServerWriteTimeout
	}

	if s.IdleTimeout == 0 {
		s.IdleTimeout = defaultServerIdleTimeout
	}

	if s.Cache == nil {
		s.Cache = &Cache{
			Enabled:  defaultServerCacheEnabled,
			Capacity: defaultServerCacheCapacity,
		}
	}
}
