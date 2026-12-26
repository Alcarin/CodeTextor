package store

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"CodeTextor/backend/pkg/models"
)

// niceRound rounds a positive integer to a clean human-readable threshold.
func niceRound(v int) int {
	if v <= 10 {
		return max(1, v)
	}
	mag := math.Pow(10, math.Floor(math.Log10(float64(v))))
	norm := float64(v) / mag
	var rounded float64
	switch {
	case norm < 1.5:
		rounded = 1
	case norm < 3.0:
		rounded = 2.5
	case norm < 7.0:
		rounded = 5
	default:
		rounded = 10
	}
	res := int(math.Round(rounded * mag))
	if res < 1 {
		return 1
	}
	return res
}

// buildAdaptiveBuckets partitions positive integer samples into data-driven histogram buckets
// using rounded percentiles so thresholds adapt naturally to any repository size.
func buildAdaptiveBuckets(values []int) []models.StatCount {
	if len(values) == 0 {
		return []models.StatCount{}
	}
	sorted := make([]int, 0, len(values))
	for _, v := range values {
		if v > 0 {
			sorted = append(sorted, v)
		}
	}
	if len(sorted) == 0 {
		return []models.StatCount{}
	}
	sort.Ints(sorted)

	n := len(sorted)
	maxVal := sorted[n-1]
	minVal := sorted[0]
	if maxVal == minVal {
		return []models.StatCount{{Name: fmt.Sprintf("%d", maxVal), Count: n}}
	}

	percentiles := []float64{0.2, 0.4, 0.6, 0.8, 0.95}
	cuts := make([]int, 0, len(percentiles))
	seen := map[int]bool{}
	for _, p := range percentiles {
		idx := int(math.Round(p * float64(n-1)))
		if idx < 0 {
			idx = 0
		}
		if idx >= n {
			idx = n - 1
		}
		cut := niceRound(sorted[idx])
		if cut > minVal && cut < maxVal && !seen[cut] {
			seen[cut] = true
			cuts = append(cuts, cut)
		}
	}
	sort.Ints(cuts)

	if len(cuts) == 0 {
		mid := niceRound((minVal + maxVal) / 2)
		if mid > minVal && mid < maxVal {
			cuts = []int{mid}
		} else {
			cuts = []int{(minVal + maxVal) / 2}
		}
	}

	labels := make([]string, len(cuts)+1)
	counts := make([]int, len(cuts)+1)
	labels[0] = fmt.Sprintf("<%d", cuts[0])
	for i := 1; i < len(cuts); i++ {
		labels[i] = fmt.Sprintf("%d-%d", cuts[i-1], cuts[i])
	}
	labels[len(cuts)] = fmt.Sprintf(">%d", cuts[len(cuts)-1])

	for _, v := range sorted {
		placed := false
		for i, cut := range cuts {
			if v < cut {
				counts[i]++
				placed = true
				break
			}
		}
		if !placed {
			counts[len(cuts)]++
		}
	}

	out := make([]models.StatCount, 0, len(labels))
	for i, lbl := range labels {
		out = append(out, models.StatCount{Name: lbl, Count: counts[i]})
	}
	return out
}

