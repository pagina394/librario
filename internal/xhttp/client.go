// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package xhttp

import (
	"net/http"

	"github.com/hashicorp/go-retryablehttp"
	"go.cipher.host/x/xnet/xhttp"
	"go.pagina394.com/librario/internal/meta"
)

// NewClient returns a retryable HTTP client with safe defaults and an
// Authorization header.
func NewClient(key string) *http.Client {
	var (
		client      = xhttp.NewIntermediateClient(0)
		retryClient = retryablehttp.NewClient()
	)

	client.Transport = &AuthorizedTransport{
		Key:       key,
		UserAgent: meta.UserAgent(),
		Transport: xhttp.NewTransport(nil),
	}

	retryClient.HTTPClient = client
	retryClient.Logger = nil

	return retryClient.StandardClient()
}
