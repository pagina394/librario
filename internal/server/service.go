// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package server

import "go.pagina394.com/librario/internal/service"

// Services represents the services that handle application logic for different
// operations of the application.
type Services struct {
	Book   *service.Book
	Health *service.HealthService
}
