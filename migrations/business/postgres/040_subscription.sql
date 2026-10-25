-- 订阅：用户订阅主题或分类，以及对应的站内/邮件通知偏好。
CREATE TABLE biz_subscription (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  user_id BIGINT NOT NULL,
  target_type VARCHAR(16) NOT NULL,
  target_id BIGINT NOT NULL,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_biz_subscription ON biz_subscription (tenant_id, user_id, target_type, target_id);
CREATE INDEX idx_biz_subscription_target ON biz_subscription (tenant_id, target_type, target_id);
ALTER TABLE user_preference ADD COLUMN notify_subscription_inapp BOOLEAN NOT NULL DEFAULT TRUE;
ALTER TABLE user_preference ADD COLUMN notify_subscription_email BOOLEAN NOT NULL DEFAULT FALSE;
