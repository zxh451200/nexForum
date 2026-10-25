-- 内容原始语言（BCP 47）；空串表示未声明。租户内按语言检索使用。
ALTER TABLE topic ADD COLUMN content_lang VARCHAR(10) NOT NULL DEFAULT '';
ALTER TABLE reply ADD COLUMN content_lang VARCHAR(10) NOT NULL DEFAULT '';
CREATE INDEX idx_topic_lang ON topic (tenant_id, content_lang);
