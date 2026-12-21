-- Migration: 016_add_max_grade_to_exams.sql
-- Add max_grade column to exams table (default 100)

ALTER TABLE exams ADD COLUMN IF NOT EXISTS max_grade INTEGER NOT NULL DEFAULT 100;
