-- 修复：举报目标 ID 使用雪花 ID，必须为 BIGINT（生成器的 int 字段建成了 INT）。
ALTER TABLE report MODIFY COLUMN target_id BIGINT NOT NULL DEFAULT 0;
