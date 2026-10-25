-- AI 评测：用例与运行记录（只存输入/期望/结果摘要，不存模型原始长文本）。
CREATE TABLE ai_eval_case (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  name VARCHAR(100) NOT NULL DEFAULT '',
  kind VARCHAR(32) NOT NULL DEFAULT '',
  input TEXT,
  expect TEXT,
  enabled BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE INDEX idx_ai_eval_case_tenant ON ai_eval_case (tenant_id, id);

CREATE TABLE ai_eval_run (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  case_id BIGINT NOT NULL DEFAULT 0,
  user_id BIGINT NOT NULL DEFAULT 0,
  passed BOOLEAN NOT NULL DEFAULT FALSE,
  detail VARCHAR(500) NOT NULL DEFAULT '',
  latency_ms INT NOT NULL DEFAULT 0,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE INDEX idx_ai_eval_run_tenant ON ai_eval_run (tenant_id, id);
