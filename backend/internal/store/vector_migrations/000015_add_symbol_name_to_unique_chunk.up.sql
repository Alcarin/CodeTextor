-- Migration: Add symbol_name to unique chunk location constraint
-- This allows different symbols to share the same line/byte range (e.g. Markdown headers)
-- while still preventing true duplicate entries of the same symbol record.

DROP INDEX IF EXISTS idx_chunks_unique_location;

CREATE UNIQUE INDEX idx_chunks_unique_location
ON chunks(file_id, line_start, line_end, char_start, char_end, symbol_name);
