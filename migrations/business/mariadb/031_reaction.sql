-- 点赞：用户对主题/回复的 like；唯一索引保证并发下幂等。
CREATE TABLE biz_reaction (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  user_id BIGINT NOT NULL,
  target_type VARCHAR(16) NOT NULL,
  target_id BIGINT NOT NULL,
  kind VARCHAR(16) NOT NULL DEFAULT 'like',
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_biz_reaction ON biz_reaction (tenant_id, user_id, target_type, target_id, kind);
CREATE INDEX idx_biz_reaction_target ON biz_reaction (tenant_id, target_type, target_id);
