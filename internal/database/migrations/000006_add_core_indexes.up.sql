SET lock_timeout = '1s';
SET statement_timeout = '5s';

CREATE UNIQUE INDEX IF NOT EXISTS idx_publishers_name
ON publishers (name);

CREATE UNIQUE INDEX IF NOT EXISTS idx_contributors_name
ON contributors (name);

CREATE UNIQUE INDEX IF NOT EXISTS idx_series_name
ON series (name);

CREATE UNIQUE INDEX IF NOT EXISTS idx_subject_categories_name_type
ON subject_categories (name, category_type);

CREATE INDEX IF NOT EXISTS idx_subject_categories_type
ON subject_categories (category_type);

CREATE UNIQUE INDEX IF NOT EXISTS idx_books_isbn13
ON books (isbn13)
WHERE isbn13 IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_books_isbn10
ON books (isbn10)
WHERE isbn10 IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_book_links_book_url
ON book_links (book_id, url);

CREATE INDEX IF NOT EXISTS idx_vendor_prices_book_current
ON vendor_prices (book_id, is_current)
WHERE is_current = TRUE;
