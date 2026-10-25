ALTER TABLE user_preference ADD COLUMN notify_digest_email BOOLEAN NOT NULL DEFAULT FALSE;
CREATE TABLE biz_digest_log (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  user_id BIGINT NOT NULL,
  sent_on DATE NOT NULL,
  items INT NOT NULL DEFAULT 0,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_biz_digest_log ON biz_digest_log (tenant_id, user_id, sent_on);
