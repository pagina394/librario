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
WHERE
    publisher_name = sqlc.arg(publisher_name)
    AND NOT EXISTS (SELECT 1 FROM inserted)
LIMIT 1;

-- name: GetPublisherByID :one
SELECT * FROM publisher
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
    SELECT
        uuidv7() AS id,
        contributor_name
    FROM input_contributors
    ON CONFLICT (contributor_name) DO NOTHING
    RETURNING id, contributor_name
)

SELECT
    coalesce(i.id, c.id) AS id,
    coalesce(i.contributor_name, c.contributor_name) AS contributor_name
FROM input_contributors AS ic
LEFT JOIN inserted AS i ON ic.contributor_name = i.contributor_name
LEFT JOIN
    contributor AS c
    ON ic.contributor_name = c.contributor_name AND i.contributor_name IS NULL;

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
    SELECT
        uuidv7() AS id,
        collection_name,
        complete
    FROM input_collection
    ON CONFLICT (collection_name) DO UPDATE
        SET complete = excluded.complete
    RETURNING id, collection_name, complete
)

SELECT
    id,
    collection_name,
    complete
FROM inserted;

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
    SELECT
        uuidv7() AS id,
        subject_name,
        subject_type
    FROM input_subjects
    ON CONFLICT (subject_name, subject_type) DO NOTHING
    RETURNING id, subject_name, subject_type
)

SELECT
    coalesce(i.id, sc.id) AS id,
    coalesce(i.subject_name, sc.subject_name) AS subject_name,
    coalesce(i.subject_type, sc.subject_type) AS subject_type
FROM input_subjects AS s
LEFT JOIN inserted AS i
    ON s.subject_name = i.subject_name AND s.subject_type = i.subject_type
LEFT JOIN subject AS sc
    ON
        s.subject_name = sc.subject_name
        AND s.subject_type = sc.subject_type
        AND i.subject_name IS NULL;

-- ============================================================================
-- Book Link Queries
-- ============================================================================

-- name: AddBookLinksBatch :exec
INSERT INTO book_link (id, book_id, edition_id, title, url)
SELECT
    uuidv7(),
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
WHERE book_id = sqlc.arg(book_id)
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
INSERT INTO book (id)
VALUES (uuidv7())
RETURNING id;

-- ============================================================================
-- Edition Queries
-- ============================================================================

-- name: CreateEdition :exec
INSERT INTO edition (
    id, book_id, edition_name, publisher_id, title, subtitle,
    publication_date, media_type, isbn, asin, oclc,
    description_short, description_excerpt, description_full,
    page_count, lang, is_translation, country,
    msrp, msrp_currency,
    is_mature, review_count, rating_count, rating_average
) VALUES (
    sqlc.arg(id),
    sqlc.arg(book_id),
    sqlc.arg(edition_name),
    sqlc.arg(publisher_id),
    sqlc.arg(title), sqlc.arg(subtitle), sqlc.arg(publication_date),
    sqlc.arg(media_type), sqlc.arg(isbn), sqlc.arg(asin), sqlc.arg(oclc),
    sqlc.arg(description_short),
    sqlc.arg(description_excerpt),
    sqlc.arg(description_full),
    sqlc.arg(page_count),
    sqlc.arg(lang),
    sqlc.arg(is_translation),
    sqlc.arg(country),
    sqlc.arg(msrp), sqlc.arg(msrp_currency),
    sqlc.arg(is_mature),
    sqlc.arg(review_count),
    sqlc.arg(rating_count),
    sqlc.arg(rating_average)
);

-- name: UdateEdition :exec
UPDATE edition SET
    book_id = sqlc.arg(book_id),
    edition_name = sqlc.arg(edition_name),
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
    page_count = sqlc.arg(page_count),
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

-- name: UpsertEdition :one
INSERT INTO edition (
    id,
    book_id,
    edition_name,
    publisher_id,
    title,
    subtitle,
    publication_date,
    publication_date_precision,
    media_type,
    isbn,
    asin,
    oclc,
    description_short,
    description_excerpt,
    description_full,
    page_count,
    lang,
    is_translation,
    country,
    msrp,
    msrp_currency,
    is_mature,
    review_count,
    rating_count,
    rating_average
) VALUES (
    sqlc.arg(edition_id),
    sqlc.arg(book_id),
    sqlc.arg(edition_name),
    sqlc.arg(publisher_id),
    sqlc.arg(title),
    sqlc.arg(subtitle),
    sqlc.arg(publication_date),
    sqlc.arg(publication_date_precision),
    sqlc.arg(media_type),
    sqlc.arg(isbn),
    sqlc.arg(asin),
    sqlc.arg(oclc),
    sqlc.arg(description_short),
    sqlc.arg(description_excerpt),
    sqlc.arg(description_full),
    sqlc.arg(page_count),
    sqlc.arg(lang),
    sqlc.arg(is_translation),
    sqlc.arg(country),
    sqlc.arg(msrp),
    sqlc.arg(msrp_currency),
    sqlc.arg(is_mature),
    sqlc.arg(review_count),
    sqlc.arg(rating_count),
    sqlc.arg(rating_average)
)
ON CONFLICT (id) DO UPDATE
    SET
        book_id = sqlc.arg(book_id),
        edition_name = sqlc.arg(edition_name),
        publisher_id = sqlc.arg(publisher_id),
        title = sqlc.arg(title),
        subtitle = sqlc.arg(subtitle),
        publication_date = sqlc.arg(publication_date),
        publication_date_precision = sqlc.arg(publication_date_precision),
        media_type = sqlc.arg(media_type),
        isbn = sqlc.arg(isbn),
        asin = sqlc.arg(asin),
        oclc = sqlc.arg(oclc),
        description_short = sqlc.arg(description_short),
        description_excerpt = sqlc.arg(description_excerpt),
        description_full = sqlc.arg(description_full),
        page_count = sqlc.arg(page_count),
        lang = sqlc.arg(lang),
        is_translation = sqlc.arg(is_translation),
        country = sqlc.arg(country),
        msrp = sqlc.arg(msrp),
        msrp_currency = sqlc.arg(msrp_currency),
        is_mature = sqlc.arg(is_mature),
        review_count = sqlc.arg(review_count),
        rating_count = sqlc.arg(rating_count),
        rating_average = sqlc.arg(rating_average)
