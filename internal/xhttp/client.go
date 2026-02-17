// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package xhttp

import (
	"net/http"
	"net/url"
	"os"

	"github.com/hashicorp/go-retryablehttp"
	"go.cipher.host/x/xnet/xhttp"
	"go.pagina394.com/librario/internal/meta"
)

// proxyEnvKey is the environment variable name for the proxy URL, used for
// scraping websites.
const proxyEnvKey = "LIBRARIO_PROXY"

// NewClient returns a retryable HTTP client with safe defaults and an
// Authorization header.
func NewClient(key, userAgent string) *http.Client {
	var (
		client      = xhttp.NewIntermediateClient(0)
		retryClient = retryablehttp.NewClient()
	)

	if userAgent == "" {
		userAgent = meta.UserAgent()
	}

	client.Transport = &AuthorizedTransport{
		Key:       key,
		UserAgent: userAgent,
		Transport: xhttp.NewTransport(nil),
	}

	retryClient.HTTPClient = client
	retryClient.Logger = nil

	return retryClient.StandardClient()
}

// NewClientForScraper returns a retryable HTTP client with safe defaults and a
// proxy configured from either the proxy argument or the LIBRARIO_PROXY
// environment variable for scraping.
func NewClientForScraper(userAgent, proxy string) *http.Client {
	var (
		client      = xhttp.NewIntermediateClient(0)
		retryClient = retryablehttp.NewClient()
	)

	client.CheckRedirect = func(_ *http.Request, via []*http.Request) error {
		if len(via) > 2 {
			return http.ErrUseLastResponse
		}

		return nil
	}

	if userAgent == "" {
		userAgent = meta.UserAgent()
	}

	transport := xhttp.NewTransport(nil)

	if proxy != "" {
		proxyURL, err := url.Parse(proxy)
		if err == nil {
			transport.Proxy = http.ProxyURL(proxyURL)
		}
	}

	if proxyURL := os.Getenv(proxyEnvKey); proxy == "" && proxyURL != "" {
		proxy, err := url.Parse(proxyURL)
		if err == nil {
			transport.Proxy = http.ProxyURL(proxy)
		}
	}

	client.Transport = &AuthorizedTransport{
		UserAgent: userAgent,
		Transport: transport,
	}

	retryClient.HTTPClient = client
	retryClient.Logger = nil

	return retryClient.StandardClient()
}
