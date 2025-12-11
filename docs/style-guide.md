<!--
SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>

SPDX-License-Identifier: CC-BY-SA-4.0
-->

# Go Style Guide

This document describes some of the coding standards and conventions
used throughout the codebase.

## File Structure and Headers

Every Go source file must begin with SPDX license headers to comply with
[the REUSE specification](https://reuse.software/spec-3.3/).. These
headers are mandatory and enforced by linting.

The format is standardized across the entire codebase:

```go
// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only
```

After the headers, standard library imports come first, followed by
third-party packages, and finally local imports from the
`go.pagina394.com/librario` module. The `gci` and `goimports` formatters
enforce this three-group structure automatically.

## Declaration Ordering

The `decorder` linter enforces a strict ordering of top-level
declarations within each file. All constants must appear first, followed
by variables, then type definitions, and finally functions. This
ordering helps readers quickly locate specific kinds of declarations and
maintains consistency across the entire codebase.

Constants should be grouped logically using `const()` blocks. Related
constants belong together, and each group should be separated by a blank
line from other groups. For example, error constants form one group,
configuration constants another, and string literals used as enum values
form their own groups.

Similarly, when declaring multiple related variables, use `var()` blocks
with proper alignment. Aligning field names, types, and values improves
readability when scanning the code.

## Error Handling

The project uses `go.cipher.host/x/xerrors` for defining sentinel errors
as constants.

Every sentinel error must have a documentation comment explaining when
it's returned:

```go
const (
	// ErrFetchDataFailed is returned when the source fails to fetch data.
	ErrFetchDataFailed xerrors.Error = "failed to fetch book data from source"

	// ErrBookNotFound is returned when a book is not found in the source.
	ErrBookNotFound xerrors.Error = "no book found with ISBN"

	// ErrRateLimited is returned when the source's rate limit has been
	// exceeded.
	ErrRateLimited xerrors.Error = "source rate limit exceeded"
)
```

When handling errors, always wrap them with additional context using
`fmt.Errorf` and the `%w` verb.

Multiple layers of wrapping are common and encouraged:

```go
if err != nil {
	return fmt.Errorf("%w: %w", ErrConnectionPool, err)
}
```

When checking for specific errors, use `errors.Is()` to compare against
sentinel values. This works correctly even when errors have been wrapped
multiple times:

```go
if errors.Is(err, pgx.ErrNoRows) {
	return nil, ErrBookNotFound
}
```

Never ignore errors unless absolutely necessary, and when you must
ignore one, add a `nolint:errcheck` directive with a clear explanation
of why it's safe to do so. But really, ignore errors.

## Variable Declarations

The choice between `var()` blocks and short declarations depends on context.

When declaring multiple related variables at the same scope, use `var()` blocks with proper alignment:

```go
var (
	httpClient           = xhttp.NewClient("")
	coverFetcher         = cover.NewRemoteFetcher(logger, httpClient)
	storageProvider      = local.NewProvider(logger, cfg.Storage.Path)
	hardcoverExtractor   = newHardcoverExtractor(logger, cfg.Secrets.HardcoverKey)
	isbndbExtractor      = newISBNDBExtractor(logger, cfg.Secrets.ISBNDBKey)
	googleBooksExtractor = newGoogleBooksExtractor(logger, cfg.Secrets.GoogleBooksKey)
	merger               = fusion.NewMerger(logger, coverFetcher, storageProvider, cfg.Service.BaseURL)
)
```

This pattern makes initialization sequences easy to read and understand,
and in my opinion, make the code "prettier" to look at.

When there's only one variable within functions, use the short
declaration form:

```go
identifier := isbn.Normalize(identifier)
```

## Documentation Standards

Every exported identifier requires a documentation comment written as a
complete sentence. The comment should start with the name being
documented and use proper grammar and punctuation.

For types, explain what the type represents and its role in the system:

```go
// Metadata represents a book entity with all its metadata and associated
// information. It serves as the root structure containing all book-related
// data including identification, publication details, pricing, and user
// reviews.
type Metadata struct {
	// ...
}
```

For functions and methods, describe what the function does, not how it
does it. Focus on the contract: what inputs it accepts, what outputs it
produces, and what errors it returns:

```go
// NewClient returns a new Client instance which can be used to make requests to
// the ISBNDB API.
//
// The Doer needs to handle authorization headers.
func NewClient(doer xhttp.Doer, baseURL string) *Client {
	// ...
}
```

Struct fields deserve special attention. Every field must have an inline
documentation comment explaining its purpose and any important
constraints or relationships. 

```go
type Metadata struct {
	// CreatedAt is the timestamp when this book record was first added to the
	// database.
	CreatedAt time.Time `json:"createdAt"`

	// UpdatedAt is the timestamp when this book record was last modified.
	UpdatedAt time.Time `json:"updatedAt"`

	// ID is the unique identifier for this book record in the database.
	ID string `json:"-"`
}
```

## Interface Implementation

When implementing an interface, include a compile-time check to verify
the implementation. This catches interface mismatches immediately during
compilation rather than at runtime:

```go
// Compile-time check to ensure Extractor implements the source.Extractor
// interface.
var _ source.Extractor = (*Extractor)(nil)
```

Place this check immediately after the type definition and before any
methods. 

## Function Signatures

Functions that perform I/O, may be canceled, or need to respect timeouts
must accept `context.Context` as their first parameter. This is enforced
by the `contextcheck` linter and follows Go conventions:

```go
func (s *Book) GetBook(ctx context.Context, isbn string) (*book.Metadata, error) {
	// ...
}
```

Even if your function doesn't currently use the context, include it if
there's any possibility that future changes might need cancellation or
timeout support. Adding context later requires changing all call sites,
which is much more disruptive than including it from the start.

## Whitespace

This may be a hot take, but generous use of whitespace improves
readability.

Insert blank lines after import blocks, between declaration groups
(constants, variables, types, functions), between logical sections
within functions, and after struct definitions.

The goal is to create visual boundaries that help readers understand the
code's structure without needing to parse every line.

## Linter Compliance

The project uses `golangci-lint` with a comprehensive configuration that
enables a shit ton of linters. Try to understand the philosophy behind
these linters so you can write code that passes them naturally rather
than fighting against them.

The `nolintlint` configuration requires both specific linter names and
explanations when you need to disable a check.

Never use a blanket `//nolint` comment. Instead, specify exactly which
linter you're disabling and why:

```go
func (db *DB) BeginTx(ctx context.Context, opts pgx.TxOptions) (pgx.Tx, error) { //nolint:ireturn // wrapper for sqlc-generated function
	// ...
}
```

## Constructor Functions

Constructor functions follow the `New<Type>()` naming convention and
return pointers to concrete types. They should perform only
initialization, not complex logic or I/O. 

Constructors often augment injected loggers with component-specific
context:

```go
func NewBook(logger *slog.Logger, db database.Store, merger source.Merger, extractors ...source.Extractor) *Book {
	return &Book{
		db:         db,
		extractors: extractors,
		merger:     merger,
		logger: logger.With(
			slog.String("component", "BookService"),
		),
	}
}
```

This pattern ensures all log messages from the service are tagged with
their source, making debugging and filtering much easier.

## Database Patterns

The database layer uses SQLC to generate type-safe Go code from SQL
queries. The generated code lives in `internal/database/gendb/` and
**should never be modified by hand**. When you need to change database
operations, modify the SQL in `internal/database/gendb/config/query.sql`
and regenerate the code using `make generate/sql`.

Migrations follow a numbered naming scheme (`000001_description.up.sql`
and `000001_description.down.sql`). Both up and down migrations must be
provided for every schema change. Before committing migrations or query
changes, run `make lint/sql` to catch SQL-specific issues.
