CREATE TABLE storage_usage (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    bytes INTEGER NOT NULL CHECK (bytes >= 0)
);

INSERT INTO storage_usage (id, bytes)
SELECT 1, COALESCE(SUM(COALESCE(size, 2147483648)), 0) FROM files;

CREATE TRIGGER storage_usage_insert AFTER INSERT ON files
BEGIN
    UPDATE storage_usage SET bytes = bytes + COALESCE(NEW.size, 2147483648) WHERE id = 1;
END;

CREATE TRIGGER storage_usage_update AFTER UPDATE OF size ON files
BEGIN
    UPDATE storage_usage SET bytes = bytes - COALESCE(OLD.size, 2147483648)
        + COALESCE(NEW.size, 2147483648) WHERE id = 1;
END;

CREATE TRIGGER storage_usage_delete AFTER DELETE ON files
BEGIN
    UPDATE storage_usage SET bytes = bytes - COALESCE(OLD.size, 2147483648) WHERE id = 1;
END;
