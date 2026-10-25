-- 组织与成员（租户内）。
CREATE TABLE organization (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  name VARCHAR(100) NOT NULL DEFAULT '',
  slug VARCHAR(100) NOT NULL DEFAULT '',
  description TEXT,
  owner_id BIGINT NOT NULL DEFAULT 0,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_org_slug ON organization (tenant_id, slug);

CREATE TABLE organization_member (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  organization_id BIGINT NOT NULL DEFAULT 0,
  user_id BIGINT NOT NULL DEFAULT 0,
  role VARCHAR(16) NOT NULL DEFAULT 'member',
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_org_member ON organization_member (tenant_id, organization_id, user_id);
CREATE INDEX idx_org_member_user ON organization_member (tenant_id, user_id);
