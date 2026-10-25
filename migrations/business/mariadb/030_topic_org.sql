-- 主题归属组织（0 = 不属于组织）。组织主题仅成员可见，游客不可见。
ALTER TABLE topic ADD COLUMN organization_id BIGINT NOT NULL DEFAULT 0;
CREATE INDEX idx_topic_org ON topic (tenant_id, organization_id);
