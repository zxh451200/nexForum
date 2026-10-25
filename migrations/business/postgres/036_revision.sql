-- 编辑快照：主题 / 回复每次内容变更前保存上一版本。
CREATE TABLE biz_revision (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  target_type VARCHAR(16) NOT NULL DEFAULT '',
  target_id BIGINT NOT NULL DEFAULT 0,
  editor_id BIGINT NOT NULL DEFAULT 0,
  title VARCHAR(500) NOT NULL DEFAULT '',
  content TEXT,
  status VARCHAR(32) NOT NULL DEFAULT '',
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE INDEX idx_biz_revision_target ON biz_revision (tenant_id, target_type, target_id, id);
