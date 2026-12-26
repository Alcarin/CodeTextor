-- Migration: 000017_index_outline_nodes_name.down.sql
-- Purpose: Drop index on outline_nodes(name).

DROP INDEX IF EXISTS idx_outline_nodes_name;
