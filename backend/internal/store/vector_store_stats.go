package store

import (
	"path/filepath"
	"sort"
	"strings"
	"time"

	"CodeTextor/backend/pkg/models"
)

// GetDetailedStats returns rich SQLite-backed analytics about the indexed repository.
func (s *VectorStore) GetDetailedStats() (*models.ProjectDetailedStats, error) {
	result := &models.ProjectDetailedStats{
		Languages:         []models.LanguageStat{},
		FileTypes:         []models.FileTypeStat{},
		SymbolKinds:       []models.StatCount{},
		Visibility:        []models.StatCount{},
		Directories:       []models.DirectoryStat{},
		TopCalledSymbols:  []models.TopSymbolStat{},
		TopCalledInternal: []models.TopSymbolStat{},
		TopCalledExternal: []models.TopSymbolStat{},
		TopFilesBySymbols: []models.TopFileStat{},
		TopFilesByLines:   []models.TopFileStat{},
		RecentFiles:       []models.TopFileStat{},
		ComputedAtUnix:    time.Now().Unix(),
	}

	// 1. Core file & byte totals (real vs virtual)
	_ = s.db.QueryRow(`
		SELECT
			COALESCE(SUM(CASE WHEN COALESCE(is_virtual, 0) = 0 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN COALESCE(is_virtual, 0) = 1 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN COALESCE(is_virtual, 0) = 0 THEN COALESCE(size_bytes, 0) ELSE 0 END), 0)
		FROM files
	`).Scan(&result.RealFiles, &result.VirtualFiles, &result.TotalSourceBytes)

	// 2. Chunk tokens & doc coverage
	_ = s.db.QueryRow(`
		SELECT
			COUNT(*),
			COALESCE(SUM(COALESCE(token_count, 0)), 0),
			COALESCE(SUM(CASE WHEN doc_string IS NOT NULL AND TRIM(doc_string) != '' THEN 1 ELSE 0 END), 0)
		FROM chunks
	`).Scan(&result.TotalChunks, &result.TotalTokens, &result.DocumentedChunks)

	// 3. Outline nodes, references, resolved references, implementations
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM outline_nodes`).Scan(&result.TotalOutlineNodes)
	_ = s.db.QueryRow(`
		SELECT
			COUNT(*),
			COALESCE(SUM(CASE WHEN target_node_id IS NOT NULL AND target_node_id != '' THEN 1 ELSE 0 END), 0)
		FROM symbol_usages
	`).Scan(&result.TotalReferences, &result.ResolvedReferences)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM symbol_implementations`).Scan(&result.TotalImplements)

	// 4. Languages distribution (symbols + distinct files + chunks)
	langMap := map[string]*models.LanguageStat{}
	ensureLang := func(lang string) *models.LanguageStat {
		key := strings.ToLower(strings.TrimSpace(lang))
		if key == "" {
			return nil
		}
		if existing, ok := langMap[key]; ok {
			return existing
		}
		entry := &models.LanguageStat{Language: key}
		langMap[key] = entry
		return entry
	}

	if rows, err := s.db.Query(`
		SELECT language, COUNT(*) AS sym_cnt, COUNT(DISTINCT file_id) AS file_cnt
		FROM symbols
		WHERE language IS NOT NULL AND TRIM(language) != ''
		GROUP BY language
	`); err == nil {
		for rows.Next() {
			var lang string
			var symCnt, fileCnt int
			if rows.Scan(&lang, &symCnt, &fileCnt) == nil {
				if entry := ensureLang(lang); entry != nil {
					entry.Symbols += symCnt
					entry.Files = fileCnt
				}
			}
		}
		rows.Close()
	}

	if rows, err := s.db.Query(`
		SELECT language, COUNT(*) AS chunk_cnt, COUNT(DISTINCT file_id) AS file_cnt
		FROM chunks
		WHERE language IS NOT NULL AND TRIM(language) != ''
		GROUP BY language
	`); err == nil {
		for rows.Next() {
			var lang string
			var chunkCnt, fileCnt int
			if rows.Scan(&lang, &chunkCnt, &fileCnt) == nil {
				if entry := ensureLang(lang); entry != nil {
					entry.Chunks += chunkCnt
					if fileCnt > entry.Files {
						entry.Files = fileCnt
					}
				}
			}
		}
		rows.Close()
	}

	for _, v := range langMap {
		result.Languages = append(result.Languages, *v)
	}
	sort.Slice(result.Languages, func(i, j int) bool {
		if result.Languages[i].Symbols != result.Languages[j].Symbols {
			return result.Languages[i].Symbols > result.Languages[j].Symbols
		}
		return result.Languages[i].Chunks > result.Languages[j].Chunks
	})
	if len(result.Languages) > 12 {
		result.Languages = result.Languages[:12]
	}

	// 5. File extensions / types from real files
	extMap := map[string]*models.FileTypeStat{}
	if rows, err := s.db.Query(`
		SELECT path, COALESCE(size_bytes, 0)
		FROM files
		WHERE COALESCE(is_virtual, 0) = 0
	`); err == nil {
		for rows.Next() {
			var p string
			var size int64
			if rows.Scan(&p, &size) == nil {
				ext := strings.ToLower(filepath.Ext(p))
				if ext == "" {
					ext = "(no ext)"
				}
				entry, ok := extMap[ext]
				if !ok {
					entry = &models.FileTypeStat{Extension: ext}
					extMap[ext] = entry
				}
				entry.Files++
				entry.SizeBytes += size
			}
		}
		rows.Close()
	}
	for _, v := range extMap {
		result.FileTypes = append(result.FileTypes, *v)
	}
	sort.Slice(result.FileTypes, func(i, j int) bool {
		if result.FileTypes[i].Files != result.FileTypes[j].Files {
			return result.FileTypes[i].Files > result.FileTypes[j].Files
		}
		return result.FileTypes[i].SizeBytes > result.FileTypes[j].SizeBytes
	})
	if len(result.FileTypes) > 10 {
		result.FileTypes = result.FileTypes[:10]
	}

	// 6. Symbol kinds breakdown
	if rows, err := s.db.Query(`
		SELECT LOWER(TRIM(kind)) AS k, COUNT(*) AS cnt
		FROM symbols
		WHERE kind IS NOT NULL AND TRIM(kind) != ''
		GROUP BY k
		ORDER BY cnt DESC
		LIMIT 10
	`); err == nil {
		for rows.Next() {
			var item models.StatCount
			if rows.Scan(&item.Name, &item.Count) == nil {
				result.SymbolKinds = append(result.SymbolKinds, item)
			}
		}
		rows.Close()
	}

	// 7. Chunk visibility breakdown
	if rows, err := s.db.Query(`
		SELECT COALESCE(NULLIF(LOWER(TRIM(visibility)), ''), 'unspecified') AS vis, COUNT(*) AS cnt
		FROM chunks
		GROUP BY vis
		ORDER BY cnt DESC
		LIMIT 6
	`); err == nil {
		for rows.Next() {
			var item models.StatCount
			if rows.Scan(&item.Name, &item.Count) == nil {
				result.Visibility = append(result.Visibility, item)
			}
		}
		rows.Close()
	}

	// 8. Top-level directories distribution
	if dirs, err := s.GetDirectoryBreakdown(""); err == nil {
		result.Directories = dirs
	}

	// 9. Top most-called symbols (all, internal, external)
	queryTopSymbols := func(whereClause string) []models.TopSymbolStat {
		items := []models.TopSymbolStat{}
		rows, err := s.db.Query(`
			SELECT o.name, o.kind, f.path, o.start_line, COALESCE(f.is_virtual, 0), COUNT(*) AS callers
			FROM symbol_usages u
			JOIN outline_nodes o ON o.id = u.target_node_id
			JOIN files f ON f.pk = o.file_id
			WHERE u.target_node_id IS NOT NULL AND u.target_node_id != '' ` + whereClause + `
			GROUP BY o.id
			ORDER BY callers DESC
			LIMIT 10
		`)
		if err != nil {
			return items
		}
		defer rows.Close()
		for rows.Next() {
			var item models.TopSymbolStat
			var isVirt int
			if rows.Scan(&item.Name, &item.Kind, &item.FilePath, &item.Line, &isVirt, &item.Callers) == nil {
				item.Resolved = true
				item.IsExternal = isVirt != 0
				items = append(items, item)
			}
		}
		return items
	}

	result.TopCalledSymbols = queryTopSymbols("")
	result.TopCalledInternal = queryTopSymbols("AND COALESCE(f.is_virtual, 0) = 0")
	result.TopCalledExternal = queryTopSymbols("AND COALESCE(f.is_virtual, 0) = 1")

	// Fallback: if no resolved targets yet, show top raw call names as external/unresolved
	if len(result.TopCalledSymbols) == 0 {
		if rows, err := s.db.Query(`
			SELECT raw_target_name, COUNT(*) AS callers
			FROM symbol_usages
			WHERE raw_target_name IS NOT NULL AND TRIM(raw_target_name) != ''
			GROUP BY raw_target_name
			ORDER BY callers DESC
			LIMIT 10
		`); err == nil {
			for rows.Next() {
				var item models.TopSymbolStat
				if rows.Scan(&item.Name, &item.Callers) == nil {
					item.Kind = "reference"
					item.Resolved = false
					item.IsExternal = true
					result.TopCalledSymbols = append(result.TopCalledSymbols, item)
					result.TopCalledExternal = append(result.TopCalledExternal, item)
				}
			}
			rows.Close()
		}
	}

	// 10. Top files by symbol density
	if rows, err := s.db.Query(`
		SELECT
			f.path,
			COALESCE(sc.sym_cnt, 0) AS sym_cnt,
			f.chunk_count,
			COALESCE(lc.max_line, 0) AS lines,
			COALESCE(f.size_bytes, 0),
			f.updated_at
		FROM files f
		LEFT JOIN (SELECT file_id, COUNT(*) AS sym_cnt FROM symbols GROUP BY file_id) sc ON sc.file_id = f.pk
		LEFT JOIN (SELECT file_id, MAX(end_line) AS max_line FROM outline_nodes GROUP BY file_id) lc ON lc.file_id = f.pk
		WHERE COALESCE(f.is_virtual, 0) = 0
		ORDER BY sym_cnt DESC, lines DESC
		LIMIT 10
	`); err == nil {
		for rows.Next() {
			var item models.TopFileStat
			if rows.Scan(&item.Path, &item.Symbols, &item.Chunks, &item.Lines, &item.SizeBytes, &item.UpdatedAt) == nil {
				result.TopFilesBySymbols = append(result.TopFilesBySymbols, item)
			}
		}
		rows.Close()
	}

	// 10b. Top files by lines of code (largest to smallest)
	if rows, err := s.db.Query(`
		SELECT
			f.path,
			COALESCE(sc.sym_cnt, 0) AS sym_cnt,
			f.chunk_count,
			COALESCE(lc.max_line, 0) AS lines,
			COALESCE(f.size_bytes, 0),
			f.updated_at
		FROM files f
		LEFT JOIN (SELECT file_id, COUNT(*) AS sym_cnt FROM symbols GROUP BY file_id) sc ON sc.file_id = f.pk
		LEFT JOIN (SELECT file_id, MAX(end_line) AS max_line FROM outline_nodes GROUP BY file_id) lc ON lc.file_id = f.pk
		WHERE COALESCE(f.is_virtual, 0) = 0
		ORDER BY lines DESC, COALESCE(f.size_bytes, 0) DESC
		LIMIT 10
	`); err == nil {
		for rows.Next() {
			var item models.TopFileStat
			if rows.Scan(&item.Path, &item.Symbols, &item.Chunks, &item.Lines, &item.SizeBytes, &item.UpdatedAt) == nil {
				result.TopFilesByLines = append(result.TopFilesByLines, item)
			}
		}
		rows.Close()
	}

	// 11. Recently analyzed / updated files (evidence of live indexing)
	if rows, err := s.db.Query(`
		SELECT
			f.path,
			COALESCE(sc.sym_cnt, 0) AS sym_cnt,
			f.chunk_count,
			COALESCE(lc.max_line, 0) AS lines,
			COALESCE(f.size_bytes, 0),
			f.updated_at
		FROM files f
		LEFT JOIN (SELECT file_id, COUNT(*) AS sym_cnt FROM symbols GROUP BY file_id) sc ON sc.file_id = f.pk
		LEFT JOIN (SELECT file_id, MAX(end_line) AS max_line FROM outline_nodes GROUP BY file_id) lc ON lc.file_id = f.pk
		WHERE COALESCE(f.is_virtual, 0) = 0
		ORDER BY f.updated_at DESC
		LIMIT 8
	`); err == nil {
		for rows.Next() {
			var item models.TopFileStat
			if rows.Scan(&item.Path, &item.Symbols, &item.Chunks, &item.Lines, &item.SizeBytes, &item.UpdatedAt) == nil {
				result.RecentFiles = append(result.RecentFiles, item)
			}
		}
		rows.Close()
	}

	s.populateOptimizationAnalytics(result)

	return result, nil
}

