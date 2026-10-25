CREATE TABLE biz_user_badge (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  user_id BIGINT NOT NULL,
  code VARCHAR(64) NOT NULL,
  awarded_at TIMESTAMP(3) NOT NULL,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_biz_user_badge ON biz_user_badge (tenant_id, user_id, code);
CREATE INDEX idx_biz_user_badge_user ON biz_user_badge (tenant_id, user_id, id);
