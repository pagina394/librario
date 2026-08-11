-- SPDX-FileCopyrightText: 2026 The Página 394 Team <hello@pagina394.com>
--
-- SPDX-License-Identifier: AGPL-3.0-only

CREATE TYPE media_type AS ENUM (
    'Paperback',
    'Hardcover',
    'Magazine',
    'Ebook',
    'Audiobook'
);

CREATE TABLE book (
    id uuid PRIMARY KEY,
    -- Hardcover API slug, if known
    hardcover_slug text UNIQUE,
    review_count bigint,
    rating_count bigint,
    rating_average real
);

CREATE TABLE publisher (
    id uuid PRIMARY KEY,
    publisher_name text NOT NULL,
    description text,
    url text
);

CREATE TYPE date_precision AS ENUM (
    'Y',
    'YM',
    'YMD'
);

CREATE TABLE edition (
    id uuid PRIMARY KEY,
    ingress_date timestamp with time zone NOT NULL DEFAULT now(),

    book_id uuid NOT NULL REFERENCES book (id),
    publisher_id uuid REFERENCES publisher (id),

    -- Name of the specific edition, e.g "2nd Edition"
    edition_name text,

    title text NOT NULL,
    subtitle text,
    publication_date date,
    publication_date_precision date_precision,
    media_type media_type,
    isbn varchar(13) UNIQUE,
    asin varchar(10) UNIQUE,
    oclc bigint UNIQUE,

    description_short text,
    description_excerpt text,
    description_full text,

    page_count bigint,

    -- ISO 639-3 language code, null for books with no linguistic content
    lang varchar(3),
    is_translation boolean,

    -- ISO 3166 alpha-2 country code, null for worldwide release/unknown
    country varchar(2),

    -- Units in the smallest demonination, e.g. cents USD or Yen JPY
    msrp bigint,
    -- ISO 4217 currency code
    msrp_currency varchar(3),

    is_mature boolean,
    review_count bigint,
    rating_count bigint,
    rating_average real,

    CHECK ((publication_date IS NULL) = (publication_date_precision IS NULL))
);

CREATE INDEX edition_title_ix ON edition (title);
CREATE INDEX edition_subtitle_ix ON edition (subtitle);
CREATE INDEX edition_lang_ix ON edition (lang);

-- A link related to a book, e.g. where to obtain it
CREATE TABLE book_link (
    id uuid PRIMARY KEY,

    book_id uuid NOT NULL REFERENCES book (id),
    edition_id uuid REFERENCES edition (id),

    title text NOT NULL,
    url text NOT NULL
);

CREATE TYPE contributor_role AS ENUM (
    'Author',
    'Editor',
    'Translator',
    'Artist',
    'Other',
    'Unknown'
);

CREATE TABLE contributor (
    id uuid PRIMARY KEY,
    contributor_name text NOT NULL
);

CREATE INDEX contributor_name_ix ON contributor (contributor_name);

CREATE TABLE edition_contributor (
    id uuid PRIMARY KEY,

    contributor_id uuid REFERENCES contributor (id) NOT NULL,
    contributor_role contributor_role NOT NULL,
    edition_id uuid REFERENCES edition (id) NOT NULL,

    order_index bigint NOT NULL DEFAULT 0
);

CREATE UNIQUE INDEX edition_contributor_index ON
edition_contributor (contributor_id, contributor_role, edition_id);

CREATE TYPE subject_type AS ENUM (
    'Genre',
    'ContentWarning',
    'Mood'
);

CREATE TABLE subject (
    id uuid PRIMARY KEY,
    subject_type subject_type NOT NULL,
    subject_name text NOT NULL
);

CREATE UNIQUE INDEX subject_index ON
subject (subject_type, subject_name);

CREATE TABLE book_subject (
    id uuid PRIMARY KEY,

    book_id uuid NOT NULL REFERENCES book (id),
    subject_id uuid NOT NULL REFERENCES subject (id)
);

CREATE UNIQUE INDEX book_subject_index ON
book_subject (book_id, subject_id);

-- A collection of related books, e.g. a trilogy
CREATE TABLE collection (
    id uuid PRIMARY KEY,
    collection_name text NOT NULL,
    complete boolean NOT NULL
);

CREATE INDEX collection_name_ix ON collection (collection_name);

CREATE TABLE book_collection (
    id uuid PRIMARY KEY,
    book_id uuid NOT NULL REFERENCES book (id),
    collection_id uuid NOT NULL REFERENCES collection (id),
    collection_index double precision
);

CREATE UNIQUE INDEX book_collection_index ON
book_collection (collection_id, collection_index);

-- Vendor from which users can purchase books
CREATE TABLE vendor (
    id uuid PRIMARY KEY,
    vendor_name text NOT NULL,
    description text,
    url text
);

CREATE INDEX vendor_name_ix ON vendor (vendor_name);

CREATE TYPE product_condition AS ENUM (
    'New',
    'Used',
    'Refurbished'
);

-- Sample of a price from a given vendor at a given moment for a given book
CREATE TABLE vendor_price (
    id uuid PRIMARY KEY,
    sample_date timestamp with time zone NOT NULL DEFAULT now(),

    vendor_id uuid NOT NULL REFERENCES vendor (id),
    book_id uuid NOT NULL REFERENCES book (id),
    -- null if the specific edition is unknown or unclear
    edition_id uuid REFERENCES edition (id),

    -- null if non-applicable, e.g. for ebooks
    condition product_condition,
    is_rental boolean NOT NULL,
    url text NOT NULL,

    -- Units in the smallest demonination, e.g. cents USD or Yen JPY
    price bigint NOT NULL,
    -- ISO 4217 currency code
    currency varchar(3) NOT NULL
);

CREATE TYPE extractor AS ENUM (
    'GoogleBooks',
    'ISBNdb',
    'Hardcover',
    'OpenLibrary',
    'Goodreads',
    'AnnasArchive'
);

-- Record of each retrieval of book information from an upstream source
CREATE TABLE ingress (
    id uuid PRIMARY KEY,
    ingress_date timestamp with time zone NOT NULL DEFAULT now(),
    extractor extractor NOT NULL,
    -- Raw payload from the extractor from which the ingressed data was
    -- retrieved
    payload json NOT NULL,
    book_id uuid NOT NULL REFERENCES book (id),
    -- If known:
    edition_id uuid REFERENCES edition (id)
);
