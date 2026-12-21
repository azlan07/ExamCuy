-- Migration to add flagged, answered_at, and time_spent_seconds to student_answers table
ALTER TABLE student_answers
  ADD COLUMN IF NOT EXISTS flagged BOOLEAN DEFAULT FALSE,
  ADD COLUMN IF NOT EXISTS answered_at TIMESTAMPTZ,
  ADD COLUMN IF NOT EXISTS time_spent_seconds INT DEFAULT 0;
