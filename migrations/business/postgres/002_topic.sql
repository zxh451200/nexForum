-- 业务表 topic（nexadmin add module 生成）。迁移里只建表，不写数据。
CREATE TABLE topic (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  title VARCHAR(255) NOT NULL DEFAULT '',
  category_id BIGINT NOT NULL DEFAULT 0,
  author_id BIGINT NOT NULL DEFAULT 0,
  content TEXT,
  status VARCHAR(255) NOT NULL DEFAULT '',
  is_pinned BOOLEAN NOT NULL DEFAULT FALSE,
  is_locked BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE INDEX idx_topic_tenant ON topic (tenant_id);
