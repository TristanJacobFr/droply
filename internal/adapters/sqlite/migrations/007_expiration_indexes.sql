CREATE INDEX files_expiration ON files (expiresAt, fileId);
CREATE INDEX sessions_expiration ON sessions (expires_at);
