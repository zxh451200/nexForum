-- AI 用量日志：只记录元数据与 token 数，不存提示词/原文。
CREATE TABLE ai_usage_log (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  user_id BIGINT NOT NULL DEFAULT 0,
  kind VARCHAR(32) NOT NULL DEFAULT '',
  provider VARCHAR(50) NOT NULL DEFAULT '',
  model VARCHAR(100) NOT NULL DEFAULT '',
  prompt_tokens INT NOT NULL DEFAULT 0,
  completion_tokens INT NOT NULL DEFAULT 0,
  total_tokens INT NOT NULL DEFAULT 0,
  latency_ms INT NOT NULL DEFAULT 0,
  success BOOLEAN NOT NULL DEFAULT TRUE,
  error_code VARCHAR(50) NOT NULL DEFAULT '',
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE INDEX idx_ai_usage_user ON ai_usage_log (tenant_id, user_id, id);
