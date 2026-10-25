-- 业务表 category（nexadmin add module 生成）。迁移里只建表，不写数据。
CREATE TABLE category (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  name VARCHAR(255) NOT NULL DEFAULT '',
  description TEXT,
  sort INT NOT NULL DEFAULT 0,
  parent_id BIGINT NOT NULL DEFAULT 0,
  icon VARCHAR(255) NOT NULL DEFAULT '',
  color VARCHAR(255) NOT NULL DEFAULT '',
  is_public BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE INDEX idx_category_tenant ON category (tenant_id, sort);
