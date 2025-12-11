SET lock_timeout = '1s';
SET statement_timeout = '5s';

CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER update_publishers_updated_at
BEFORE UPDATE ON publishers
FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_contributors_updated_at
BEFORE UPDATE ON contributors
FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_series_updated_at
BEFORE UPDATE ON series
FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_books_updated_at
BEFORE UPDATE ON books
FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE OR REPLACE FUNCTION mark_old_prices_not_current()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE vendor_prices
    SET is_current = FALSE
    WHERE book_id = NEW.book_id
        AND vendor_name = NEW.vendor_name
        AND id != NEW.id
        AND is_current = TRUE;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER auto_mark_old_prices
AFTER INSERT ON vendor_prices
FOR EACH ROW
WHEN (new.is_current = TRUE)
EXECUTE FUNCTION mark_old_prices_not_current();
