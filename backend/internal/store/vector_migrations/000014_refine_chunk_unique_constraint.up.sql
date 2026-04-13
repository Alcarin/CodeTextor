-- Migration: Refine unique constraint for chunks to include byte offsets
-- This allows multiple chunks to overlap in line range (for very long lines) 
-- while still preventing true duplicates and maintaining database integrity.

DROP INDEX IF EXISTS idx_chunks_unique_location;

-- Create a more granular unique index that includes byte offsets
CREATE UNIQUE INDEX idx_chunks_unique_location
ON chunks(file_id, line_start, line_end, char_start, char_end);