RETURNING *;

-- name: GetEditionByID :one
SELECT * FROM edition
WHERE id = sqlc.arg(edition_id)
LIMIT 1;

-- name: GetEditionByISBN :one
SELECT * FROM edition
WHERE isbn = sqlc.arg(isbn)
LIMIT 1;

-- ============================================================================
-- Edition Contributor Queries
-- ============================================================================

-- name: AddEditionContributorsBatch :exec
INSERT INTO edition_contributor (
    id, edition_id, contributor_id, contributor_role, order_index
)
SELECT
    uuidv7(),
    sqlc.arg(edition_id)::uuid,
    unnest(sqlc.arg(contributor_id)::uuid[]),
    unnest(sqlc.arg(contributor_role)::contributor_role[]),
    unnest(sqlc.arg(order_index)::bigint[])
ON CONFLICT (edition_id, contributor_id, contributor_role)
DO UPDATE SET order_index = excluded.order_index;

-- name: GetEditionContributors :many
SELECT
    c.id,
    c.contributor_name,
    ec.contributor_role,
    ec.order_index
FROM edition_contributor AS ec
INNER JOIN contributor AS c ON ec.contributor_id = c.id
WHERE ec.edition_id = sqlc.arg(edition_id)
ORDER BY ec.order_index, ec.contributor_role, c.contributor_name;

-- ============================================================================
-- Book Collection Queries
-- ============================================================================

-- name: AddBookCollectionBatch :exec
INSERT INTO book_collection (id, book_id, collection_id, collection_index)
SELECT
    uuidv7(),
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
INSERT INTO book_subject (id, book_id, subject_id)
SELECT
    uuidv7(),
    sqlc.arg(book_id)::uuid,
    unnest(sqlc.arg(subject_id)::uuid[])
ON CONFLICT DO NOTHING;

-- name: GetBookGenres :many
SELECT
    s.id,
    s.subject_name
FROM book_subject AS bs
INNER JOIN subject AS s ON bs.subject_id = s.id
WHERE bs.book_id = sqlc.arg(book_id) AND s.subject_type = 'Genre'::subject_type
ORDER BY s.subject_name;

-- name: GetBookMoods :many
SELECT
    s.id,
    s.subject_name
FROM book_subject AS bs
INNER JOIN subject AS s ON bs.subject_id = s.id
WHERE bs.book_id = sqlc.arg(book_id) AND s.subject_type = 'Mood'::subject_type
ORDER BY s.subject_name;

-- name: GetBookContentWarnings :many
SELECT
    s.id,
    s.subject_name
FROM book_subject AS bs
INNER JOIN subject AS s ON bs.subject_id = s.id
WHERE
    bs.book_id = sqlc.arg(book_id)
    AND s.subject_type = 'ContentWarning'::subject_type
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
WHERE
    vendor_name = sqlc.arg(vendor_name)
    AND NOT EXISTS (SELECT 1 FROM inserted)
LIMIT 1;

-- name: GetOrCreateVendorsByNames :many
WITH input_vendors AS (
    SELECT unnest(sqlc.arg(vendor_names)::text[]) AS vendor_name
),

inserted AS (
    INSERT INTO vendor (id, vendor_name)
    SELECT
        uuidv7() AS id,
        vendor_name
    FROM vendor
    ON CONFLICT (vendor_name) DO NOTHING
    RETURNING id, vendor_name
)

SELECT
    coalesce(i.id, v.id) AS id,
    coalesce(i.vendor_name, v.vendor_name) AS vendor_name
FROM input_vendors AS iv
LEFT JOIN inserted AS i ON iv.vendor_name = i.vendor_name
LEFT JOIN
    vendor AS v
    ON iv.vendor_name = v.vendor_name AND i.vendor_name IS NULL;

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
    id, book_id, edition_id, vendor_id, sample_date,
    condition, url, price, currency
)
SELECT
    uuidv7(),
    sqlc.arg(book_id)::uuid,
    sqlc.arg(edition_id)::uuid,
    unnest(sqlc.arg(vendor_id)::uuid[]),
    unnest(sqlc.arg(sample_date)::timestamptz[]),
    unnest(sqlc.arg(condition)::product_condition[]),
    unnest(sqlc.arg(url)::text[]),
    unnest(sqlc.arg(price)::bigint[]),
    unnest(sqlc.arg(currency)::text[]);

-- name: GetBookCurrentPrices :many
WITH latest_prices AS (
    SELECT
        p.*,
        row_number() OVER (
            PARTITION BY vendor_id, book_id, condition, is_rental
            ORDER BY sample_date DESC
        ) AS rn
    FROM vendor_price AS p
)

SELECT
    lp.id,
    lp.sample_date,
    lp.vendor_id,
    v.vendor_name,
    lp.book_id,
    lp.edition_id,
    lp.condition,
    lp.is_rental,
    lp.url,
    lp.price,
    lp.currency
FROM latest_prices AS lp
LEFT JOIN vendor AS v ON vendor_id = v.id
WHERE book_id = sqlc.arg(book_id) AND rn = 1;
