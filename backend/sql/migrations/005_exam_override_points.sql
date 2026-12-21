-- Add points column to exam_questions to allow override points
ALTER TABLE exam_questions ADD COLUMN IF NOT EXISTS points INT NULL;
