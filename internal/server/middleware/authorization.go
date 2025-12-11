// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package middleware

import (
	"log/slog"
	"net/http"

	"go.cipher.host/x/xcrypto/xsubtle"
	"go.cipher.host/x/xnet/xhttp"
	ihttp "go.pagina394.com/librario/internal/xhttp"
)

// Authorization ensures that the request has a valid API key.
func Authorization(logger *slog.Logger, next http.Handler, validAPIKey string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !xsubtle.ConstantTimeCompareString(r.Header.Get(xhttp.HeaderKeyAuthorization), "Bearer "+validAPIKey) {
			logger.Warn("unauthorized API access attempt",
				slog.String("remote_addr", r.RemoteAddr),
				slog.String("user_agent", r.UserAgent()),
				slog.String("path", r.URL.Path),
			)

			response := xhttp.DetailError{
				Title:  "Unauthorized",
				Status: http.StatusUnauthorized,
				Detail: "Access denied. Please provide a valid API key in the Authorization header.",
			}

			ihttp.WriteErrorResponse(w, logger, response)

			return
		}

		next.ServeHTTP(w, r)
	})
}
