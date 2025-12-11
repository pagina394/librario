SET lock_timeout = '1s';
SET statement_timeout = '5s';

CREATE TABLE IF NOT EXISTS book_contributors (
    book_id UUID NOT NULL REFERENCES books (id) ON DELETE CASCADE,
    contributor_id UUID NOT NULL REFERENCES contributors (id),
    role TEXT NOT NULL,
    display_order BIGINT DEFAULT 0,
    PRIMARY KEY (book_id, contributor_id, role)
);

CREATE TABLE IF NOT EXISTS book_series (
    book_id UUID NOT NULL REFERENCES books (id) ON DELETE CASCADE,
    series_id UUID NOT NULL REFERENCES series (id),
    position DOUBLE PRECISION,
    PRIMARY KEY (book_id, series_id)
);

CREATE TABLE IF NOT EXISTS book_subjects (
    book_id UUID NOT NULL REFERENCES books (id) ON DELETE CASCADE,
    subject_category_id UUID NOT NULL REFERENCES subject_categories (id),
    PRIMARY KEY (book_id, subject_category_id)
);
