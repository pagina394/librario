-- ============================================================================
-- Publisher Queries
-- ============================================================================

-- name: GetOrCreatePublisherByName :one
WITH inserted AS (
    INSERT INTO publisher (id, publisher_name)
    VALUES (uuidv7(), sqlc.arg(publisher_name))
    ON CONFLICT (publisher_name) DO NOTHING
    RETURNING id
)
SELECT id FROM inserted
UNION ALL
SELECT id FROM publisher
WHERE publisher_name = sqlc.arg(publisher_name)
  AND NOT EXISTS (SELECT 1 FROM inserted)
LIMIT 1;

-- name: GetPublisherByID :one
SELECT
    id,
    publisher_name,
    description,
    url
FROM publisher
WHERE id = sqlc.arg(id)
LIMIT 1;

-- ============================================================================
-- Contributor Queries
-- ============================================================================

-- name: GetOrCreateContributorsByNames :many
WITH input_contributors AS (
    SELECT unnest(sqlc.arg(contributor_names)::text[]) AS contributor_name
),
inserted AS (
    INSERT INTO contributor (id, contributor_name)
    SELECT uuidv7(), contributor_name
    FROM input_contributors
    ON CONFLICT (contributor_name) DO NOTHING
    RETURNING id, contributor_name
)
SELECT
    COALESCE(i.id, c.id) AS id,
    COALESCE(i.contributor_name, c.contributor_name) AS name
FROM input_contributors ic
LEFT JOIN inserted i ON i.contributor_name = ic.contributor_name
LEFT JOIN contributor c ON c.contributor_name = ic.contributor_name AND i.contributor_name IS NULL;

-- ============================================================================
-- Collection Queries
-- ============================================================================

-- name: GetOrCreateCollectionBatch :many
WITH input_collection AS (
    SELECT
        unnest(sqlc.arg(collection_name)::text[]) AS collection_name,
        unnest(sqlc.arg(complete)::boolean[]) AS complete
),
inserted AS (
    INSERT INTO collection (id, collection_name, complete)
    SELECT uuidv7(), collection_name, complete
    FROM input_collection
    ON CONFLICT (collection_name) DO UPDATE
        SET complete = excluded.complete
    RETURNING id, collection_name, complete
)
SELECT id, collection_name, complete FROM inserted;

-- ============================================================================
-- Subject Queries
-- ============================================================================

-- name: GetOrCreateSubjectBatch :many
WITH input_subjects AS (
    SELECT
        unnest(sqlc.arg(subject_name)::text[]) AS subject_name,
        unnest(sqlc.arg(subject_type)::subject_type[]) AS subject_type
),
inserted AS (
    INSERT INTO subject (id, subject_name, subject_type)
    SELECT uuidv7(), subject_name, subject_type
    FROM input_subjects
    ON CONFLICT (subject_name, subject_type) DO NOTHING
    RETURNING id, subject_name, subject_type
)
SELECT
    COALESCE(i.id, sc.id) AS id,
    COALESCE(i.subject_name, sc.subject_name) AS subject_name,
    COALESCE(i.subject_type, sc.subject_type) AS subject_type
FROM input_subjects s
LEFT JOIN inserted i
    ON i.subject_name = s.subject_name AND i.subject_type = s.subject_type
LEFT JOIN subject sc
    ON sc.subject_name = s.subject_name
    AND sc.subject_type = s.subject_type
    AND i.subject_name IS NULL;

-- ============================================================================
-- Book Link Queries
-- ============================================================================

-- name: AddBookLinksBatch :exec
INSERT INTO book_link (book_id, edition_id, title, url)
SELECT
    sqlc.arg(book_id)::uuid,
    sqlc.arg(edition_id)::uuid,
    unnest(sqlc.arg(title)::text[]),
    unnest(sqlc.arg(url)::text[])
ON CONFLICT (book_id, url) DO UPDATE
    SET
        title = excluded.title,
        edition_id = excluded.edition_id;

-- name: GetBookLinks :many
SELECT
    id,
    edition_id,
    title,
    url
FROM book_link
WHERE book_id = sqlc.arg(book_link)
ORDER BY title;

-- name: DeleteBookLinksByBook :exec
DELETE FROM book_link
WHERE book_id = sqlc.arg(book_id);

-- name: DeleteBookLinksById :exec
DELETE FROM book_link
WHERE id = sqlc.arg(id);

