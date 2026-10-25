-- MySQL Full-Text Search (no tsvector; FULLTEXT index)
ALTER TABLE topic ADD FULLTEXT INDEX idx_topic_fts (title, content);