func (s *VectorStore) populateOptimizationAnalytics(result *models.ProjectDetailedStats) {
	result.FileScatter = []models.FileScatterPoint{}
	result.FileLineBuckets = []models.StatCount{}
	result.ChunkTokenBuckets = []models.StatCount{}
	result.TopFanOutSymbols = []models.FanOutSymbolStat{}
	result.UnreferencedSymbols = []models.UnreferencedSymbolStat{}
	result.ModuleDependencies = []models.ModuleDependency{}

	// 1. File scatter (lines vs symbols) & adaptive file-lines histogram
	allLineCounts := []int{}
	if rows, err := s.db.Query(`
		SELECT
			f.path,
			COALESCE(lc.max_line, 0) AS lines,
			COALESCE(sc.sym_cnt, 0) AS sym_cnt,
			f.chunk_count,
			COALESCE(f.size_bytes, 0)
		FROM files f
		LEFT JOIN (SELECT file_id, COUNT(*) AS sym_cnt FROM symbols GROUP BY file_id) sc ON sc.file_id = f.pk
		LEFT JOIN (SELECT file_id, MAX(end_line) AS max_line FROM outline_nodes GROUP BY file_id) lc ON lc.file_id = f.pk
		WHERE COALESCE(f.is_virtual, 0) = 0
		ORDER BY lines DESC, sym_cnt DESC
	`); err == nil {
		for rows.Next() {
			var pt models.FileScatterPoint
			if rows.Scan(&pt.Path, &pt.Lines, &pt.Symbols, &pt.Chunks, &pt.SizeBytes) == nil {
				if pt.Lines > 0 {
					allLineCounts = append(allLineCounts, pt.Lines)
					if len(result.FileScatter) < 300 {
						result.FileScatter = append(result.FileScatter, pt)
					}
				}
			}
		}
		rows.Close()
	}
	result.FileLineBuckets = buildAdaptiveBuckets(allLineCounts)

	// 2. Adaptive chunk token_count histogram
	tokenCounts := []int{}
	if rows, err := s.db.Query(`
		SELECT token_count
		FROM chunks
		WHERE token_count IS NOT NULL AND token_count > 0
	`); err == nil {
		for rows.Next() {
			var t int
			if rows.Scan(&t) == nil {
				tokenCounts = append(tokenCounts, t)
			}
		}
		rows.Close()
	}
	result.ChunkTokenBuckets = buildAdaptiveBuckets(tokenCounts)

	// 3. Top fan-out symbols (most distinct calls made by a single function/method)
	if rows, err := s.db.Query(`
		SELECT o.name, o.kind, f.path, o.start_line, COUNT(DISTINCT u.raw_target_name) AS calls
		FROM symbol_usages u
		JOIN outline_nodes o ON o.id = u.caller_node_id
		JOIN files f ON f.pk = o.file_id
		WHERE COALESCE(f.is_virtual, 0) = 0
		GROUP BY o.id
		ORDER BY calls DESC
		LIMIT 10
	`); err == nil {
		for rows.Next() {
			var item models.FanOutSymbolStat
			if rows.Scan(&item.Name, &item.Kind, &item.FilePath, &item.Line, &item.Calls) == nil {
				result.TopFanOutSymbols = append(result.TopFanOutSymbols, item)
			}
		}
		rows.Close()
	}

	// 4. Unreferenced function/method candidates (excluding main/init/test files)
	_ = s.db.QueryRow(`
		SELECT COUNT(*)
		FROM outline_nodes o
		JOIN files f ON f.pk = o.file_id
		LEFT JOIN symbol_usages u ON u.target_node_id = o.id
		WHERE COALESCE(f.is_virtual, 0) = 0
		  AND LOWER(o.kind) IN ('function', 'method')
		  AND LOWER(o.name) NOT IN ('main', 'init')
		  AND LOWER(f.path) NOT LIKE '%_test.%'
		  AND LOWER(f.path) NOT LIKE '%.test.%'
		  AND LOWER(f.path) NOT LIKE '%.spec.%'
		  AND u.id IS NULL
	`).Scan(&result.UnreferencedCount)

	if rows, err := s.db.Query(`
		SELECT o.name, o.kind, f.path, o.start_line
		FROM outline_nodes o
		JOIN files f ON f.pk = o.file_id
		LEFT JOIN symbol_usages u ON u.target_node_id = o.id
		WHERE COALESCE(f.is_virtual, 0) = 0
		  AND LOWER(o.kind) IN ('function', 'method')
		  AND LOWER(o.name) NOT IN ('main', 'init')
		  AND LOWER(f.path) NOT LIKE '%_test.%'
		  AND LOWER(f.path) NOT LIKE '%.test.%'
		  AND LOWER(f.path) NOT LIKE '%.spec.%'
		  AND u.id IS NULL
		ORDER BY f.path ASC, o.start_line ASC
		LIMIT 12
	`); err == nil {
		for rows.Next() {
			var item models.UnreferencedSymbolStat
			if rows.Scan(&item.Name, &item.Kind, &item.FilePath, &item.Line) == nil {
				result.UnreferencedSymbols = append(result.UnreferencedSymbols, item)
			}
		}
		rows.Close()
	}

	// 5. Directed module (top-level dir) dependencies for Sankey chart
	if rows, err := s.db.Query(`
		SELECT
			CASE
				WHEN instr(replace(fc.path, '\', '/'), '/') > 0
				THEN substr(replace(fc.path, '\', '/'), 1, instr(replace(fc.path, '\', '/'), '/') - 1)
				ELSE '(root)'
			END AS src_dir,
			CASE
				WHEN instr(replace(ft.path, '\', '/'), '/') > 0
				THEN substr(replace(ft.path, '\', '/'), 1, instr(replace(ft.path, '\', '/'), '/') - 1)
				ELSE '(root)'
			END AS dst_dir,
			COUNT(*) AS cnt
		FROM symbol_usages u
		JOIN outline_nodes oc ON oc.id = u.caller_node_id
		JOIN files fc ON fc.pk = oc.file_id
		JOIN outline_nodes ot ON ot.id = u.target_node_id
		JOIN files ft ON ft.pk = ot.file_id
		WHERE COALESCE(fc.is_virtual, 0) = 0
		  AND COALESCE(ft.is_virtual, 0) = 0
		GROUP BY src_dir, dst_dir
		HAVING src_dir != dst_dir
		ORDER BY cnt DESC
		LIMIT 20
	`); err == nil {
		for rows.Next() {
			var dep models.ModuleDependency
			if rows.Scan(&dep.Source, &dep.Target, &dep.Count) == nil {
				result.ModuleDependencies = append(result.ModuleDependencies, dep)
			}
		}
		rows.Close()
	}
}

