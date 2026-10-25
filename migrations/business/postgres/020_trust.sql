-- 信任等级：当前等级 + 活动计数；历史记录每次变更。
CREATE TABLE user_trust (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  user_id BIGINT NOT NULL DEFAULT 0,
  level INT NOT NULL DEFAULT 1,
  topics_count BIGINT NOT NULL DEFAULT 0,
  replies_count BIGINT NOT NULL DEFAULT 0,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_trust_user ON user_trust (tenant_id, user_id);

CREATE TABLE trust_level_history (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  user_id BIGINT NOT NULL DEFAULT 0,
  from_level INT NOT NULL DEFAULT 1,
  to_level INT NOT NULL DEFAULT 1,
  reason VARCHAR(100) NOT NULL DEFAULT '',
  actor_id BIGINT NOT NULL DEFAULT 0,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE INDEX idx_trust_history_user ON trust_level_history (tenant_id, user_id, id);
