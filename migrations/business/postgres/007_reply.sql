-- 业务表 reply（nexadmin add module 生成）。迁移里只建表，不写数据。
CREATE TABLE reply (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  topic_id BIGINT NOT NULL DEFAULT 0,
  author_id BIGINT NOT NULL DEFAULT 0,
  content TEXT,
  parent_id BIGINT NOT NULL DEFAULT 0,
  status VARCHAR(255) NOT NULL DEFAULT '',
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE INDEX idx_reply_tenant ON reply (tenant_id);
