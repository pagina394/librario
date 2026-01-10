// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package hardcover

import (
	"context"
	"fmt"

	"github.com/Khan/genqlient/graphql"
	"go.cipher.host/x/xnet/xhttp"
	"go.pagina394.com/librario/internal/source"
	"golang.org/x/time/rate"
)

const (
	// baseURL is the base URL for the API.
	baseURL string = "https://api.hardcover.app"

	// requestsPerSecond is the rate limit for the Hardcover API.
	requestsPerSecond int = 1
)

// Client represents a client for the Hardcover.app API.
type Client struct {
	limiter       *rate.Limiter
	graphqlClient graphql.Client
}

// NewClient returns a new Client instance which can be used to make requests to
// the Hardcover.app API.
//
// The Doer needs to handle authorization headers.
func NewClient(doer xhttp.Doer) *Client {
	return &Client{
		limiter:       rate.NewLimiter(rate.Limit(requestsPerSecond), requestsPerSecond),
		graphqlClient: graphql.NewClient(baseURL+"/v1/graphql", doer),
	}
}

// Wait blocks until the rate limiter allows a request to proceed.
func (c *Client) Wait(ctx context.Context) error {
	if err := c.limiter.Wait(ctx); err != nil {
		return fmt.Errorf("%w: %w", source.ErrRateLimited, err)
	}

	return nil
}
