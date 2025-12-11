// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package database

import (
	"embed"
	"errors"
	"fmt"
	"log/slog"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// MigrationManager handles database migrations.
type MigrationManager struct {
	migrate *migrate.Migrate
	logger  *slog.Logger
}

// NewMigrationManager creates a new migration manager.
func NewMigrationManager(logger *slog.Logger, pool *pgxpool.Pool) (*MigrationManager, error) {
	db := stdlib.OpenDBFromPool(pool)

	driver, err := postgres.WithInstance(db, &postgres.Config{
		MigrationsTable: "schema_migrations",
	})
	if err != nil {
		return nil, fmt.Errorf("creating postgres driver: %w", err)
	}

	sourceDriver, err := iofs.New(migrationsFS, "migrations")
	if err != nil {
		return nil, fmt.Errorf("creating source driver: %w", err)
	}

	manager, err := migrate.NewWithInstance("iofs", sourceDriver, "postgres", driver)
	if err != nil {
		return nil, fmt.Errorf("creating migrate instance: %w", err)
	}

	return &MigrationManager{
		migrate: manager,
		logger:  logger,
	}, nil
}

// Close closes the migration manager.
func (mm *MigrationManager) Close() error {
	sourceErr, dbErr := mm.migrate.Close()
	if sourceErr != nil {
		return fmt.Errorf("closing source: %w", sourceErr)
	}

	if dbErr != nil {
		return fmt.Errorf("closing database: %w", dbErr)
	}

	return nil
}

// Up runs all available migrations.
func (mm *MigrationManager) Up() error {
	mm.logger.Info("running database migrations")

	if err := mm.migrate.Up(); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			mm.logger.Info("database schema is up to date")

			return nil
		}

		return fmt.Errorf("running migrations: %w", err)
	}

	version, dirty, err := mm.migrate.Version()
	if err != nil {
		return fmt.Errorf("getting migration version: %w", err)
	}

	mm.logger.Info("migrations completed successfully",
		slog.Uint64("version", uint64(version)),
		slog.Bool("dirty", dirty),
	)

	return nil
}

// Down rolls back the last migration.
func (mm *MigrationManager) Down() error {
	mm.logger.Info("rolling back last migration")

	if err := mm.migrate.Down(); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			mm.logger.Info("no migrations to roll back")

			return nil
		}

		return fmt.Errorf("rolling back migration: %w", err)
	}

	mm.logger.Info("rollback completed successfully")

	return nil
}

// Version returns the current migration version.
func (mm *MigrationManager) Version() (uint, bool, error) { //nolint:gocritic // named returns go against the style guide
	version, dirty, err := mm.migrate.Version()
	if err != nil {
		return 0, false, fmt.Errorf("getting migration version: %w", err)
	}

	return version, dirty, nil
}
