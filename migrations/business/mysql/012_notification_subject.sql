-- 通知补充关联字段：来源对象与触发者，便于去重/跳转/随源删除。
ALTER TABLE notification ADD COLUMN subject_type VARCHAR(32) NOT NULL DEFAULT '';
ALTER TABLE notification ADD COLUMN subject_id BIGINT NOT NULL DEFAULT 0;
ALTER TABLE notification ADD COLUMN actor_id BIGINT NOT NULL DEFAULT 0;
CREATE INDEX idx_notification_subject ON notification (subject_type, subject_id);
