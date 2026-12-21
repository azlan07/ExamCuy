-- Migration 015: Allow short_answer in question_bank type check constraint
ALTER TABLE question_bank DROP CONSTRAINT IF EXISTS question_bank_type_check;
ALTER TABLE question_bank ADD CONSTRAINT question_bank_type_check CHECK (type IN ('multiple_choice', 'matching', 'essay', 'short_answer'));
