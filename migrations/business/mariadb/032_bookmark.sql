-- 收藏：用户收藏主题/回复；唯一索引保证并发下幂等。
CREATE TABLE biz_bookmark (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  user_id BIGINT NOT NULL,
  target_type VARCHAR(16) NOT NULL,
  target_id BIGINT NOT NULL,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_biz_bookmark ON biz_bookmark (tenant_id, user_id, target_type, target_id);
CREATE INDEX idx_biz_bookmark_user ON biz_bookmark (tenant_id, user_id, id);
