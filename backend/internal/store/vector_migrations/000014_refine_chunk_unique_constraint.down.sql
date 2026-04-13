-- Migration: Rollback unique constraint to line-level granularity
-- WARNING: This may fail if there are already multiple chunks for the same line range.

DROP INDEX IF EXISTS idx_chunks_unique_location;

CREATE UNIQUE INDEX idx_chunks_unique_location
ON chunks(file_id, line_start, line_end);