// GetTopSymbolsPage returns a paginated slice of most-called symbols filtered by scope ("all", "internal", "external").
func (s *VectorStore) GetTopSymbolsPage(scope string, offset, limit int) (*models.PagedTopSymbols, error) {
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}

	whereClause := ""
	switch scope {
	case "internal":
		whereClause = "AND COALESCE(f.is_virtual, 0) = 0"
	case "external":
		whereClause = "AND COALESCE(f.is_virtual, 0) = 1"
	}

	res := &models.PagedTopSymbols{Items: []models.TopSymbolStat{}}
	_ = s.db.QueryRow(`
		SELECT COUNT(DISTINCT o.id)
		FROM symbol_usages u
		JOIN outline_nodes o ON o.id = u.target_node_id
		JOIN files f ON f.pk = o.file_id
		WHERE u.target_node_id IS NOT NULL AND u.target_node_id != '' `+whereClause,
	).Scan(&res.Total)

	rows, err := s.db.Query(`
		SELECT o.name, o.kind, f.path, o.start_line, COALESCE(f.is_virtual, 0), COUNT(*) AS callers
		FROM symbol_usages u
		JOIN outline_nodes o ON o.id = u.target_node_id
		JOIN files f ON f.pk = o.file_id
		WHERE u.target_node_id IS NOT NULL AND u.target_node_id != '' `+whereClause+`
		GROUP BY o.id
		ORDER BY callers DESC
		LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item models.TopSymbolStat
		var isVirt int
		if rows.Scan(&item.Name, &item.Kind, &item.FilePath, &item.Line, &isVirt, &item.Callers) == nil {
			item.Resolved = true
			item.IsExternal = isVirt != 0
			res.Items = append(res.Items, item)
		}
	}
	return res, nil
}

// GetTopFilesPage returns a paginated slice of real files ranked by "lines" or "symbols".
func (s *VectorStore) GetTopFilesPage(sortBy string, offset, limit int) (*models.PagedTopFiles, error) {
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}

	orderBy := "sym_cnt DESC, lines DESC"
	if sortBy == "lines" {
		orderBy = "lines DESC, COALESCE(f.size_bytes, 0) DESC"
	}

	res := &models.PagedTopFiles{Items: []models.TopFileStat{}}
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM files WHERE COALESCE(is_virtual, 0) = 0`).Scan(&res.Total)

	rows, err := s.db.Query(`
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
		ORDER BY `+orderBy+`
		LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item models.TopFileStat
		if rows.Scan(&item.Path, &item.Symbols, &item.Chunks, &item.Lines, &item.SizeBytes, &item.UpdatedAt) == nil {
			res.Items = append(res.Items, item)
		}
	}
	return res, nil
}

// GetUnreferencedSymbolsPage returns a paginated list of non-test function/method candidates
// with zero recorded callers in symbol_usages, optionally filtered by path prefix and kind.
func (s *VectorStore) GetUnreferencedSymbolsPage(prefix, kind string, offset, limit int) (*models.PagedUnreferencedSymbols, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	if offset < 0 {
		offset = 0
	}

	normPrefix := strings.Trim(strings.ReplaceAll(prefix, `\`, "/"), "/")
	kindFilter := strings.ToLower(strings.TrimSpace(kind))

	where := `
		WHERE COALESCE(f.is_virtual, 0) = 0
		  AND LOWER(o.kind) IN ('function', 'method')
		  AND LOWER(o.name) NOT IN ('main', 'init')
		  AND LOWER(f.path) NOT LIKE '%_test.%'
		  AND LOWER(f.path) NOT LIKE '%.test.%'
		  AND LOWER(f.path) NOT LIKE '%.spec.%'
		  AND u.id IS NULL
	`
	args := []any{}
	if normPrefix != "" {
		where += " AND replace(f.path, '\\', '/') LIKE ? "
		args = append(args, normPrefix+"%")
	}
	if kindFilter == "function" || kindFilter == "method" {
		where += " AND LOWER(o.kind) = ? "
		args = append(args, kindFilter)
	}

	res := &models.PagedUnreferencedSymbols{Items: []models.UnreferencedSymbolStat{}}
	countQuery := `
		SELECT COUNT(*)
		FROM outline_nodes o
		JOIN files f ON f.pk = o.file_id
		LEFT JOIN symbol_usages u ON u.target_node_id = o.id
	` + where
	_ = s.db.QueryRow(countQuery, args...).Scan(&res.Total)

	dataQuery := `
		SELECT o.name, o.kind, f.path, o.start_line
		FROM outline_nodes o
		JOIN files f ON f.pk = o.file_id
		LEFT JOIN symbol_usages u ON u.target_node_id = o.id
	` + where + `
		ORDER BY f.path ASC, o.start_line ASC
		LIMIT ? OFFSET ?
	`
	dataArgs := append(append([]any{}, args...), limit, offset)
	rows, err := s.db.Query(dataQuery, dataArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item models.UnreferencedSymbolStat
		if rows.Scan(&item.Name, &item.Kind, &item.FilePath, &item.Line) == nil {
			res.Items = append(res.Items, item)
		}
	}
	return res, nil
}
