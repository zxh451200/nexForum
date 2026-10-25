-- 举报申诉：用户对被举报内容的 hide/delete 处置结果申诉；同一用户对同一举报只能申诉一次。
CREATE TABLE biz_report_appeal (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  report_id BIGINT NOT NULL,
  user_id BIGINT NOT NULL,
  reason TEXT,
  status VARCHAR(16) NOT NULL DEFAULT 'pending',
  resolved_by BIGINT NOT NULL DEFAULT 0,
  resolution TEXT,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_biz_report_appeal ON biz_report_appeal (tenant_id, report_id, user_id);
CREATE INDEX idx_biz_report_appeal_status ON biz_report_appeal (tenant_id, status, id);
