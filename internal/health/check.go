// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package health

// Possible values for the Result.Status field.
const (
	StatusOK      string = "ok"
	StatusWarning string = "warning"
	StatusFailed  string = "failed"
	StatusCrashed string = "crashed"
	StatusSkipped string = "skipped"
)

// Result represents the result of a health check.
type Result struct {
	Name    string `json:"name"`
	Label   string `json:"label"`
	Status  string `json:"status"`
	Message string `json:"notificationMessage,omitzero"`
	Summary string `json:"shortSummary"`
}

// Check represents the health status of the service and its dependencies.
type Check struct {
	CheckResults []Result `json:"checkResults"`
	FinishedAt   int64    `json:"finishedAt"`
}
