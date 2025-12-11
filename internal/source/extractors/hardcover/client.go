// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package hardcover

import (
	"github.com/Khan/genqlient/graphql"
	"go.cipher.host/x/xnet/xhttp"
)

// baseURL is the base URL for the API.
const baseURL string = "https://api.hardcover.app"

// Client represents a client for the Google Books API.
type Client struct {
	// graphqlClient is the client used to make GraphQL requests.
	graphqlClient graphql.Client
}

// NewClient returns a new Client instance which can be used to make requests to
// the Hardcover.app API.
//
// The Doer needs to handle authorization headers.
func NewClient(doer xhttp.Doer) *Client {
	return &Client{
		graphqlClient: graphql.NewClient(baseURL+"/v1/graphql", doer),
	}
}
