SET lock_timeout = '1s';
SET statement_timeout = '5s';

CREATE INDEX IF NOT EXISTS idx_book_links_covering
ON book_links (book_id, display_order, name)
INCLUDE (id, url);

CREATE INDEX IF NOT EXISTS idx_book_contributors_covering
ON book_contributors (book_id, display_order, role)
INCLUDE (contributor_id);

CREATE INDEX IF NOT EXISTS idx_book_series_covering
ON book_series (book_id, position NULLS LAST)
INCLUDE (series_id);

CREATE INDEX IF NOT EXISTS idx_subject_categories_type_name
ON subject_categories (category_type, name)
INCLUDE (id);

CREATE INDEX IF NOT EXISTS idx_book_subjects_with_category
ON book_subjects (book_id)
INCLUDE (subject_category_id);
