-- Migration: 000016_add_indexing_progress_persistence.up.sql
-- Purpose: Add columns to persist indexing progress in the project metadata table.

ALTER TABLE project_meta ADD COLUMN expected_files INTEGER DEFAULT 0;
ALTER TABLE project_meta ADD COLUMN processed_files INTEGER DEFAULT 0;
