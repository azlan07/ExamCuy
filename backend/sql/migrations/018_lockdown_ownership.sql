-- Lockdown mode replaces Safe Exam Browser.
ALTER TABLE exams RENAME COLUMN seb_required TO lockdown;
ALTER TABLE exam_participants ADD COLUMN cheated BOOLEAN NOT NULL DEFAULT FALSE;

-- Client-generated id so a retried violation report is counted once.
ALTER TABLE audit_logs ADD COLUMN client_id TEXT;
CREATE UNIQUE INDEX idx_audit_logs_client ON audit_logs (exam_id, user_id, client_id);

-- A teacher's score must survive regrading; automatic ones are recomputed.
ALTER TABLE student_answers ADD COLUMN manual BOOLEAN NOT NULL DEFAULT FALSE;
UPDATE student_answers sa SET manual = TRUE FROM question_bank q
	WHERE q.id = sa.question_id AND q.type = 'essay' AND sa.score IS NOT NULL;

-- NULL means shared: categories that existed before ownership and have no single author.
ALTER TABLE question_categories ADD COLUMN created_by UUID REFERENCES users(id);
UPDATE question_categories c SET created_by = (
	SELECT CASE WHEN COUNT(DISTINCT q.created_by) = 1 THEN MIN(q.created_by::text)::uuid END
	FROM question_bank q WHERE q.category_id = c.id);
