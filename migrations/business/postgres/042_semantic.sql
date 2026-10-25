-- 语义检索：应用侧 embeddings + Go 内 cosine，不依赖 pgvector。
-- vector 存 JSON 数组字符串；一个目标在同一模型下只保留一条。
CREATE TABLE IF NOT EXISTS biz_embedding (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  target_type VARCHAR(16) NOT NULL,
  target_id BIGINT NOT NULL,
  model VARCHAR(100) NOT NULL,
  content_hash VARCHAR(64) NOT NULL,
  vector TEXT NOT NULL,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_biz_embedding_target ON biz_embedding (tenant_id, target_type, target_id, model);
CREATE INDEX IF NOT EXISTS idx_biz_embedding_target ON biz_embedding (tenant_id, target_type, target_id);
