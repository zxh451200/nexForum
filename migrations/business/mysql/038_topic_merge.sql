-- 主题合并：merged_into 指向目标主题（0 = 未合并）。合并后的源主题保留行，公开详情页 301 到目标。
ALTER TABLE topic ADD COLUMN merged_into BIGINT NOT NULL DEFAULT 0;
CREATE INDEX idx_topic_merged_into ON topic (tenant_id, merged_into);
