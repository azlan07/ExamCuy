-- Migration 013: High Performance Indexes for High-Concurrency Exam & Proctoring
-- 1. Index for periodic heartbeat check query:
--    WHERE status = 'started' AND last_heartbeat_at < $1
CREATE INDEX IF NOT EXISTS idx_exam_participants_status_heartbeat 
  ON exam_participants(status, last_heartbeat_at) 
  WHERE status = 'started';

-- 2. Index for student dashboard and active exam lookups by user:
CREATE INDEX IF NOT EXISTS idx_exam_participants_user_status 
  ON exam_participants(user_id, status);

-- 3. Index for teacher proctoring & unpublish checks by exam:
CREATE INDEX IF NOT EXISTS idx_exam_participants_exam_status 
  ON exam_participants(exam_id, status);

-- 4. Index for fast lookup and upsert of student answers during live exam:
CREATE INDEX IF NOT EXISTS idx_student_answers_exam_user_q 
  ON student_answers(exam_id, user_id, question_id);

-- 5. Index for live proctoring event stream sorted by time:
CREATE INDEX IF NOT EXISTS idx_audit_logs_exam_occurred 
  ON audit_logs(exam_id, occurred_at DESC);

-- 6. Case-insensitive email index for secure, performant auth:
CREATE INDEX IF NOT EXISTS idx_users_email_lower 
  ON users(LOWER(email));
