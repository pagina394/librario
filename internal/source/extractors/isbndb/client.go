// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package isbndb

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
	// BasicBaseURL is the base URL for the API when using the Basic plan.
	BasicBaseURL string = "https://api2.isbndb.com"

	// PremiumBaseURL is the base URL for the API when using the Premium plan.
	PremiumBaseURL string = "https://api.premium.isbndb.com"

	// ProBaseURL is the base URL for the API when using the Pro plan.
	ProBaseURL string = "https://api.pro.isbndb.com"
)

// requestsPerSecond is the rate limit for the ISBNDB Pro plan.
const requestsPerSecond int = 5

// Client represents a client for the ISBNDB API.
type Client struct {
	limiter *rate.Limiter
	doer    xhttp.Doer
	baseURL string
}

// NewClient returns a new Client instance which can be used to make requests to
// the ISBNDB API.
//
// The Doer needs to handle authorization headers.
func NewClient(doer xhttp.Doer, baseURL string) *Client {
	return &Client{
		limiter: rate.NewLimiter(rate.Limit(requestsPerSecond), requestsPerSecond),
		doer:    doer,
		baseURL: baseURL,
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

// ping performs a health check against the ISBNDB API.
func (c *Client) ping(ctx context.Context) error {
	uri, err := url.JoinPath(c.baseURL, "book", source.PingISBN)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrBookURL, err)
	}

	parsedURI, err := url.Parse(uri)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidURL, err)
	}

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
