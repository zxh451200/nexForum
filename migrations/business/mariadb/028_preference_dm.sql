-- 偏好：私信站内通知开关。
ALTER TABLE user_preference ADD COLUMN notify_dm_inapp TINYINT(1) NOT NULL DEFAULT 1;
