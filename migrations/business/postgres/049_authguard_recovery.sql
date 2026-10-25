CREATE TABLE biz_user_2fa_recovery (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  user_id BIGINT NOT NULL,
  code_hash VARCHAR(64) NOT NULL,
  used_at TIMESTAMP(3),
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE INDEX idx_biz_2fa_recovery_user ON biz_user_2fa_recovery (tenant_id, user_id);
CREATE UNIQUE INDEX uk_biz_2fa_recovery_code ON biz_user_2fa_recovery (tenant_id, code_hash);
