-- Migration: 000017_index_outline_nodes_name.up.sql
-- Purpose: Index outline_nodes(name) to avoid full table scans during symbol linking.

CREATE INDEX IF NOT EXISTS idx_outline_nodes_name ON outline_nodes(name);
