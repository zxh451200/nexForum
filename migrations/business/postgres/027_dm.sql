-- 私信：会话、成员、消息。
CREATE TABLE dm_conversation (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  kind VARCHAR(16) NOT NULL DEFAULT 'direct',
  title VARCHAR(100) NOT NULL DEFAULT '',
  created_by BIGINT NOT NULL DEFAULT 0,
  last_message_at TIMESTAMP(3),
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE INDEX idx_dm_conv_tenant ON dm_conversation (tenant_id, id);

CREATE TABLE dm_member (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  conversation_id BIGINT NOT NULL DEFAULT 0,
  user_id BIGINT NOT NULL DEFAULT 0,
  last_read_at TIMESTAMP(3),
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_dm_member ON dm_member (tenant_id, conversation_id, user_id);
CREATE INDEX idx_dm_member_user ON dm_member (tenant_id, user_id);

CREATE TABLE dm_message (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  conversation_id BIGINT NOT NULL DEFAULT 0,
  sender_id BIGINT NOT NULL DEFAULT 0,
  content TEXT,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE INDEX idx_dm_message_conv ON dm_message (tenant_id, conversation_id, id);
