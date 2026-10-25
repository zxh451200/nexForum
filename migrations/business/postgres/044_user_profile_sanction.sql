-- 公开用户主页资料 + 用户警告 / 禁言 / 封禁。
CREATE TABLE biz_user_profile (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  user_id BIGINT NOT NULL DEFAULT 0,
  bio TEXT,
  website VARCHAR(255) NOT NULL DEFAULT '',
  location VARCHAR(100) NOT NULL DEFAULT '',
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_biz_user_profile ON biz_user_profile (tenant_id, user_id);

CREATE TABLE biz_user_warning (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  user_id BIGINT NOT NULL DEFAULT 0,
  actor_id BIGINT NOT NULL DEFAULT 0,
  reason TEXT,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE INDEX idx_biz_user_warning_user ON biz_user_warning (tenant_id, user_id, id);

CREATE TABLE biz_user_sanction (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  user_id BIGINT NOT NULL DEFAULT 0,
  actor_id BIGINT NOT NULL DEFAULT 0,
  kind VARCHAR(16) NOT NULL DEFAULT 'suspend',
  reason TEXT,
  expires_at TIMESTAMP(3) NULL,
  revoked_at TIMESTAMP(3) NULL,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE INDEX idx_biz_user_sanction_user ON biz_user_sanction (tenant_id, user_id, id);
CREATE INDEX idx_biz_user_sanction_active ON biz_user_sanction (tenant_id, user_id, revoked_at);
