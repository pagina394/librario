// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/bytedance/sonic"
	"github.com/jedisct1/go-sieve-cache/pkg/sievecache"
	"go.cipher.host/x/xcrypto/xrand"
	"go.cipher.host/x/xnet/xhttp"
	"go.pagina394.com/librario/internal/book"
	"go.pagina394.com/librario/internal/cacheutil"
	"go.pagina394.com/librario/internal/database"
	"go.pagina394.com/librario/internal/isbn"
	"go.pagina394.com/librario/internal/service"
	"go.pagina394.com/librario/internal/source"
	ihttp "go.pagina394.com/librario/internal/xhttp"
)

// BookHandler is the HTTP handler for the /book endpoint of the API.
type BookHandler struct {
	logger  *slog.Logger
	service *service.Book
	cache   *sievecache.SyncSieveCache[string, []byte]
}

// NewBookHandler creates a new BookHandler instance. The responseCache parameter
// can be nil to disable caching.
func NewBookHandler(logger *slog.Logger, srvce *service.Book, responseCache *sievecache.SyncSieveCache[string, []byte]) *BookHandler {
	return &BookHandler{
		logger:  logger,
		service: srvce,
		cache:   responseCache,
	}
}

// ServeHTTP handles HTTP requests for the /book endpoint.
func (h *BookHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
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

	var (
		identifier = strings.TrimPrefix(r.URL.Path, "/v1/book/")
		skipCache  = r.URL.Query().Has("skip-cache")
	)

	identifier = strings.TrimSuffix(identifier, "/")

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

	if h.cache != nil && !skipCache {
		if cachedResponse, found := h.cache.Get(cacheutil.Key(r)); found {
			w.Header().Set(cacheutil.HeaderKeyCacheStatus, cacheutil.HeaderValueCacheHit)
			w.Header().Set(xhttp.HeaderKeyContentType, xhttp.HeaderValueApplicationJSON)
			w.WriteHeader(http.StatusOK)

			if _, err := w.Write(cachedResponse); err != nil {
				logger.Error("failed to write cached response",
					slog.Any("error", err),
					slog.String("duration", time.Since(reqStartTime).String()),
				)

				return
			}

			logger.Info("cache hit",
				slog.String("duration", time.Since(reqStartTime).String()),
			)

			return
		}
	}

	var (
		bookData *book.Metadata
		err      error
	)

	bookData, err = h.service.GetBook(r.Context(), identifier)
	if err != nil {
		h.handleGetBookError(w, logger, err, reqStartTime, requestID)

		return
	}

	response, err := sonic.Marshal(bookData)
	if err != nil {
		logger.Error("failed to marshal book response",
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

	if h.cache != nil && !skipCache {
		h.cache.Insert(cacheutil.Key(r), response)
	}

	w.Header().Set(cacheutil.HeaderKeyCacheStatus, cacheutil.HeaderValueCacheMiss)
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
		slog.String("book_id", bookData.ID),
		slog.String("book_title", bookData.Title.Main),
		slog.String("duration", time.Since(reqStartTime).String()),
	)
}

// handleGetBookError processes errors from the GetBook service call and returns
// appropriate HTTP responses based on the error type.
func (*BookHandler) handleGetBookError(w http.ResponseWriter, logger *slog.Logger, err error, reqStartTime time.Time, requestID string) {
	if errors.Is(err, database.ErrBookNotFound) || errors.Is(err, source.ErrBookNotFound) {
		logger.Info("book not found",
			slog.Any("error", err),
			slog.String("duration", time.Since(reqStartTime).String()),
		)

		detailError := xhttp.DetailError{
			Title:     "BOOK_NOT_FOUND",
			Detail:    "The book with the provided ISBN was not found in our database or external sources.",
			RequestID: requestID,
			Status:    http.StatusNotFound,
		}

		ihttp.WriteErrorResponse(w, logger, detailError)

		return
	}

	if errors.Is(err, service.ErrAllExtractors) {
		logger.Info("all external sources failed to fetch book",
			slog.Any("error", err),
			slog.String("duration", time.Since(reqStartTime).String()),
		)

		detailError := xhttp.DetailError{
			Title:     "SOURCES_UNAVAILABLE",
			Detail:    "Unable to fetch book information from external sources. Please try again later.",
			RequestID: requestID,
			Status:    http.StatusServiceUnavailable,
		}

		ihttp.WriteErrorResponse(w, logger, detailError)

		return
	}

	logger.Error("unexpected error retrieving book",
		slog.Any("error", err),
		slog.String("duration", time.Since(reqStartTime).String()),
	)

	detailError := xhttp.DetailError{
		Title:     "INTERNAL_ERROR",
		Detail:    "An unexpected error occurred while processing your request. Please try again later.",
		RequestID: requestID,
		Status:    http.StatusInternalServerError,
	}

	ihttp.WriteErrorResponse(w, logger, detailError)
}
