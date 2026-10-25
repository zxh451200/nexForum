-- 译文来源：manual（人工）| ai（模型生成）。人工译文可覆盖 AI 译文。
ALTER TABLE content_translation ADD COLUMN provider VARCHAR(50) NOT NULL DEFAULT 'manual';
