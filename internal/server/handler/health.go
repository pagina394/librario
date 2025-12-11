// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package handler

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/bytedance/sonic"
	"go.cipher.host/x/xcrypto/xrand"
	"go.cipher.host/x/xnet/xhttp"
	"go.pagina394.com/librario/internal/service"
	ihttp "go.pagina394.com/librario/internal/xhttp"
)

// HealthHandler is the HTTP handler for the /meta/health endpoint of the API.
type HealthHandler struct {
	logger  *slog.Logger
	service *service.HealthService
}

// NewHealthHandler creates a new HealthHandler instance.
func NewHealthHandler(logger *slog.Logger, srvce *service.HealthService) *HealthHandler {
	return &HealthHandler{
		logger:  logger,
		service: srvce,
	}
}

// ServeHTTP handles HTTP requests for the /meta/health endpoint.
func (h *HealthHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var (
		uuid      xrand.UUID
		requestID = uuid.GenerateV4()
	)

	w.Header().Set(xhttp.HeaderKeyRequestID, requestID)

	var (
		logger = h.logger.With(
			slog.String("request_id", requestID),
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
		)
		reqStartTime = time.Now()
	)

	check := h.service.Check(r.Context())

	response, err := sonic.Marshal(check)
	if err != nil {
		logger.Error("failed to marshal health check response",
			slog.Any("error", err),
			slog.String("duration", time.Since(reqStartTime).String()),
		)

		detailError := xhttp.DetailError{
			Title:     "MARSHAL_ERROR",
			Detail:    "Failed to prepare the response. Please try again later.",
			RequestID: requestID,
			Status:    http.StatusInternalServerError,
		}

		ihttp.WriteErrorResponse(w, logger, detailError)

		return
	}

	w.Header().Set(xhttp.HeaderKeyContentType, xhttp.HeaderValueApplicationJSON)
	w.WriteHeader(http.StatusOK)

	if _, err = w.Write(response); err != nil {
		logger.Error("failed to write response body",
			slog.Any("response", response),
			slog.Any("error", err),
			slog.String("duration", time.Since(reqStartTime).String()),
		)

		return
	}

	logger.Info("request completed successfully",
		slog.String("duration", time.Since(reqStartTime).String()),
	)
}
