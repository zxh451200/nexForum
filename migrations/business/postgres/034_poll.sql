-- 投票：主题投票、选项与投票记录；每主题最多一个投票，同一用户对同一选项只记一次。
CREATE TABLE biz_poll (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  topic_id BIGINT NOT NULL,
  question VARCHAR(255) NOT NULL,
  multiple BOOLEAN NOT NULL DEFAULT FALSE,
  closes_at TIMESTAMP(3) NULL,
  created_by BIGINT NOT NULL,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_biz_poll_topic ON biz_poll (tenant_id, topic_id);

CREATE TABLE biz_poll_option (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  poll_id BIGINT NOT NULL,
  text VARCHAR(255) NOT NULL,
  sort INT NOT NULL DEFAULT 0,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE INDEX idx_biz_poll_option ON biz_poll_option (tenant_id, poll_id, sort);

CREATE TABLE biz_poll_vote (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  poll_id BIGINT NOT NULL,
  option_id BIGINT NOT NULL,
  user_id BIGINT NOT NULL,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_biz_poll_vote ON biz_poll_vote (tenant_id, poll_id, user_id, option_id);
CREATE INDEX idx_biz_poll_vote_user ON biz_poll_vote (tenant_id, poll_id, user_id);
