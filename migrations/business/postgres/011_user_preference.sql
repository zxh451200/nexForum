-- 用户偏好（界面语言 / IANA 时区 / 内容语言偏好 / 翻译开关）。
CREATE TABLE user_preference (
  id BIGINT NOT NULL,
  tenant_id BIGINT NOT NULL,
  user_id BIGINT NOT NULL DEFAULT 0,
  locale VARCHAR(20) NOT NULL DEFAULT 'en',
  timezone VARCHAR(64) NOT NULL DEFAULT 'UTC',
  content_lang_pref TEXT,
  translation_enable BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMP(3) NOT NULL,
  updated_at TIMESTAMP(3) NOT NULL,
  PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_pref_user ON user_preference (tenant_id, user_id);
