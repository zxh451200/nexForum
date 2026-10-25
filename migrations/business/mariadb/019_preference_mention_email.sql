-- 偏好增加提及邮件开关（默认关闭，直到配置 SMTP）。
ALTER TABLE user_preference ADD COLUMN notify_mention_email TINYINT(1) NOT NULL DEFAULT 0;
