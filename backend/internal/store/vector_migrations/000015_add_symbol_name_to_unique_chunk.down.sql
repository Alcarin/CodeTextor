-- Migration: Rollback unique chunk location to exclude symbol_name

DROP INDEX IF EXISTS idx_chunks_unique_location;

CREATE UNIQUE INDEX idx_chunks_unique_location
ON chunks(file_id, line_start, line_end, char_start, char_end);