-- ============================================================================
-- Book Queries
-- ============================================================================

-- name: GetBookByID :one
SELECT
    id,
    hardcover_slug
FROM book
WHERE id = sqlc.arg(id)
LIMIT 1;

-- name: CreateBook :one
INSERT INTO book (id, hardcover_slug)
    VALUES (uuidv7(), sqlc.arg(hardcover_slug))
    RETURNING id, hardcover_slug;

-- ============================================================================
-- Edition Queries
-- ============================================================================

-- name: CreateEdition :exec
INSERT INTO edition (
    id, book_id, publisher_id, title, subtitle,
    publication_date, media_type, isbn, asin, oclc,
    description_short, description_excerpt, description_full,
    lang, is_translation, country,
    msrp, msrp_currency,
    is_mature, review_count, rating_count, rating_average
) VALUES (
    sqlc.arg(id), sqlc.arg(book_id), sqlc.arg(publisher_id), sqlc.arg(title), sqlc.arg(subtitle),
    sqlc.arg(publication_date), sqlc.arg(media_type), sqlc.arg(isbn), sqlc.arg(asin), sqlc.arg(oclc),
    sqlc.arg(description_short), sqlc.arg(description_excerpt), sqlc.arg(description_full),
    sqlc.arg(lang), sqlc.arg(is_translation), sqlc.arg(country),
    sqlc.arg(msrp), sqlc.arg(msrp_currency),
    sqlc.arg(is_mature), sqlc.arg(review_count), sqlc.arg(rating_count), sqlc.arg(rating_average)
);

-- name: UdateEdition :exec
UPDATE edition SET
    book_id = sqlc.arg(book_id),
    publisher_id = sqlc.arg(publisher_id),
    title = sqlc.arg(title),
    subtitle = sqlc.arg(subtitle),
    publication_date = sqlc.arg(publication_date),
    media_type = sqlc.arg(media_type),
    isbn = sqlc.arg(isbn),
    asin = sqlc.arg(asin),
    oclc = sqlc.arg(oclc),
    description_short = sqlc.arg(description_short),
    description_excerpt = sqlc.arg(description_excerpt),
    description_full = sqlc.arg(description_full),
    lang = sqlc.arg(lang),
    is_translation = sqlc.arg(is_translation),
    country = sqlc.arg(country),
    msrp = sqlc.arg(msrp),
    msrp_currency = sqlc.arg(msrp_currency),
    is_mature = sqlc.arg(is_mature),
    review_count = sqlc.arg(review_count),
    rating_count = sqlc.arg(rating_count),
    rating_average = sqlc.arg(rating_average)
WHERE id = sqlc.arg(edition_id);

-- name: GetEditionByID :one
SELECT
    book_id,
    publisher_id,
    title,
    subtitle,
    publication_date,
    media_type,
    isbn,
    asin,
    oclc,
    description_short,
    description_excerpt,
    description_full,
    lang,
    is_translation,
    country,
    msrp,
    msrp_currency,
    is_mature,
    review_count,
    rating_count,
    rating_average
FROM edition
WHERE id = sqlc.arg(edition_id)
LIMIT 1;

-- name: GetEditionByISBN :one
SELECT
    book_id,
    publisher_id,
    title,
    subtitle,
    publication_date,
    media_type,
    isbn,
    asin,
    oclc,
    description_short,
    description_excerpt,
    description_full,
    lang,
    is_translation,
    country,
    msrp,
    msrp_currency,
    is_mature,
    review_count,
    rating_count,
    rating_average
FROM edition
WHERE isbn = sqlc.arg(isbn)
LIMIT 1;

-- -- ============================================================================
-- -- Book Contributor Queries
-- -- ============================================================================

-- name: AddBookContributorsBatch :exec
INSERT INTO book_contributor (edition_id, contributor_id, contributor_role, order_index)
SELECT
    sqlc.arg(edition_id)::uuid,
    unnest(sqlc.arg(contributor_id)::uuid[]),
    unnest(sqlc.arg(contributor_role)::contributor_role[]),
    unnest(sqlc.arg(order_index)::bigint[])
ON CONFLICT (edition_id, contributor_id, contributor_role)
DO UPDATE SET order_index = excluded.order_index;

-- name: GetBookContributors :many
SELECT
    c.id,
    c.contributor_name,
    bc.contributor_role,
    bc.order_index
