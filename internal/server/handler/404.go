// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package handler

import (
	"log/slog"
	"net/http"

	"go.cipher.host/x/xcrypto/xrand"
	"go.cipher.host/x/xnet/xhttp"
	ihttp "go.pagina394.com/librario/internal/xhttp"
)

// NotFoundHandler is the HTTP handler for any endpoint of the API that does not
// exist.
type NotFoundHandler struct {
	logger *slog.Logger
}

// NewNotFoundHandler creates a new NotFoundHandler instance.
func NewNotFoundHandler(logger *slog.Logger) *NotFoundHandler {
	return &NotFoundHandler{
		logger: logger,
	}
}

// ServeHTTP handles HTTP requests for endpoints that do not exist.
func (h *NotFoundHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var (
		uuid      xrand.UUID
		requestID = uuid.GenerateV4()
	)

	w.Header().Set(xhttp.HeaderKeyRequestID, requestID)

	logger := h.logger.With(
		slog.String("request_id", requestID),
		slog.String("method", r.Method),
		slog.String("path", r.URL.Path),
	)

	logger.Info("request to non-existent endpoint")

	detailError := xhttp.DetailError{
		Title:     "Not Found",
		Detail:    "The requested endpoint does not exist.",
		RequestID: requestID,
		Status:    http.StatusNotFound,
	}

	ihttp.WriteErrorResponse(w, logger, detailError)
}
