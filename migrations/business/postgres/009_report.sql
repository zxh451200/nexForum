-- 业务表 report（nexadmin add module 生成）。迁移里只建表，不写数据。
CREATE TABLE report (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  target_type VARCHAR(255) NOT NULL DEFAULT '',
  target_id INT NOT NULL DEFAULT 0,
  reason_code VARCHAR(255) NOT NULL DEFAULT '',
  reason_text TEXT,
  status VARCHAR(255) NOT NULL DEFAULT '',
  reporter_id BIGINT NOT NULL DEFAULT 0,
  resolved_by BIGINT NOT NULL DEFAULT 0,
  resolution TEXT,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE INDEX idx_report_tenant ON report (tenant_id);
CREATE INDEX idx_report_target ON report (target_type, target_id, status);
CREATE INDEX idx_report_reporter ON report (reporter_id, status);
