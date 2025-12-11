// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package xhttp

import (
	"fmt"
	"net/http"

	"go.cipher.host/x/xnet/xhttp"
)

// AuthorizedTransport is an http.Transport that adds the Authorization and
// User-Agent headers to all requests.
type AuthorizedTransport struct {
	// Transport is the underlying HTTP transport.
	Transport http.RoundTripper

	// Key is the API key to use.
	Key string

	// UserAgent is the user agent to use.
	UserAgent string
}

// RoundTrip implements the http.RoundTripper interface.
func (t *AuthorizedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if t.Key != "" {
		req.Header.Set(xhttp.HeaderKeyAuthorization, t.Key)
	}

	if t.UserAgent != "" {
		req.Header.Set(xhttp.HeaderKeyUserAgent, t.UserAgent)
	}

	resp, err := t.Transport.RoundTrip(req)
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}

	return resp, nil
}
