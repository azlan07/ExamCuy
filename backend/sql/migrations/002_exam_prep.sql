-- Make exam_id nullable in questions to support standalone bank questions
ALTER TABLE questions ALTER COLUMN exam_id DROP NOT NULL;

-- Add new columns to exams
ALTER TABLE exams ADD COLUMN IF NOT EXISTS is_published BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE exams ADD COLUMN IF NOT EXISTS passing_score INT NOT NULL DEFAULT 0;
ALTER TABLE exams ADD COLUMN IF NOT EXISTS shuffle BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE exams ADD COLUMN IF NOT EXISTS seb_required BOOLEAN NOT NULL DEFAULT FALSE;

-- Create table exam_questions
CREATE TABLE IF NOT EXISTS exam_questions (
    exam_id UUID NOT NULL REFERENCES exams(id) ON DELETE CASCADE,
    question_id UUID NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
    sort_order INT NOT NULL DEFAULT 0,
    PRIMARY KEY (exam_id, question_id)
);

-- Create table exam_participants
CREATE TABLE IF NOT EXISTS exam_participants (
    exam_id UUID NOT NULL REFERENCES exams(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status VARCHAR(50) NOT NULL DEFAULT 'registered',
    PRIMARY KEY (exam_id, user_id)
);

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_exam_questions_exam_id ON exam_questions(exam_id);
CREATE INDEX IF NOT EXISTS idx_exam_participants_exam_id ON exam_participants(exam_id);
