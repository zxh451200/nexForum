-- 业务表 wiki（nexadmin add module 生成）。迁移里只建表，不写数据。
CREATE TABLE wiki (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  title VARCHAR(255) NOT NULL DEFAULT '',
  slug VARCHAR(255) NOT NULL DEFAULT '',
  category_id BIGINT NOT NULL DEFAULT 0,
  content TEXT,
  status VARCHAR(255) NOT NULL DEFAULT '',
  version INT NOT NULL DEFAULT 0,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE INDEX idx_wiki_tenant ON wiki (tenant_id);
