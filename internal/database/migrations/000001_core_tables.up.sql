SET lock_timeout = '1s';
SET statement_timeout = '5s';

CREATE TABLE IF NOT EXISTS publishers (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS contributors (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS series (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    complete BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS subject_categories (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    category_type TEXT NOT NULL CHECK (
        category_type IN ('genre', 'mood', 'content_warning')
    ),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    CONSTRAINT uk_subject_name_type UNIQUE (name, category_type)
);

CREATE TABLE IF NOT EXISTS books (
    id UUID PRIMARY KEY,
    isbn13 TEXT CHECK (isbn13 IS NULL OR LENGTH(isbn13) = 13),
    isbn10 TEXT CHECK (isbn10 IS NULL OR LENGTH(isbn10) = 10),
    title TEXT NOT NULL,
    subtitle TEXT,
    publisher_id UUID REFERENCES publishers (id),
    publication_date DATE,
    edition TEXT,
    format TEXT,
    print_type TEXT,
    pages BIGINT CHECK (pages IS NULL OR pages > 0),
    language TEXT DEFAULT 'en',
    maturity_rating TEXT DEFAULT 'NOT_MATURE',
    cover_url TEXT,
    description_short TEXT,
    description_full TEXT,
    description_excerpt TEXT,
    review_count BIGINT DEFAULT 0 CHECK (review_count >= 0),
    rating DECIMAL(3, 2) CHECK (
        rating IS NULL OR (rating >= 0 AND rating <= 5)
    ),
    ratings_count BIGINT DEFAULT 0 CHECK (ratings_count >= 0),
    msrp_cents BIGINT CHECK (msrp_cents IS NULL OR msrp_cents >= 0),
    currency TEXT DEFAULT 'USD',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT uk_isbn13 UNIQUE (isbn13),
    CONSTRAINT uk_isbn10 UNIQUE (isbn10)
);
