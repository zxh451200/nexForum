CREATE TABLE biz_ai_feedback (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  user_id BIGINT NOT NULL,
  usage_id BIGINT NOT NULL,
  rating VARCHAR(8) NOT NULL,
  comment VARCHAR(500) NOT NULL DEFAULT '',
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_biz_ai_feedback_usage ON biz_ai_feedback (tenant_id, user_id, usage_id);
CREATE INDEX idx_biz_ai_feedback_user ON biz_ai_feedback (tenant_id, user_id, id);
