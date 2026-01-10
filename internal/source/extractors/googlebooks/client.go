// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package googlebooks

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"go.cipher.host/x/xnet/xhttp"
	"go.pagina394.com/librario/internal/source"
	"golang.org/x/time/rate"
)

const (
	// baseURL is the base URL for the API.
	baseURL string = "https://www.googleapis.com/"

	// requestsPerSecond is the rate limit for the Google Books API free tier.
	requestsPerSecond int = 1
)

// Client represents a client for the Google Books API.
type Client struct {
	limiter *rate.Limiter
	doer    xhttp.Doer
	key     string
}

// NewClient returns a new Client instance which can be used to make requests to
// the Google Books API.
//
// The Doer needs to handle authorization headers.
func NewClient(doer xhttp.Doer, key string) *Client {
	return &Client{
		limiter: rate.NewLimiter(rate.Limit(requestsPerSecond), requestsPerSecond),
		doer:    doer,
		key:     key,
	}
}

// do executes an HTTP request and returns the response.
func (c *Client) do(req *http.Request) (*response, error) {
	if err := c.limiter.Wait(req.Context()); err != nil {
		return nil, fmt.Errorf("%w: %w", source.ErrRateLimited, err)
	}

	req.Header.Set(xhttp.HeaderKeyAccept, xhttp.HeaderValueApplicationJSON)

	resp, err := c.doer.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", source.ErrFetchDataFailed, err)
	}

	defer func() {
		if err = xhttp.DrainResponseBody(resp); err != nil {
			_ = resp.Body.Close()
		}
	}()

	var buffer *bytes.Buffer

	if resp.ContentLength > 0 {
		buffer = bytes.NewBuffer(make([]byte, 0, resp.ContentLength))
	} else {
		buffer = bytes.NewBuffer(make([]byte, 0))
	}

	_, err = io.Copy(buffer, resp.Body)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", source.ErrFetchDataFailed, err)
	}

	return &response{
		response: resp,
		body:     buffer.Bytes(),
	}, nil
}

// ping performs a health check against the Google Books API.
func (c *Client) ping(ctx context.Context) error {
	uri, err := url.JoinPath(baseURL, "books", "v1", "volumes")
	if err != nil {
		return fmt.Errorf("%w: %w", ErrBookURL, err)
	}

	parsedURI, err := url.Parse(uri)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidURL, err)
	}

	query := parsedURI.Query()
	query.Set("q", "isbn:"+source.PingISBN)
	query.Set("fields", "totalItems")
	query.Set("key", c.key)

	parsedURI.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, parsedURI.String(), http.NoBody)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}

	resp, err := c.do(req)
	if err != nil {
		return err
	}

	switch resp.response.StatusCode {
	case http.StatusOK:
		return nil
	case http.StatusTooManyRequests:
		return source.ErrRateLimited
	case http.StatusForbidden:
		return source.ErrBlocked
	case http.StatusBadRequest:
		return source.ErrBlocked
	default:
		return source.ErrFetchDataFailed
	}
}
