-- A class name on the account lets a teacher enrol a whole class at once.
ALTER TABLE users ADD COLUMN class_name TEXT NOT NULL DEFAULT '';

-- Minutes a proctor adds for one student, on top of the duration and the exam window.
ALTER TABLE exam_participants ADD COLUMN extra_minutes INT NOT NULL DEFAULT 0 CHECK (extra_minutes >= 0);

-- multiple_response: several keys in options. true_false: every option is a statement, is_correct = true statement.
ALTER TABLE question_bank DROP CONSTRAINT IF EXISTS question_bank_type_check;
ALTER TABLE question_bank ADD CONSTRAINT question_bank_type_check
	CHECK (type IN ('multiple_choice', 'multiple_response', 'true_false', 'matching', 'essay', 'short_answer'));

-- One row: the letterhead of printed documents and the login page.
CREATE TABLE school (
	id BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (id),
	name TEXT NOT NULL DEFAULT '',
	address TEXT NOT NULL DEFAULT '',
	city TEXT NOT NULL DEFAULT '',
	headmaster TEXT NOT NULL DEFAULT '',
	headmaster_nip TEXT NOT NULL DEFAULT '',
	logo_url TEXT NOT NULL DEFAULT ''
);
INSERT INTO school DEFAULT VALUES;
