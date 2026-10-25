-- 偏好增加提及通知开关（站内）。
ALTER TABLE user_preference ADD COLUMN notify_mention_inapp TINYINT(1) NOT NULL DEFAULT 1;
