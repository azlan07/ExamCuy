-- Idempotent repair for databases where 015/016 were recorded but never executed.
ALTER TABLE exams ADD COLUMN IF NOT EXISTS max_grade INTEGER NOT NULL DEFAULT 100;
ALTER TABLE question_bank DROP CONSTRAINT IF EXISTS question_bank_type_check;
ALTER TABLE question_bank ADD CONSTRAINT question_bank_type_check CHECK (type IN ('multiple_choice', 'matching', 'essay', 'short_answer'));

ALTER TABLE question_bank ADD COLUMN IF NOT EXISTS explanation TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN IF NOT EXISTS token_version INTEGER NOT NULL DEFAULT 0;

-- NOT VALID: enforce on new writes without failing on old rows.
ALTER TABLE exams DROP CONSTRAINT IF EXISTS exams_sane_values;
ALTER TABLE exams ADD CONSTRAINT exams_sane_values CHECK (duration > 0 AND passing_score BETWEEN 0 AND 100 AND max_grade > 0) NOT VALID;

CREATE INDEX IF NOT EXISTS idx_exam_participants_user ON exam_participants (user_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_occurred ON audit_logs (occurred_at DESC);
