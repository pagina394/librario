-- ============================================================================
-- Publisher Queries
-- ============================================================================

-- name: GetOrCreatePublisherByName :one
WITH inserted AS (
    INSERT INTO publishers (id, name)
    VALUES (uuidv7(), $1)
    ON CONFLICT (name) DO NOTHING
    RETURNING id
)
SELECT id FROM inserted
UNION ALL
SELECT id FROM publishers
WHERE name = $1
  AND NOT EXISTS (SELECT 1 FROM inserted)
LIMIT 1;

-- name: GetPublisherByID :one
SELECT
    id,
    name,
    created_at,
    updated_at
FROM publishers
WHERE id = $1
LIMIT 1;

-- ============================================================================
-- Contributor Queries
-- ============================================================================

-- name: GetOrCreateContributorsByNames :many
WITH input_contributors AS (
    SELECT unnest($1::text[]) AS name
),
inserted AS (
    INSERT INTO contributors (id, name)
    SELECT uuidv7(), name
    FROM input_contributors
    ON CONFLICT (name) DO NOTHING
    RETURNING id, name
)
SELECT
    COALESCE(i.id, c.id) AS id,
    COALESCE(i.name, c.name) AS name
FROM input_contributors ic
LEFT JOIN inserted i ON i.name = ic.name
LEFT JOIN contributors c ON c.name = ic.name AND i.name IS NULL;

-- ============================================================================
-- Series Queries
-- ============================================================================

-- name: GetOrCreateSeriesBatch :many
WITH input_series AS (
    SELECT
        unnest($1::text[]) AS name,
        unnest($2::boolean[]) AS complete
),
inserted AS (
    INSERT INTO series (id, name, complete)
    SELECT uuidv7(), name, complete
    FROM input_series
    ON CONFLICT (name) DO UPDATE
        SET complete = excluded.complete
    RETURNING id, name, complete
)
SELECT id, name, complete FROM inserted;

-- ============================================================================
-- Subject Category Queries
-- ============================================================================

-- name: GetOrCreateSubjectCategoriesBatch :many
WITH input_categories AS (
    SELECT
        unnest($1::text[]) AS name,
        unnest($2::text[]) AS category_type
),
inserted AS (
    INSERT INTO subject_categories (id, name, category_type)
    SELECT uuidv7(), name, category_type
    FROM input_categories
    ON CONFLICT (name, category_type) DO NOTHING
    RETURNING id, name, category_type
)
SELECT
    COALESCE(i.id, sc.id) AS id,
    COALESCE(i.name, sc.name) AS name,
    COALESCE(i.category_type, sc.category_type) AS category_type
FROM input_categories ic
LEFT JOIN inserted i
    ON i.name = ic.name AND i.category_type = ic.category_type
LEFT JOIN subject_categories sc
    ON sc.name = ic.name
    AND sc.category_type = ic.category_type
    AND i.name IS NULL;

-- ============================================================================
-- Book Link Queries
-- ============================================================================

-- name: AddBookLinksBatch :exec
INSERT INTO book_links (book_id, name, url, display_order)
SELECT
    $1::uuid,
    unnest($2::text[]),
    unnest($3::text[]),
    unnest($4::bigint[])
ON CONFLICT (book_id, url) DO UPDATE
    SET
        name = excluded.name,
        display_order = excluded.display_order;

-- name: GetBookLinks :many
SELECT
    id,
    name,
    url,
    display_order
FROM book_links
WHERE book_id = $1
ORDER BY display_order, name;

-- name: DeleteBookLinks :exec
DELETE FROM book_links
WHERE book_id = $1;

-- ============================================================================
-- Book Queries
-- ============================================================================

-- name: UpsertBook :one
INSERT INTO books (
    id, isbn13, isbn10, title, subtitle, publisher_id,
    publication_date, edition, format, pages, language,
    maturity_rating, cover_url, description_short,
    description_full, description_excerpt,
    review_count, rating, ratings_count,
    msrp_cents, currency, print_type
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10, $11,
    $12, $13, $14,
    $15, $16,
    $17, $18, $19,
    $20, $21, $22
)
ON CONFLICT (id) DO UPDATE
    SET
        isbn13 = coalesce(excluded.isbn13, books.isbn13),
        isbn10 = coalesce(excluded.isbn10, books.isbn10),
        title = excluded.title,
        subtitle = excluded.subtitle,
        publisher_id = coalesce(excluded.publisher_id, books.publisher_id),
        publication_date
        = coalesce(excluded.publication_date, books.publication_date),
        edition = coalesce(excluded.edition, books.edition),
        format = coalesce(excluded.format, books.format),
        pages = coalesce(excluded.pages, books.pages),
        language = coalesce(excluded.language, books.language),
        maturity_rating
        = coalesce(excluded.maturity_rating, books.maturity_rating),
        cover_url = coalesce(excluded.cover_url, books.cover_url),
        description_short
        = coalesce(excluded.description_short, books.description_short),
        description_full
        = coalesce(excluded.description_full, books.description_full),
        description_excerpt
        = coalesce(excluded.description_excerpt, books.description_excerpt),
        review_count = greatest(excluded.review_count, books.review_count),
        rating = coalesce(excluded.rating, books.rating),
        ratings_count = greatest(excluded.ratings_count, books.ratings_count),
        msrp_cents = coalesce(excluded.msrp_cents, books.msrp_cents),
        currency = coalesce(excluded.currency, books.currency),
        print_type = coalesce(excluded.print_type, books.print_type)
