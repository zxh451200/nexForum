-- 主题译文（人工）：原文保持不变，译文按目标语言单独存储；原文更新后标记 outdated。
CREATE TABLE content_translation (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  topic_id BIGINT NOT NULL DEFAULT 0,
  target_lang VARCHAR(10) NOT NULL DEFAULT '',
  title VARCHAR(500) NOT NULL DEFAULT '',
  content TEXT,
  status VARCHAR(20) NOT NULL DEFAULT 'translated',
  source_updated_at TIMESTAMP(3) NOT NULL,
  translator_id BIGINT NOT NULL DEFAULT 0,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_translation_topic_lang ON content_translation (tenant_id, topic_id, target_lang);
