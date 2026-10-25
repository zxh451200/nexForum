-- 主题/回复附件：文件本体在对象存储，库内只保留元数据。
CREATE TABLE biz_attachment (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  topic_id BIGINT NOT NULL DEFAULT 0,
  reply_id BIGINT NOT NULL DEFAULT 0,
  uploader_id BIGINT NOT NULL DEFAULT 0,
  file_name VARCHAR(255) NOT NULL DEFAULT '',
  mime VARCHAR(127) NOT NULL DEFAULT '',
  size BIGINT NOT NULL DEFAULT 0,
  storage_key VARCHAR(255) NOT NULL DEFAULT '',
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE INDEX idx_attachment_topic ON biz_attachment (tenant_id, topic_id);
CREATE INDEX idx_attachment_reply ON biz_attachment (tenant_id, reply_id);
