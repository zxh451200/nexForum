CREATE TABLE biz_user_2fa (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  user_id BIGINT NOT NULL,
  secret VARCHAR(64) NOT NULL DEFAULT '',
  enabled BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_biz_user_2fa ON biz_user_2fa (tenant_id, user_id);
CREATE TABLE biz_email_verification (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  user_id BIGINT NOT NULL,
  email VARCHAR(255) NOT NULL DEFAULT '',
  token_hash VARCHAR(64) NOT NULL DEFAULT '',
  expires_at TIMESTAMP(3) NOT NULL,
  sent_at TIMESTAMP(3) NOT NULL,
  verified_at TIMESTAMP(3),
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_biz_email_verification ON biz_email_verification (tenant_id, user_id);
CREATE INDEX idx_biz_email_token ON biz_email_verification (tenant_id, token_hash);
