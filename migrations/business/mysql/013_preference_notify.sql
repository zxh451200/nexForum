-- 偏好增加通知开关：站内回复通知、邮件回复通知（邮件投递待接入）。
ALTER TABLE user_preference ADD COLUMN notify_reply_inapp TINYINT(1) NOT NULL DEFAULT 1;
ALTER TABLE user_preference ADD COLUMN notify_reply_email TINYINT(1) NOT NULL DEFAULT 0;
