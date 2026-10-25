-- 用户屏蔽：屏蔽者与被屏蔽者；唯一索引保证并发下幂等。
CREATE TABLE biz_block (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  blocker_id BIGINT NOT NULL,
  blocked_id BIGINT NOT NULL,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_biz_block ON biz_block (tenant_id, blocker_id, blocked_id);
CREATE INDEX idx_biz_block_blocker ON biz_block (tenant_id, blocker_id);
