-- 关注：用户关注用户或主题；唯一索引保证并发下幂等。
CREATE TABLE biz_follow (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  follower_id BIGINT NOT NULL,
  target_type VARCHAR(16) NOT NULL,
  target_id BIGINT NOT NULL,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_biz_follow ON biz_follow (tenant_id, follower_id, target_type, target_id);
CREATE INDEX idx_biz_follow_target ON biz_follow (tenant_id, target_type, target_id);
