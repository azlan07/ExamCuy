-- Migration to alter audit_logs to match the requested schema
DROP TABLE IF EXISTS audit_logs;

CREATE TABLE audit_logs (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  exam_id UUID REFERENCES exams(id) ON DELETE CASCADE,
  user_id UUID REFERENCES users(id) ON DELETE CASCADE,
  event_type VARCHAR(50) NOT NULL,  -- 'tab_hidden' | 'clipboard_paste' | 'devtools_open' | 'window_blur'
  event_data JSONB,
  occurred_at TIMESTAMPTZ DEFAULT NOW()
);

-- Index for fast lookup on audit logs
CREATE INDEX IF NOT EXISTS idx_audit_logs_exam_user ON audit_logs(exam_id, user_id);
