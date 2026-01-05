// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

// Package meta provides build information and other metadata for the service.
package meta

import (
	"os"
	"strings"
)

const (
	// Name is the name of the service.
	Name string = "librario"

	// CLI is the name of the command line interface that controls the service.
	CLI string = "librarioctl"

	// Description is a short description of the service.
	Description string = "the internet's source of information about books"

	// BaseURL is the base URL for the service's API.
	BaseURL string = "https://api.librario.dev"

	// Homepage is the URL of the service's homepage.
	Homepage string = "https://sr.ht/~pagina394/librario/"

	// Contact is the primary email address for contact.
	Contact string = "hello@librario.dev"

	// Version is the version of the service.
	Version string = "0.0.1"
)

// UserAgent returns the user agent for the service.
func UserAgent() string {
	var builder strings.Builder

	builder.Grow(len(Name) + len(Version) + len(Contact) + 30)

	builder.WriteString("Mozilla/5.0 (compatible")
	builder.WriteString("; " + Name + "/" + Version)
	builder.WriteString("; +")
	builder.WriteString(Contact)
	builder.WriteString(")")

	return builder.String()
}

// IsDevelopment returns true if the service is running in development mode.
func IsDevelopment() bool {
	return os.Getenv("LIBRARIO_ENVIRONMENT") == "development"
}

// IsCacheDisabled returns true if the service is running with cache disabled.
func IsCacheDisabled() bool {
	return os.Getenv("LIBRARIO_CACHE_DISABLED") == "true"
}
