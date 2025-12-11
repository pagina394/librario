// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package handler

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"go.cipher.host/x/xcrypto/xrand"
	"go.cipher.host/x/xnet/xhttp"
	"go.pagina394.com/librario/internal/isbn"
	"go.pagina394.com/librario/internal/storage"
	ihttp "go.pagina394.com/librario/internal/xhttp"
)

// CoverHandler is the HTTP handler for the /book/$ISBN/cover endpoint.
type CoverHandler struct {
	logger          *slog.Logger
	storageProvider storage.Provider
}

// NewCoverHandler creates a new CoverHandler instance.
func NewCoverHandler(logger *slog.Logger, storageProvider storage.Provider) *CoverHandler {
	return &CoverHandler{
		logger:          logger,
		storageProvider: storageProvider,
	}
}

// ServeHTTP handles HTTP requests for the /book/$ISBN/cover endpoint.
func (h *CoverHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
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
		identifier   = r.PathValue("identifier")
	)

	logger = logger.With(
		slog.String("isbn_raw", identifier),
	)

	identifier = isbn.Normalize(identifier)

	logger = logger.With(
		slog.String("isbn_normalized", identifier),
	)

	if !isbn.Validate(identifier) {
		logger.Warn("invalid ISBN provided",
			slog.String("duration", time.Since(reqStartTime).String()),
		)

		detailError := xhttp.DetailError{
			Title:     "INVALID_ISBN",
			Detail:    "The ISBN identifier provided is invalid. Please provide a valid ISBN-10 or ISBN-13.",
			RequestID: requestID,
			Status:    http.StatusBadRequest,
		}

		ihttp.WriteErrorResponse(w, logger, detailError)

		return
	}

	var (
		coverPath = "covers/" + isbn.StoragePath(identifier)
		coverName = identifier + ".jpg"
	)

	cover, err := h.storageProvider.Retrieve(r.Context(), coverPath, coverName)
	if err != nil {
		logger.Error("failed to retrieve cover",
			slog.Any("error", err),
			slog.String("duration", time.Since(reqStartTime).String()),
		)

		detailError := xhttp.DetailError{
			Title:     "COVER_NOT_FOUND",
			Detail:    "The cover for the book was not found.",
			RequestID: requestID,
			Status:    http.StatusNotFound,
		}

		ihttp.WriteErrorResponse(w, logger, detailError)

		return
	}

	w.Header().Set(xhttp.HeaderKeyContentType, "image/jpeg")
	w.Header().Set(xhttp.HeaderKeyContentLength, strconv.Itoa(len(cover.Data)))
	w.WriteHeader(http.StatusOK)

	if _, err = w.Write(cover.Data); err != nil {
		logger.Error("failed to write response body",
			slog.Any("error", err),
			slog.String("duration", time.Since(reqStartTime).String()),
		)

		return
	}

	logger.Info("request completed successfully",
		slog.String("duration", time.Since(reqStartTime).String()),
	)
}
