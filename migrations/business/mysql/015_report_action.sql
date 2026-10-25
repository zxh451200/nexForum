-- 举报处置动作：none / hide / delete（delete = 标记为 deleted，物理删除另行处理）。
ALTER TABLE report ADD COLUMN action_taken VARCHAR(20) NOT NULL DEFAULT 'none';