RETURNING *;

-- name: GetBookByISBN13 :one
SELECT
    id,
    isbn13,
    isbn10,
    title,
    subtitle,
    publisher_id,
    publication_date,
    edition,
    format,
    print_type,
    pages,
    language,
    maturity_rating,
    cover_url,
    description_short,
    description_full,
    description_excerpt,
    review_count,
    rating,
    ratings_count,
    msrp_cents,
    currency,
    created_at,
    updated_at
FROM books
WHERE isbn13 = $1
LIMIT 1;

-- name: GetBookByISBN10 :one
SELECT
    id,
    isbn13,
    isbn10,
    title,
    subtitle,
    publisher_id,
    publication_date,
    edition,
    format,
    print_type,
    pages,
    language,
    maturity_rating,
    cover_url,
    description_short,
    description_full,
    description_excerpt,
    review_count,
    rating,
    ratings_count,
    msrp_cents,
    currency,
    created_at,
    updated_at
FROM books
WHERE isbn10 = $1
LIMIT 1;

-- ============================================================================
-- Book Contributor Queries
-- ============================================================================

-- name: AddBookContributorsBatch :exec
INSERT INTO book_contributors (book_id, contributor_id, role, display_order)
SELECT
    $1::uuid,
    unnest($2::uuid[]),
    unnest($3::text[]),
    unnest($4::bigint[])
ON CONFLICT (book_id, contributor_id, role)
DO UPDATE SET display_order = excluded.display_order;

-- name: GetBookContributors :many
SELECT
    c.id,
    c.name,
    bc.role,
    bc.display_order
FROM book_contributors AS bc
INNER JOIN contributors AS c ON bc.contributor_id = c.id
WHERE bc.book_id = $1
ORDER BY bc.display_order, bc.role, c.name;

-- ============================================================================
-- Book Series Queries
-- ============================================================================

-- name: AddBookSeriesBatch :exec
INSERT INTO book_series (book_id, series_id, position)
SELECT
    $1::uuid,
    unnest($2::uuid[]),
    unnest($3::double precision[])
ON CONFLICT (book_id, series_id)
DO UPDATE SET position = excluded.position;

-- name: GetBookSeries :many
SELECT
    s.id,
    s.name,
    s.complete,
    bs.position
FROM book_series AS bs
INNER JOIN series AS s ON bs.series_id = s.id
WHERE bs.book_id = $1
ORDER BY bs.position NULLS LAST, s.name;

-- ============================================================================
-- Book Subject Queries
-- ============================================================================

-- name: AddBookSubjectsBatch :exec
INSERT INTO book_subjects (book_id, subject_category_id)
SELECT
    $1::uuid,
    unnest($2::uuid[])
ON CONFLICT DO NOTHING;

-- name: GetBookGenres :many
SELECT
    sc.id,
    sc.name
FROM book_subjects AS bs
INNER JOIN subject_categories AS sc ON bs.subject_category_id = sc.id
WHERE bs.book_id = $1 AND sc.category_type = 'genre'
ORDER BY sc.name;

-- name: GetBookMoods :many
SELECT
    sc.id,
    sc.name
FROM book_subjects AS bs
INNER JOIN subject_categories AS sc ON bs.subject_category_id = sc.id
WHERE bs.book_id = $1 AND sc.category_type = 'mood'
ORDER BY sc.name;

-- name: GetBookContentWarnings :many
SELECT
    sc.id,
    sc.name
FROM book_subjects AS bs
INNER JOIN subject_categories AS sc ON bs.subject_category_id = sc.id
WHERE bs.book_id = $1 AND sc.category_type = 'content_warning'
ORDER BY sc.name;

-- ============================================================================
-- Vendor Price Queries
-- ============================================================================

-- name: AddVendorPricesBatch :exec
INSERT INTO vendor_prices (
    book_id, vendor_name, price_cents,
    condition, url, last_checked, is_current
)
SELECT
    $1::uuid,
    unnest($2::text[]),
    unnest($3::bigint[]),
    unnest($4::text[]),
    unnest($5::text[]),
    unnest($6::timestamptz[]),
    unnest($7::boolean[]);

-- name: GetBookCurrentPrices :many
SELECT
    id,
    vendor_name,
    price_cents,
    condition,
    url,
    last_checked
FROM vendor_prices
WHERE book_id = $1 AND is_current = TRUE
ORDER BY price_cents ASC, vendor_name ASC;
