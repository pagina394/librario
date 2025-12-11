// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package config

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	"git.sr.ht/~jamesponddotco/credential-go"
	"go.cipher.host/cmdkit"
	"go.cipher.host/x/xtime"
	"go.pagina394.com/librario/internal/meta"
)

const (
	// ErrDatabaseMissingUser is the error returned when the database user is
	// missing.
	ErrDatabaseMissingUser cmdkit.Error = "missing database user"

	// ErrDatabaseMissingPassword is the error returned when the database
	// password is missing.
	ErrDatabaseMissingPassword cmdkit.Error = "missing database password"

	// ErrDatabasePassword is the error returned when the database password
	// cannot be found or retrieved.
	ErrDatabasePassword cmdkit.Error = "failed to get database password"
)

// Default database configuration values.
const (
	defaultDatabaseName            = meta.Name
	defaultDatabaseHost            = "localhost"
	defaultDatabasePort            = 5432
	defaultDatabaseMaxConns        = 25
	defaultDatabaseMinConns        = 5
	defaultDatabaseMinIdleConns    = 6
	defaultDatabaseMaxConnLifetime = xtime.Duration(time.Hour)
	defaultDatabaseMaxConnIdleTime = xtime.Duration(30 * time.Minute)
)

// Database represents the database configuration.
type Database struct {
	// Name is the database name.
	Name string `json:"name"`

	// Host is the database host address.
	Host string `json:"host"`

	// User is the database user.
	User string `json:"user"`

	// Password is the database password.
	Password string

	// Port is the database port.
	Port int `json:"port"`

	// MaxConns is the maximum size of the connection pool.
	MaxConns int32 `json:"maxConns"`

	// MinConns is the minimum size of the connection pool.
	MinConns int32 `json:"minConns"`

	// MinIdleConns is the minimum number of idle connections in the pool.
	MinIdleConns int32 `json:"minIdleConns"`

	// MaxConnLifetime is the duration since creation after which a
	// connection will be automatically closed.
	MaxConnLifetime xtime.Duration `json:"maxConnLifetime"`

	// MaxConnIdleTime is the duration after which an idle connection will be
	// automatically closed by the health check.
	MaxConnIdleTime xtime.Duration `json:"maxConnIdleTime"`
}

// DSN returns the database data source name.
func (d *Database) DSN() string {
	uri := &url.URL{
		Scheme: "postgresql",
		User:   url.UserPassword(d.User, d.Password),
		Host:   net.JoinHostPort(d.Host, strconv.Itoa(d.Port)),
		Path:   "/" + d.Name,
	}

	return uri.String()
}

// validate goes through the database configuration and ensures it is valid.
func (d *Database) validate() error {
	if d.User == "" {
		return ErrDatabaseMissingUser
	}

	if d.Password == "" {
		return ErrDatabaseMissingPassword
	}

	return nil
}

// setSecrets populates the configuration with the necessary secrets.
func (d *Database) setSecrets(store credential.Store) error {
	password, err := store.Get("database-password")
	if err != nil {
		return fmt.Errorf("%w: %w", ErrDatabasePassword, err)
	}

	d.Password = strings.TrimSpace(password)

	return nil
}

// setDefaults sets the default values for the database configuration.
func (d *Database) setDefaults() {
	if d.Name == "" {
		d.Name = defaultDatabaseName
	}

	if d.Host == "" {
		d.Host = defaultDatabaseHost
	}

	if d.Port == 0 {
		d.Port = defaultDatabasePort
	}

	if d.MaxConns == 0 {
		d.MaxConns = defaultDatabaseMaxConns
	}

	if d.MinConns == 0 {
		d.MinConns = defaultDatabaseMinConns
	}

	if d.MinIdleConns == 0 {
		d.MinIdleConns = defaultDatabaseMinIdleConns
	}

	if d.MaxConnLifetime == 0 {
		d.MaxConnLifetime = defaultDatabaseMaxConnLifetime
	}

	if d.MaxConnIdleTime == 0 {
		d.MaxConnIdleTime = defaultDatabaseMaxConnIdleTime
	}
}
