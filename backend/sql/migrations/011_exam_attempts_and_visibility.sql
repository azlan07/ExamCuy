-- Migration to add max_attempts, show_result_after, and result_visibility to exams table
ALTER TABLE exams
  ADD COLUMN IF NOT EXISTS max_attempts INT DEFAULT 1,
  ADD COLUMN IF NOT EXISTS show_result_after VARCHAR(20) DEFAULT 'published'
    CONSTRAINT check_show_result_after CHECK (show_result_after IN ('submit', 'published', 'never')),
  ADD COLUMN IF NOT EXISTS result_visibility VARCHAR(20) DEFAULT 'score_only'
    CONSTRAINT check_result_visibility CHECK (result_visibility IN ('score_only', 'answers', 'full_review'));

-- Add attempts_count to exam_participants to keep track of attempts
ALTER TABLE exam_participants
  ADD COLUMN IF NOT EXISTS attempts_count INT DEFAULT 0;

-- Initialize attempts_count to 1 for participants who have already started or submitted exams
UPDATE exam_participants
SET attempts_count = 1
WHERE status IN ('started', 'submitted', 'graded');
