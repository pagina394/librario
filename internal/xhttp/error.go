// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package xhttp

import (
	"log/slog"
	"net/http"

	"github.com/bytedance/sonic"
	"go.cipher.host/x/xnet/xhttp"
)

// WriteErrorResponse writes a consistent JSON error response to the HTTP
// response writer.
func WriteErrorResponse(w http.ResponseWriter, logger *slog.Logger, detailError xhttp.DetailError) {
	w.Header().Set(xhttp.HeaderKeyContentType, xhttp.HeaderValueApplicationProblemJSON)
	w.WriteHeader(detailError.Status)

	response, err := sonic.Marshal(detailError)
	if err != nil {
		logger.Error(
			"failed to marshal error response",
			slog.Any("error", err),
		)

		w.WriteHeader(http.StatusInternalServerError)

		return
	}

	if _, err = w.Write(response); err != nil {
		logger.Error(
			"failed to write error response",
			slog.Any("error", err),
		)

		w.WriteHeader(http.StatusInternalServerError)

		return
	}
}
