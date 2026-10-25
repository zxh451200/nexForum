-- PostgreSQL Full-Text Search
ALTER TABLE topic ADD COLUMN IF NOT EXISTS search_vector tsvector;
CREATE INDEX IF NOT EXISTS idx_topic_fts ON topic USING GIN (search_vector);