FROM book_contributor AS bc
INNER JOIN contributor AS c ON bc.contributor_id = c.id
WHERE bc.edition_id = sqlc.arg(edition_id)
ORDER BY bc.order_index, bc.contributor_role, c.contributor_name;

-- ============================================================================
-- Book Collection Queries
-- ============================================================================

-- name: AddBookCollectionBatch :exec
INSERT INTO book_collection (book_id, collection_id, collection_index)
SELECT
    sqlc.arg(book_id)::uuid,
    unnest(sqlc.arg(collection_id)::uuid[]),
    unnest(sqlc.arg(collection_index)::double precision[])
ON CONFLICT (book_id, collection_id)
DO UPDATE SET collection_index = excluded.collection_index;

-- name: GetBookCollection :many
SELECT
    c.id,
    c.collection_name,
    c.complete,
    bc.collection_index
FROM book_collection AS bc
INNER JOIN collection AS c ON bc.collection_id = c.id
WHERE bc.book_id = $1
ORDER BY bc.collection_index NULLS LAST, c.collection_name;

-- ============================================================================
-- Book Subject Queries
-- ============================================================================

-- name: AddBookSubjectsBatch :exec
INSERT INTO book_subject (book_id, subject_id)
SELECT
    sqlc.arg(book_id)::uuid,
    unnest(sqlc.arg(subject_id)::uuid[])
ON CONFLICT DO NOTHING;

-- name: GetBookGenres :many
SELECT
    s.id,
    s.subject_name
FROM book_subject AS bs
INNER JOIN subject AS s ON bs.subject_id = s.id
WHERE bs.book_id = sqlc.arg(book_id) AND s.subject_type = 'GENRE'::subject_type
ORDER BY s.subject_name;

-- name: GetBookMoods :many
SELECT
    s.id,
    s.subject_name
FROM book_subject AS bs
INNER JOIN subject AS s ON bs.subject_id = s.id
WHERE bs.book_id = sqlc.arg(book_id) AND s.subject_type = 'MOOD'::subject_type
ORDER BY s.subject_name;

-- name: GetBookContentWarnings :many
SELECT
    s.id,
    s.subject_name
FROM book_subject AS bs
INNER JOIN subject AS s ON bs.subject_id = s.id
WHERE bs.book_id = sqlc.arg(book_id) AND s.subject_type = 'CONTENT_WARNING'::subject_type
ORDER BY s.subject_name;

-- ============================================================================
-- Vendor Queries
-- ============================================================================

-- name: GetOrCreateVendorByName :one
WITH inserted AS (
    INSERT INTO vendor (id, vendor_name)
    VALUES (uuidv7(), sqlc.arg(vendor_name))
    ON CONFLICT (vendor_name) DO NOTHING
    RETURNING id
)
SELECT id FROM inserted
UNION ALL
SELECT id FROM vendor
WHERE vendor_name = sqlc.arg(vendor_name)
  AND NOT EXISTS (SELECT 1 FROM inserted)
LIMIT 1;

-- name: GetVendorByID :one
SELECT
    id,
    vendor_name,
    description,
    url
FROM vendor
WHERE id = sqlc.arg(id)
LIMIT 1;

-- ============================================================================
-- Vendor Price Queries
-- ============================================================================

-- name: AddVendorPricesBatch :exec
INSERT INTO vendor_price (
    book_id, vendor_id, sample_date,
    condition, url, price, currency
)
SELECT
    sqlc.arg(book_id)::uuid,
    unnest(sqlc.arg(vendor_id)::uuid[]),
    unnest(sqlc.arg(sample_date)::timestamptz[]),
    unnest(sqlc.arg(condition)::product_condition[]),
    unnest(sqlc.arg(url)::text[]),
    unnest(sqlc.arg(price)::bigint[]),
    unnest(sqlc.arg(currency)::text[]);

-- name: GetBookCurrentPrices :many
WITH latest_prices AS (
    SELECT p.*, ROW_NUMBER() OVER (
        PARTITION BY vendor_id, book_id, condition, is_rental
        ORDER BY sample_date DESC
    ) AS rn
    FROM vendor_price AS p
)
SELECT 
    id,
    sample_date,
    vendor_id,
    book_id,
    edition_id,
    condition,
    is_rental,
    url,
    price,
    currency
FROM latest_prices WHERE book_id = sqlc.arg(book_id) AND rn = 1;
