package store

import (
	"fmt"
	"log"
)

const (
	// compactMinFreeBytesAbsolute triggers compaction unconditionally above this freelist size.
	compactMinFreeBytesAbsolute int64 = 10 * 1024 * 1024 // 10 MiB
	// compactMinFreeBytesRatio triggers compaction when freelist exceeds compactFreeRatio of the DB.
	compactMinFreeBytesRatio int64 = 2 * 1024 * 1024 // 2 MiB
	// compactFreeRatioNumerator / compactFreeRatioDenominator = 25%.
	compactFreeRatioNumerator   int64 = 1
	compactFreeRatioDenominator int64 = 4
)

func shouldCompact(freeBytes, totalBytes int64) bool {
	if freeBytes <= 0 || totalBytes <= 0 {
		return false
	}
	if freeBytes >= compactMinFreeBytesAbsolute {
		return true
	}
	return freeBytes >= compactMinFreeBytesRatio &&
		freeBytes*compactFreeRatioDenominator >= totalBytes*compactFreeRatioNumerator
}

// freelistStats returns the number of free (reclaimable) bytes and total database bytes.
func (s *VectorStore) freelistStats() (freeBytes int64, totalBytes int64, err error) {
	var pageSize, pageCount, freelistCount int64
	if err := s.db.QueryRow(`PRAGMA page_size`).Scan(&pageSize); err != nil {
		return 0, 0, fmt.Errorf("failed to query page_size: %w", err)
	}
	if err := s.db.QueryRow(`PRAGMA page_count`).Scan(&pageCount); err != nil {
		return 0, 0, fmt.Errorf("failed to query page_count: %w", err)
	}
	if err := s.db.QueryRow(`PRAGMA freelist_count`).Scan(&freelistCount); err != nil {
		return 0, 0, fmt.Errorf("failed to query freelist_count: %w", err)
	}
	return freelistCount * pageSize, pageCount * pageSize, nil
}

// Compact reclaims unused pages in the SQLite database via VACUUM and truncates the WAL file.
func (s *VectorStore) Compact() error {
	freeBefore, totalBefore, err := s.freelistStats()
	if err != nil {
		return err
	}

	if _, err := s.db.Exec(`VACUUM`); err != nil {
		return fmt.Errorf("failed to vacuum vector database: %w", err)
	}

	// Best-effort WAL truncation so disk usage shrinks immediately after VACUUM.
	if _, err := s.db.Exec(`PRAGMA wal_checkpoint(TRUNCATE)`); err != nil {
		log.Printf("[VectorStore] Warning: WAL checkpoint after VACUUM failed for %s: %v", s.projectID, err)
	}

	_, totalAfter, err := s.freelistStats()
	if err == nil {
		log.Printf("[VectorStore] Compacted DB for %s: %.2f MB -> %.2f MB (reclaimed freelist: %.2f MB)",
			s.projectID,
			float64(totalBefore)/(1024*1024),
			float64(totalAfter)/(1024*1024),
			float64(freeBefore)/(1024*1024),
		)
	}
	return nil
}

// maybeCompact compacts the database only when reclaimable freelist space crosses threshold.
func (s *VectorStore) maybeCompact() error {
	freeBytes, totalBytes, err := s.freelistStats()
	if err != nil {
		return err
	}
	if !shouldCompact(freeBytes, totalBytes) {
		return nil
	}
	return s.Compact()
}
