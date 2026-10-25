-- 主题 SEO slug 与最佳答案：历史数据保持默认值（slug=''、accepted_reply_id=0），不回填。
ALTER TABLE topic ADD COLUMN slug VARCHAR(255) NOT NULL DEFAULT '';
ALTER TABLE topic ADD COLUMN accepted_reply_id BIGINT NOT NULL DEFAULT 0;
CREATE INDEX idx_topic_slug ON topic (tenant_id, id, slug);