// GetDirectoryBreakdown returns immediate child directories and files under prefix with aggregated metrics.
func (s *VectorStore) GetDirectoryBreakdown(prefix string) ([]models.DirectoryStat, error) {
	normPrefix := strings.Trim(strings.ReplaceAll(prefix, `\`, "/"), "/")
	if normPrefix != "" {
		normPrefix += "/"
	}

	rows, err := s.db.Query(`
		SELECT
			replace(f.path, '\', '/') AS norm_path,
			COALESCE(sc.sym_cnt, 0) AS sym_cnt,
			f.chunk_count,
			COALESCE(f.size_bytes, 0)
		FROM files f
		LEFT JOIN (SELECT file_id, COUNT(*) AS sym_cnt FROM symbols GROUP BY file_id) sc ON sc.file_id = f.pk
		WHERE COALESCE(f.is_virtual, 0) = 0
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	grouped := map[string]*models.DirectoryStat{}
	for rows.Next() {
		var normPath string
		var symCnt, chunkCnt int
		var sizeBytes int64
		if err := rows.Scan(&normPath, &symCnt, &chunkCnt, &sizeBytes); err != nil {
			continue
		}
		normPath = strings.TrimLeft(normPath, "/")
		if normPrefix != "" && !strings.HasPrefix(normPath, normPrefix) {
			continue
		}
		rel := strings.TrimPrefix(normPath, normPrefix)
		if rel == "" {
			continue
		}

		slashIdx := strings.IndexByte(rel, '/')
		isDir := slashIdx >= 0
		name := rel
		entryPath := normPath
		if isDir {
			name = rel[:slashIdx]
			entryPath = normPrefix + name
		}

		entry, ok := grouped[name]
		if !ok {
			entry = &models.DirectoryStat{
				Name:  name,
				Path:  entryPath,
				IsDir: isDir,
			}
			grouped[name] = entry
		} else if isDir {
			entry.IsDir = true
			entry.Path = normPrefix + name
		}
		entry.Files++
		entry.Symbols += symCnt
		entry.Chunks += chunkCnt
		entry.SizeBytes += sizeBytes
	}

	result := make([]models.DirectoryStat, 0, len(grouped))
	for _, entry := range grouped {
		result = append(result, *entry)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Symbols != result[j].Symbols {
			return result[i].Symbols > result[j].Symbols
		}
		if result[i].Files != result[j].Files {
			return result[i].Files > result[j].Files
		}
		return result[i].SizeBytes > result[j].SizeBytes
	})
	if len(result) > 16 {
		result = result[:16]
	}
	return result, nil
}
