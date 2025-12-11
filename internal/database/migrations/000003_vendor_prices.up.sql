SET lock_timeout = '1s';
SET statement_timeout = '5s';

CREATE TABLE IF NOT EXISTS vendor_prices (
    id BIGINT PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    book_id UUID NOT NULL REFERENCES books (id) ON DELETE CASCADE,
    vendor_name TEXT NOT NULL,
    price_cents BIGINT NOT NULL CHECK (price_cents >= 0),
    condition TEXT,
    url TEXT,
    last_checked TIMESTAMPTZ NOT NULL,
    is_current BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_vendor_prices_current
ON vendor_prices (book_id, is_current, price_cents)
WHERE is_current = TRUE;
