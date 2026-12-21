-- Migration to add IP Address, User Agent, Cheat Count and Heartbeat tracking columns to exam_participants
ALTER TABLE exam_participants
  ADD COLUMN IF NOT EXISTS last_heartbeat_at TIMESTAMPTZ,
  ADD COLUMN IF NOT EXISTS ip_address INET,
  ADD COLUMN IF NOT EXISTS user_agent TEXT,
  ADD COLUMN IF NOT EXISTS cheat_count INT DEFAULT 0;
