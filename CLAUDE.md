<!--
SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>

SPDX-License-Identifier: CC0-1.0
-->

# CLAUDE.md

This file provides guidance to AI coding assistants when working with
code in this repository.

## Project Summary

**Librario** is a REST API written in Go that aggregates book metadata
from multiple sources (ISBNDB, Google Books, and Hardcover.app). It
merges data intelligently using a priority-based system and
field-specific strategies, and stores it in PostgreSQL for future
lookups.

## Architecture

Refer to @docs/architecture.md,

### Source Extractor Interface

The codebase uses an `Extractor` interface
(`internal/source/extractor.go`) that all book sources must implement:

- `Name()` - Returns human-readable source name.
- `Priority()` - Returns merge priority (lower = higher priority).
- `Ping(ctx)` - Health check for the source.
- `GetBook(ctx, isbn)` - Fetches book metadata by ISBN.

Extractors are located in `internal/source/extractors/`.

When multiple sources return data, the codebase uses a `Merger`
interface (`internal/source/merger.go`) to combine them. Only one merger
has been implemented, located at `internal/source/mergers/fusion/`. It
merges data based on priority and field-specific strategies.

### Database Layer

- Uses **SQLC** to generate type-safe Go code from SQL queries.
- Schema migrations in `internal/database/migrations/` (numbered sequentially).
- Generated code in `internal/database/gendb/`.
- Queries defined in `internal/database/gendb/config/query.sql`.
- Uses **pgx/v5** as the PostgreSQL driver.

### CLI Structure

Main binary is `librarioctl` with commands:

- `start` - Start the API server.
- `stop` - Stop the server.
- `generate-key` - Generate service authentication key.

## Development Workflow

### Common Commands

#### Building

```bash
# Build binary and documentation.
make
```

#### Code Generation
```bash
# Regenerate SQLC code from migrations and queries.
make generate/sql

# Regenerate Hardcover GraphQL client.
make generate/graphql`
```

#### Testing & Quality

No tests exist for the codebase yet.

```bash
# Check for security vulnerabilities.
make test/security

# Run all linters (Go + SQL).
make lint

# Run golangci-lint only.
make lint/go

# Run squawk + sqlfluff on migrations and SQL queries.
make lint/sql

# Format Go code.
make fmt
```

#### Running Locally

```bash
# Start the server with development configuration.
make development
```

This sets `LIBRARIO_ENVIRONMENT=development` and
`CREDENTIALS_DIRECTORY=.dev`, which sets the environment for development
and load test credentials from the `.dev/` directory.

The development configuration file is located at `.dev/config.json`,
along with all other development files and credentials.

## Style Guide

Follow these coding conventions to maintain consistency with the
existing codebase.

Refer to @docs/style-guide.md for details.

## Go Modules

The project uses Go modules with multiple sub-modules. When working on
something, if it makes sense, break down changes into smaller, more
focused packages.

- Does the code fit into an existing module? Great, add a new file in
  the module and implement the function there. Keep things organized and
  tidy, following Go's best practices.
- Does the code fit into a new module? Create a new module and add the
  code there. Keep things organized and tidy, following Go's best
  practices when naming the package and files.

### Adding a New Source Extractor

1. Create package in `internal/source/extractors/<name>/`.
2. Analyze other extractors for inspiration (in particular, check the
   `Client` pattern).
3. Implement the `source.Extractor` interface.
4. Set appropriate priority (lower number = higher priority in merge).
5. Register the extractor in the service initialization.

### Modifying Database Schema

1. Create new migration files in `internal/database/migrations/` with
   sequential numbering (e.g., `000007_description.up.sql` and
   `000007_description.down.sql`)
2. Run `make lint/sql` to lint SQL files.
3. Fix any issues raised by the linter.
4. Run `make generate/sql` to regenerate Go code.
5. Update queries in `internal/database/gendb/config/query.sql` if
   needed.
6. Run `make lint/sql` again if queries were modified. Fix all issues.
7. Run `make generate/sql` again if queries were modified.
