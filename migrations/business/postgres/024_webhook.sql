-- Webhook：端点订阅与投递记录。
CREATE TABLE webhook_endpoint (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  name VARCHAR(100) NOT NULL DEFAULT '',
  url VARCHAR(500) NOT NULL DEFAULT '',
  secret VARCHAR(100) NOT NULL DEFAULT '',
  events VARCHAR(300) NOT NULL DEFAULT '',
  enabled BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE INDEX idx_webhook_endpoint_tenant ON webhook_endpoint (tenant_id, id);

CREATE TABLE webhook_delivery (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  endpoint_id BIGINT NOT NULL DEFAULT 0,
  event VARCHAR(64) NOT NULL DEFAULT '',
  payload TEXT,
  status VARCHAR(20) NOT NULL DEFAULT 'pending',
  attempts INT NOT NULL DEFAULT 0,
  last_error VARCHAR(500) NOT NULL DEFAULT '',
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE INDEX idx_webhook_delivery_endpoint ON webhook_delivery (tenant_id, endpoint_id, id);
