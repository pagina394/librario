<!--
SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>

SPDX-License-Identifier: CC-BY-SA-4.0
-->

# Architecture Overview

**Be warned that the base of this document was written by an LLM.**

This document provides a high-level overview of the **Librario**
architecture, explaining how the major components fit together and how
data flows through the system.

## System Overview

**Librario** is a REST API service that aggregates book metadata from
multiple external sources and intelligently merges the results into
comprehensive, high-quality book records.

### High-Level Architecture

![A diagram showing the high-level architecture of the Librario
service.](../.assets/architecture-diagram.png "Librario's architecture
diagram")

### Design Principles

- **Layered architecture**: Clear separation between HTTP, business
  logic, and data access.
- **Concurrent execution**: Parallel data fetching from multiple sources
  for minimum latency.
- **Type safety**: SQLC-generated code for database operations.
- **Graceful degradation**: System continues working even when some
  sources fail.
- **Database-first caching**: PostgreSQL serves as both persistence and
  cache.

## Project Structure

### Directory Layout

```
/
├── cmd/                    # Command-line applications.
│   └── librarioctl/        # Main server control CLI.
├── internal/               # Core application code (private).
│   ├── book/               # Book metadata structures.
│   ├── config/             # Configuration management.
│   ├── cover/              # Cover image processing.
│   ├── database/           # Database layer.
│   ├── server/             # HTTP server.
│   ├── service/            # Business logic.
│   ├── source/             # Source extractors & mergers.
│   └── storage/            # File storage.
```

### Internal Packages

The `internal/` directory contains all core application code:

- **book**: Book metadata structures and utilities.
- **config**: Configuration loading and validation.
- **cover**: Cover image fetching and quality selection.
- **database**: PostgreSQL integration with SQLC-generated code.
- **health**: Health check structures.
- **isbn**: ISBN validation and normalization.
- **key**: API key generation.
- **meta**: Build metadata and versioning.
- **money**: Currency handling utilities.
- **server**: HTTP server, handlers, and middleware.
- **service**: Business logic orchestration.
- **source**: Extractor and merger interfaces and implementations.
- **storage**: File storage abstraction.
- **xhttp**: HTTP client utilities.

## Core Components

### HTTP Server

**Location**: `internal/server/`.

The HTTP server provides a REST API with TLS-only communication.

**Key Features**:

- TLS 1.3 with modern cipher suites.
- Configurable timeouts (read, write, idle).
- Graceful shutdown with signal handling.
- Middleware chain for panic recovery, auth, and validation.

**Routes**:

```
GET  /                         → 404 handler.
GET  /v1/book/{isbn}           → Book metadata.
GET  /v1/book/{isbn}/cover     → Cover image.
GET  /v1/meta/health           → Health check.
```

### Service Layer

**Location**: `internal/service/`.

The service layer orchestrates business logic between data sources and
storage.

**Services**:

- **Book Service**: Manages book data fetching, merging, and caching.
- **Health Service**: Monitors system health.

**Responsibilities**:

- Coordinate between extractors, merger, and database.
- Implement caching strategy (database-first lookup).
- Handle concurrent extractor execution.
- Manage graceful degradation when sources fail.

### Database Layer

**Location**: `internal/database/`.

The database layer provides type-safe access to PostgreSQL using
SQLC-generated code.

**Key Components**:

- **DB**: Connection pool manager with helper methods.
- **Store**: High-level interface for book operations.
- **MigrationManager**: Embedded migrations using
  [golang-migrate/migrate](https://github.com/golang-migrate/migrate).

**Technology**:

- **pgx/v5**: PostgreSQL driver with native protocol.
- **SQLC**: Generates type-safe Go code from SQL queries.
- **Connection pooling**: Configurable min/max connections.

**Schema Organization**:

```
Core Tables:
├─ books              # Main book records.
├─ publishers         # Publisher information.
├─ contributors       # Authors, editors, etc.
├─ series             # Book series.
└─ subject_categories # Genres, moods, warnings.

Junction Tables:
├─ book_contributors  # Book-contributor relationships.
├─ book_series        # Book-series relationships.
├─ book_subjects      # Book-subject relationships.
├─ book_links         # External links.
└─ vendor_prices      # Pricing from vendors.
```

### Source Extractors

**Location**: `internal/source/extractors/`.

Extractors fetch book metadata from external APIs.

**Current Extractors**:

| Source        | Priority | API Type | Key Features |
|---------------|----------|----------|--------------|
| Hardcover     | 0        | GraphQL  | Most comprehensive, reviews, series. |
| ISBNDB        | 1        | REST     | Pricing data, good coverage. |
| Google Books  | 2        | REST     | Wide availability, good descriptions. |

**Interface**:

```go
type Extractor interface {
    Name() string
    Priority() int
    Ping(ctx context.Context) error
    GetBook(ctx context.Context, isbn string) (*book.Metadata, error)
}
```

### Merger

**Location**: `internal/source/mergers/fusion/`.

The merger combines metadata from multiple sources using priority-based
and field-specific strategies.

**Merge Strategies**:

- **Priority-based**: Use first non-empty value from highest priority.
- **Longest**: Choose longest description/text.
- **Union**: Combine all unique contributors, genres, series.
- **Best rating**: Use source with most reviews.
- **Cover fetching**: Download highest quality, store locally.

See [Rules Reference](rules.md) for detailed merging rules.

## Request Flow

### Book Metadata Request

Here's how a request for `GET /v1/book/9780345391803` flows through the
system:

```
1. TLS Handshake & Route Matching
   ├─> HTTP request arrives on port 1984
   ├─> TLS handshake (TLS 1.3)
   └─> Router matches /v1/book/{isbn}

2. Middleware Chain
   ├─> Panic Recovery (catch panics → 500)
   ├─> Authorization (validate Bearer token)
   └─> User-Agent validation

3. Handler Layer
   ├─> Extract ISBN from path: "9780345391803"
   ├─> Normalize: "9780345391803"
   ├─> Validate: Check ISBN-13 checksum
   └─> Generate request ID (UUID v7)

4. Service Layer: GetBook()
   ├─> Query database for ISBN
   │   └─> FOUND? Return cached metadata ✓
   │
   └─> NOT FOUND? FetchAndStoreBook()
       │
       ├─> Launch Extractors (parallel)
       │   ├─> Hardcover.GetBook()   [goroutine 1]
       │   ├─> ISBNDB.GetBook()      [goroutine 2]
       │   └─> GoogleBooks.GetBook() [goroutine 3]
       │
       ├─> Wait & Collect Results
       │   ├─> Hardcover: SUCCESS
       │   ├─> ISBNDB: SUCCESS
       │   └─> GoogleBooks: TIMEOUT
       │
       ├─> Merge Results
       │   ├─> Sort by priority (0, 1, 2)
       │   ├─> Merge fields using strategies
       │   ├─> Fetch cover image
       │   └─> Return merged metadata
       │
       └─> Store in Database
           ├─> Begin transaction
           ├─> Batch insert/update
           ├─> Commit transaction
           └─> Return stored metadata

5. Response Formation
   ├─> Marshal to JSON
   ├─> Set headers (Content-Type, Request-ID)
   └─> Write response (200 OK)

6. Logging
   └─> Log duration, ISBN, book_id
```

## Key Subsystems

### Authentication & Authorization

**Middleware**: `internal/server/middleware/authorization.go`.

All endpoints require Bearer token authentication.

**Flow**:

1. Extract `Authorization` header.
2. Validate format: `Bearer <key>`.
3. Compare key using constant-time comparison.
4. Reject if invalid (401 Unauthorized).

**Key Requirements**:

- Minimum 64 characters.
- Must start with `librario_`.

### Configuration Management

**Location**: `internal/config/`.

Configuration is loaded from JSON with secrets from systemd credentials.

**Configuration Sections**:

- **Service**: Base URL, contact info, homepage.
- **Server**: TLS certs, timeouts, PID file.
- **Database**: Connection string, pool settings.
- **Storage**: File storage path.
- **Secrets**: API keys (loaded from credential store).

**Credential Store**:

Uses systemd-creds for secure secret management:
- `librario-key`: Service API key.
- `librario-database-password`: PostgreSQL password.
- `librario-tlscertificate`: TLS certificate.
- `librario-tlskey`: TLS private key.
- `librario-hardcover`: Hardcover API key.
- `librario-isbndb`: ISBNDB API key.
- `librario-google-books`: Google Books API key.

### Database Migrations

**Location**: `internal/database/migrations/`.

Migrations are embedded in the binary and run automatically on startup.

**Execution**:

1. Embed migrations using `go:embed`.
2. Run on startup before server starts.
3. Track version in `schema_migrations` table.
4. Use statement and lock timeouts for safety.

### Cover Image Processing

**Location**: `internal/cover/`.

The cover fetcher downloads and selects the highest quality cover image
from available sources.

**Process**:

1. Collect all unique cover URLs from sources.
2. Download each URL concurrently.
3. Evaluate quality (resolution).
4. Select best image.
5. Store in local filesystem.
6. Return service URL: `/v1/book/{isbn}/cover`.

### File Storage

**Location**: `internal/storage/`.

Abstract storage interface with local filesystem implementation.

**Interface**:

```go
type Provider interface {
    Store(ctx, path, name, data) error
    Retrieve(ctx, path, name) ([]byte, error)
    Delete(ctx, path, name) error
}
```

**Current Provider**:

- **local**: Stores files in configurable directory (default:
  `/srv/librario/data`).

**Organization**:

```
.
└── covers
    ├── 44
    │   └── cd
    │       └── 52
    │           └── 9780345391803.jpg
    ├── 6b
    │   └── 7e
    │       └── 77
    │           └── 9780385549509.jpg
    └── b5
        └── 72
            └── da
                └── 9780593239919.jpg
```

Files are organized using a 3-level directory path based on the FNV-1a
hash of the ISBN filesystem efficiency.

## Concurrency Model

### Pattern 1: Parallel Source Extraction

**Location**: `internal/service/book.go`.

The book service fetches data from all extractors concurrently using the
fan-out/fan-in pattern.

**Implementation**:

```
Fan-out:
├─> Launch goroutine for Hardcover.
├─> Launch goroutine for ISBNDB.
└─> Launch goroutine for Google Books.

Fan-in:
├─> Collect results on channel.
├─> Log failures, keep successes.
└─> Continue when all complete or timeout.
```

**Benefits**:

- Reduces latency.
- Graceful degradation (some can fail).
- Context cancellation propagates to all.
- Non-blocking error handling.

### Pattern 2: Concurrent Database Reads

**Location**: `internal/database/store.go`.

When reconstructing book metadata from the database, related data is
fetched in parallel.

**Parallel Queries**:

```
Launch 7 concurrent queries:
├─> Fetch contributors.
├─> Fetch series.
├─> Fetch genres.
├─> Fetch moods.
├─> Fetch content warnings.
├─> Fetch vendor prices.
└─> Fetch external links.

Collect results:
└─> Assemble into book.Metadata.
```

### Pattern 3: Batch Database Operations

**Location**: `internal/database/store.go`.

When storing book metadata, the service uses batch operations within a
transaction to minimize database round-trips.

**Batch Operations**:

```
Begin Transaction
├─> Batch insert publishers.
├─> Batch insert contributors.
├─> Batch insert series.
├─> Batch insert subjects.
├─> Insert book record.
├─> Batch insert book_contributors.
├─> Batch insert book_series.
├─> Batch insert book_subjects.
├─> Batch insert book_links.
├─> Batch insert vendor_prices.
└─> Commit (or rollback on error).
```

### Synchronization

The codebase uses minimal explicit synchronization:

- **Channels**: For goroutine communication.
- **WaitGroups**: For goroutine coordination.
- **Context**: For cancellation propagation.
- **Connection Pool**: Handles database concurrency.

## Logging

### Logging Framework

**Library**: Go standard library `log/slog` (structured logging).

**Output Modes**:

- **Production**: JSON format to stderr.
- **Development**: Human-readable with colors using
  [devslog](github.com/golang-cz/devslog).

### Structured Context

**Component Tagging**:

```go
logger = logger.With(slog.String("component", "BookService"))
```

**Request Context**:

```go
logger = logger.With(
    slog.String("request_id", requestID),
    slog.String("method", r.Method),
    slog.String("path", r.URL.Path))
```

### Logging Patterns

All major operations should include:

- **Request lifecycle**: Start, duration, result.
- **Database operations**: Query type, duration, rows affected.
- **External API calls**: Source, duration, success/failure.
- **Errors**: Type, context, stack trace (if panic).
- **Performance metrics**: Duration for all operations.

**Example Log Entry** (JSON format):

```json
{
  "time": "2025-01-07T12:00:00Z",
  "level": "INFO",
  "msg": "book found in database",
  "component": "BookService",
  "isbn": "9780345391803",
  "book_id": "01963852-8cf0-7c1e-b58a-52686c8509d3",
  "duration": "12ms"
}
```

## Technology Stack

### Core Libraries

**HTTP & Networking**:

- `net/http` - Standard library HTTP server.
- `github.com/hashicorp/go-retryablehttp` - Retry logic with backoff.

**Database**:

- `github.com/jackc/pgx/v5` - PostgreSQL native driver.
- `github.com/golang-migrate/migrate/v4` - Database migrations.
- SQLC - Type-safe query generation.

**Code Generation**:

- SQLC - Database code from SQL.
- `github.com/Khan/genqlient` - GraphQL client (Hardcover).

**JSON Processing**:

- `github.com/bytedance/sonic` - High-performance JSON.

**Logging**:

- `log/slog` - Structured logging.
- `github.com/golang-cz/devslog` - Development logger.

## Design Decisions

### Why Database-First Caching?

**Decision**: Use PostgreSQL as both persistence and cache, without a
separate cache layer.

**Rationale**:

- Reduces complexity (one less system to manage).
- PostgreSQL is fast enough for this use case.
- Avoids cache invalidation problems.
- Ensures data consistency.
- Connection pooling provides good performance.
- Caching is best left as the responsibility of the reverse proxy layer.

### Why Parallel Extraction?

**Decision**: Query all sources concurrently rather than sequentially.

**Rationale**:

- Minimizes total request latency.
- Continues if some sources fail (graceful degradation).
- Better user experience (faster responses).
- Better utilization of network and CPU.

### Why SQLC Instead of ORM?

**Decision**: Use SQLC to generate type-safe code from SQL rather than
using an ORM.

**Rationale**:

- Full control over SQL queries.
- No hidden query generation.
- Better performance (optimized queries).
- Type safety at compile time.
- Easier to optimize slow queries.

### Why Priority-Based Merging?

**Decision**: Assign priorities to sources and use field-specific merge
strategies.

**Rationale**:

- Different sources have different strengths.
- Some sources are more authoritative than others.
- Field-specific strategies handle edge cases better.
- Produces higher quality results than simple "first wins".
