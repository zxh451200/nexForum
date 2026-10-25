-- 主题统计字段：回复数与最后回复时间（由 reply 模块在回复变更后重算）。
ALTER TABLE topic ADD COLUMN reply_count INT NOT NULL DEFAULT 0;
ALTER TABLE topic ADD COLUMN last_reply_at TIMESTAMP(3);
CREATE INDEX idx_topic_active ON topic (tenant_id, last_reply_at);
