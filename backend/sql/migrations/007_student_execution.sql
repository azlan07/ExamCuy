-- Create audit_logs table to store cheat warnings/events
CREATE TABLE IF NOT EXISTS audit_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    exam_id UUID NOT NULL REFERENCES exams(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    event VARCHAR(255) NOT NULL,
    payload JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Index for fast lookup on audit logs
CREATE INDEX IF NOT EXISTS idx_audit_logs_exam_user ON audit_logs(exam_id, user_id);

-- Add last_heartbeat_at column to exam_participants
ALTER TABLE exam_participants ADD COLUMN IF NOT EXISTS last_heartbeat_at TIMESTAMPTZ;
