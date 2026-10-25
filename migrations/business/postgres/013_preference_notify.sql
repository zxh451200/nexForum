-- 偏好增加通知开关：站内回复通知、邮件回复通知（邮件投递待接入）。
ALTER TABLE user_preference ADD COLUMN notify_reply_inapp BOOLEAN NOT NULL DEFAULT TRUE;
ALTER TABLE user_preference ADD COLUMN notify_reply_email BOOLEAN NOT NULL DEFAULT FALSE;
