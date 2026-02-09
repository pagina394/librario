// SPDX-FileCopyrightText: 2026 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package goodreads

import (
	"bytes"
	"fmt"
	"io"
	"net/http"

	"go.cipher.host/x/xnet/xhttp"
	"go.pagina394.com/librario/internal/source"
	"golang.org/x/time/rate"
)

const (
	// baseURL is the base URL for the website.
	baseURL string = "https://www.goodreads.com"

	// searchURL is the Goodreads search endpoint.
	searchURL string = baseURL + "/search?q="

	// requestsPerSecond is the rate limit for the Goodreads website. Set
	// conservatively to avoid getting blocked.
	requestsPerSecond int = 1

	// defaultBufferSize is the default buffer capacity when Content-Length is
	// unknown. Set to 800 KiB based on typical Goodreads page sizes.
	defaultBufferSize int64 = 800 * 1024

	// maxResponseSize is the upper bound for response body reads. This prevents
	// unbounded memory allocation from unexpected responses (e.g., a
	// misconfigured proxy or a redirect to a large page).
	maxResponseSize int64 = 5 * 1024 * 1024
)

// Client represents a scraper client for the Goodreads website.
type Client struct {
	limiter *rate.Limiter
	doer    xhttp.Doer
}

// NewClient returns a new Client instance which can be used to make requests
// and scrape the Goodreads website.
//
// The Doer needs to handle proxy, set a common user agent, and follow
// redirects.
func NewClient(doer xhttp.Doer) *Client {
	return &Client{
		limiter: rate.NewLimiter(rate.Limit(requestsPerSecond), requestsPerSecond),
		doer:    doer,
	}
}

// do executes an HTTP request and returns the response.
func (c *Client) do(req *http.Request) (*response, error) {
	if err := c.limiter.Wait(req.Context()); err != nil {
		return nil, fmt.Errorf("%w: %w", source.ErrRateLimited, err)
	}

	req.Header.Set(xhttp.HeaderKeyAccept, "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set(xhttp.HeaderKeyAcceptedLanguage, "en-GB,en-US;q=0.9,en;q=0.8")

	resp, err := c.doer.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", source.ErrFetchDataFailed, err)
	}

	defer func() {
		if err = xhttp.DrainResponseBody(resp); err != nil {
			_ = resp.Body.Close()
		}
	}()

	capacity := min(resp.ContentLength, maxResponseSize)
	if capacity <= 0 {
		capacity = defaultBufferSize
	}

	buffer := bytes.NewBuffer(make([]byte, 0, capacity))

	_, err = io.Copy(buffer, io.LimitReader(resp.Body, maxResponseSize))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", source.ErrFetchDataFailed, err)
	}

	return &response{
		statusCode: resp.StatusCode,
		body:       buffer.Bytes(),
	}, nil
}
