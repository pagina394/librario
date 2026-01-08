// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package service

import (
	"context"
	"log/slog"
	"time"

	"go.pagina394.com/librario/internal/database"
	"go.pagina394.com/librario/internal/health"
)

// HealthService provides application logic for health check operations.
type HealthService struct {
	db     *database.DB
	logger *slog.Logger
}

// NewHealthService returns a new HealthService instance.
func NewHealthService(logger *slog.Logger, db *database.DB) *HealthService {
	return &HealthService{
		db: db,
		logger: logger.With(
			slog.String("component", "HealthService"),
		),
	}
}

// Check performs a health check.
func (s *HealthService) Check(ctx context.Context) *health.Check {
	checkResults := make([]health.Result, 0, 1)

	checkResults = append(checkResults, s.checkDatabase(ctx))

	return &health.Check{
		FinishedAt:   time.Now().Unix(),
		CheckResults: checkResults,
	}
}

// checkDatabase performs a database health check.
func (s *HealthService) checkDatabase(ctx context.Context) health.Result {
	if err := s.db.Ping(ctx); err != nil {
		s.logger.Error(
			"failed to connect to the database",
			slog.Any("error", err),
		)

		return health.Result{
			Name:    "Database",
			Label:   "Database Status",
			Status:  health.StatusFailed,
			Message: "Failed to connect to the database with error: " + err.Error(),
			Summary: err.Error(),
		}
	}

	return health.Result{
		Name:    "Database",
		Label:   "Database Status",
		Status:  health.StatusOK,
		Summary: "All was well.",
	}
}
