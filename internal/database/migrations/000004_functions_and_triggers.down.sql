DROP TRIGGER IF EXISTS auto_mark_old_prices ON vendor_prices;
DROP FUNCTION IF EXISTS mark_old_prices_not_current();

DROP TRIGGER IF EXISTS update_books_updated_at ON books;
DROP TRIGGER IF EXISTS update_series_updated_at ON series;
DROP TRIGGER IF EXISTS update_contributors_updated_at ON contributors;
DROP TRIGGER IF EXISTS update_publishers_updated_at ON publishers;
DROP FUNCTION IF EXISTS update_updated_at_column();
