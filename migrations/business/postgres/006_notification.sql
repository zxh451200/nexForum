-- 业务表 notification（nexadmin add module 生成）。迁移里只建表，不写数据。
CREATE TABLE notification (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  title VARCHAR(255) NOT NULL DEFAULT '',
  content TEXT,
  type VARCHAR(255) NOT NULL DEFAULT '',
  is_read BOOLEAN NOT NULL DEFAULT FALSE,
  recipient_id BIGINT NOT NULL DEFAULT 0,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE INDEX idx_notification_tenant ON notification (tenant_id);
