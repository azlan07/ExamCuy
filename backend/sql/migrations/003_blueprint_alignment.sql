-- Disable foreign key checks momentarily if needed. PostgreSQL handles dependency alterations sequentially.

-- 1. Drop deprecated/unused tables
DROP TABLE IF EXISTS exam_submissions;

-- 2. Modify `users` table
ALTER TABLE users ALTER COLUMN password TYPE TEXT;
ALTER TABLE users ADD COLUMN IF NOT EXISTS is_active BOOLEAN NOT NULL DEFAULT TRUE;
ALTER TABLE users ADD COLUMN IF NOT EXISTS created_by UUID REFERENCES users(id);

ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check;
ALTER TABLE users ADD CONSTRAINT users_role_check CHECK (role IN ('super_admin', 'admin', 'teacher', 'student'));

-- 3. Transition questions -> question_bank
-- Drop constraints first to avoid dependency failures during rename
ALTER TABLE options DROP CONSTRAINT IF EXISTS options_question_id_fkey;
ALTER TABLE match_pairs DROP CONSTRAINT IF EXISTS match_pairs_question_id_fkey;
ALTER TABLE exam_questions DROP CONSTRAINT IF EXISTS exam_questions_question_id_fkey;

-- Rename questions table to question_bank
ALTER TABLE questions RENAME TO question_bank;

-- Alter question_bank columns
ALTER TABLE question_bank RENAME COLUMN points TO default_points;
ALTER TABLE question_bank DROP COLUMN IF EXISTS exam_id;
ALTER TABLE question_bank DROP COLUMN IF EXISTS sort_order;
ALTER TABLE question_bank ADD COLUMN IF NOT EXISTS created_by UUID REFERENCES users(id);

-- Fallback default user seeding for created_by constraint if table has rows
UPDATE question_bank SET created_by = 'd3b07384-d113-4ec5-a55d-e0c159828552' WHERE created_by IS NULL;
-- Set constraint to not null after update
ALTER TABLE question_bank ALTER COLUMN created_by SET NOT NULL;

ALTER TABLE question_bank ADD COLUMN IF NOT EXISTS tags TEXT[];
ALTER TABLE question_bank ADD COLUMN IF NOT EXISTS is_active BOOLEAN NOT NULL DEFAULT TRUE;
ALTER TABLE question_bank ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ DEFAULT NOW();
ALTER TABLE question_bank ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ DEFAULT NOW();

ALTER TABLE question_bank DROP CONSTRAINT IF EXISTS questions_type_check;
UPDATE question_bank SET type = 'multiple_choice' WHERE type = 'multiple-choice';
ALTER TABLE question_bank ADD CONSTRAINT question_bank_type_check CHECK (type IN ('multiple_choice', 'matching', 'essay'));

-- Re-establish options and match_pairs constraints referencing question_bank
ALTER TABLE options ADD CONSTRAINT options_question_id_fkey FOREIGN KEY (question_id) REFERENCES question_bank(id) ON DELETE CASCADE;
ALTER TABLE options ALTER COLUMN sort_order DROP NOT NULL;
ALTER TABLE options ALTER COLUMN sort_order SET DEFAULT 0;

ALTER TABLE match_pairs ADD CONSTRAINT match_pairs_question_id_fkey FOREIGN KEY (question_id) REFERENCES question_bank(id) ON DELETE CASCADE;
ALTER TABLE match_pairs ALTER COLUMN sort_order DROP NOT NULL;
ALTER TABLE match_pairs ALTER COLUMN sort_order SET DEFAULT 0;

ALTER TABLE exam_questions ADD CONSTRAINT exam_questions_question_id_fkey FOREIGN KEY (question_id) REFERENCES question_bank(id);
ALTER TABLE exam_questions ADD COLUMN IF NOT EXISTS points INT;

-- 4. Modify `exams` table
ALTER TABLE exams ADD COLUMN IF NOT EXISTS start_time TIMESTAMPTZ;
ALTER TABLE exams ADD COLUMN IF NOT EXISTS end_time TIMESTAMPTZ;
ALTER TABLE exams ADD COLUMN IF NOT EXISTS status VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'closed'));

-- Migrate is_published boolean to status
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='exams' AND column_name='is_published') THEN
        UPDATE exams SET status = 'published' WHERE is_published = TRUE;
        UPDATE exams SET status = 'draft' WHERE is_published = FALSE;
        ALTER TABLE exams DROP COLUMN IF EXISTS is_published;
    END IF;
END $$;

-- 5. Modify `exam_participants` table
ALTER TABLE exam_participants DROP CONSTRAINT IF EXISTS exam_participants_status_check;
ALTER TABLE exam_participants ADD CONSTRAINT exam_participants_status_check CHECK (status IN ('registered', 'started', 'submitted', 'graded'));
ALTER TABLE exam_participants ADD COLUMN IF NOT EXISTS started_at TIMESTAMPTZ;
ALTER TABLE exam_participants ADD COLUMN IF NOT EXISTS submitted_at TIMESTAMPTZ;

-- 6. Create `student_answers` table
CREATE TABLE IF NOT EXISTS student_answers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    exam_id UUID NOT NULL REFERENCES exams(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    question_id UUID NOT NULL REFERENCES question_bank(id),
    answer_data JSONB NOT NULL,
    score INT,
    is_correct BOOLEAN,
    UNIQUE(exam_id, user_id, question_id)
);

-- 7. Create `exam_results` table
CREATE TABLE IF NOT EXISTS exam_results (
    exam_id UUID NOT NULL REFERENCES exams(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    total_score INT NOT NULL,
    percentage DECIMAL(5,2),
    is_passed BOOLEAN NOT NULL DEFAULT FALSE,
    is_published BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY (exam_id, user_id)
);

-- 8. Create aligned indexes
DROP INDEX IF EXISTS idx_questions_exam_id;
CREATE INDEX IF NOT EXISTS idx_question_bank_created_by ON question_bank(created_by);
CREATE INDEX IF NOT EXISTS idx_student_answers_exam_user ON student_answers(exam_id, user_id);
CREATE INDEX IF NOT EXISTS idx_exam_results_exam_user ON exam_results(exam_id, user_id);
