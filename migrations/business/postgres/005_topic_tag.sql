-- 业务表 topic_tag（主题与标签的多对多关联）。迁移里只建表，不写数据。
CREATE TABLE topic_tag (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  topic_id BIGINT NOT NULL DEFAULT 0,
  tag_id BIGINT NOT NULL DEFAULT 0,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_topic_tag ON topic_tag (topic_id, tag_id);
CREATE INDEX idx_topic_tag_tenant ON topic_tag (tenant_id);
