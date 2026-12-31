ALTER TABLE files ADD COLUMN size INTEGER;
ALTER TABLE files ADD COLUMN state TEXT NOT NULL DEFAULT 'ready'
    CHECK (state IN ('pending', 'ready', 'deleting'));
