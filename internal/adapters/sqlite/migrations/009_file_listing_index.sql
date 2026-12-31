CREATE INDEX files_ready_author_expiration ON files (author_id, expiresAt DESC, fileId DESC)
WHERE state = 'ready';
