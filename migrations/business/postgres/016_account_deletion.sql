-- 账号注销请求：用户自助删除业务数据后落一条待处理记录，账号行由管理员在框架内关闭。
CREATE TABLE account_deletion (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  user_id BIGINT NOT NULL DEFAULT 0,
  status VARCHAR(20) NOT NULL DEFAULT 'pending',
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_account_deletion_user ON account_deletion (tenant_id, user_id);
