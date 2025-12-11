SET lock_timeout = '1s';
SET statement_timeout = '5s';

CREATE TABLE IF NOT EXISTS book_links (
    id BIGINT PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    book_id UUID NOT NULL REFERENCES books (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    url TEXT NOT NULL,
    display_order BIGINT DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    CONSTRAINT uk_book_link_url UNIQUE (book_id, url)
);

CREATE INDEX IF NOT EXISTS idx_book_links_book_id ON book_links (
    book_id, display_order
);
