-- 分类级权限矩阵：按角色控制分类的读/发帖/回复/管理权限；没有行的分类默认全开。
CREATE TABLE biz_category_permission (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  category_id BIGINT NOT NULL DEFAULT 0,
  role_id BIGINT NOT NULL DEFAULT 0,
  can_read BOOLEAN NOT NULL DEFAULT TRUE,
  can_post BOOLEAN NOT NULL DEFAULT TRUE,
  can_reply BOOLEAN NOT NULL DEFAULT TRUE,
  can_moderate BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_category_permission ON biz_category_permission (tenant_id, category_id, role_id);
CREATE INDEX idx_category_permission_category ON biz_category_permission (tenant_id, category_id);
