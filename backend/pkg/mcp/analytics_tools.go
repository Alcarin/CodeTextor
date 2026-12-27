package mcp

import (
	"context"
	"fmt"
	"strings"

	"CodeTextor/backend/pkg/models"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

type projectAnalyticsInput struct {
	Section string `json:"section,omitempty" jsonschema_description:"overview (default), directories, topSymbols, topFiles, fanOut, or dependencies."`
	Prefix  string `json:"prefix,omitempty" jsonschema_description:"Directory prefix for section=directories (e.g. backend/internal)."`
	Scope   string `json:"scope,omitempty" jsonschema_description:"For section=topSymbols: all (default), internal, or external."`
	SortBy  string `json:"sortBy,omitempty" jsonschema_description:"For section=topFiles: lines (default) or symbols."`
	Offset  int    `json:"offset,omitempty" jsonschema_description:"Pagination offset for topSymbols/topFiles (default 0)."`
	Limit   int    `json:"limit,omitempty" jsonschema_description:"Max rows for topSymbols/topFiles (default 15, max 50)."`
}

type findUnreferencedInput struct {
	Prefix string `json:"prefix,omitempty" jsonschema_description:"Optional directory/file prefix filter (e.g. backend/pkg/services)."`
	Kind   string `json:"kind,omitempty" jsonschema_description:"all (default), function, or method."`
	Offset int    `json:"offset,omitempty" jsonschema_description:"Pagination offset (default 0)."`
	Limit  int    `json:"limit,omitempty" jsonschema_description:"Max candidates to return (default 30, max 100)."`
}

type compactTextOutput struct {
	Result string `json:"result"`
}

func formatCompactBytes(b int64) string {
	switch {
	case b >= 1024*1024:
		return fmt.Sprintf("%.1fMB", float64(b)/(1024*1024))
	case b >= 1024:
		return fmt.Sprintf("%.1fKB", float64(b)/1024)
	default:
		return fmt.Sprintf("%dB", b)
	}
}

func formatOverviewReport(basic *models.ProjectStats, d *models.ProjectDetailedStats) string {
	var b strings.Builder

	resPct := 0
	if d.TotalReferences > 0 {
		resPct = (d.ResolvedReferences * 100) / d.TotalReferences
	}
	docPct := 0
	if d.TotalChunks > 0 {
		docPct = (d.DocumentedChunks * 100) / d.TotalChunks
	}

	totalFiles := d.RealFiles
	if basic != nil && basic.TotalFiles > totalFiles {
		totalFiles = basic.TotalFiles
	}
	totalSymbols := 0
	if basic != nil {
		totalSymbols = basic.TotalSymbols
	}

	fmt.Fprintf(&b, "KPI files=%d(real=%d,virt=%d) src=%s symbols=%d chunks=%d tokens=%d outline=%d\n",
		totalFiles, d.RealFiles, d.VirtualFiles, formatCompactBytes(d.TotalSourceBytes),
		totalSymbols, d.TotalChunks, d.TotalTokens, d.TotalOutlineNodes)
	fmt.Fprintf(&b, "HEALTH refs=%d/%d(%d%% resolved) doc=%d/%d(%d%%) implements=%d unreferenced=%d\n",
		d.ResolvedReferences, d.TotalReferences, resPct,
		d.DocumentedChunks, d.TotalChunks, docPct, d.TotalImplements, d.UnreferencedCount)

	if len(d.Languages) > 0 {
		parts := make([]string, 0, min(6, len(d.Languages)))
		for _, l := range d.Languages[:min(6, len(d.Languages))] {
			parts = append(parts, fmt.Sprintf("%s(f=%d,s=%d,c=%d)", l.Language, l.Files, l.Symbols, l.Chunks))
		}
		fmt.Fprintf(&b, "LANG %s\n", strings.Join(parts, " "))
	}

	if len(d.SymbolKinds) > 0 {
		parts := make([]string, 0, min(8, len(d.SymbolKinds)))
		for _, k := range d.SymbolKinds[:min(8, len(d.SymbolKinds))] {
			parts = append(parts, fmt.Sprintf("%s:%d", k.Name, k.Count))
		}
		fmt.Fprintf(&b, "KINDS %s\n", strings.Join(parts, " "))
	}

	if len(d.FileTypes) > 0 {
		parts := make([]string, 0, min(8, len(d.FileTypes)))
		for _, ft := range d.FileTypes[:min(8, len(d.FileTypes))] {
			parts = append(parts, fmt.Sprintf("%s:%d(%s)", ft.Extension, ft.Files, formatCompactBytes(ft.SizeBytes)))
		}
		fmt.Fprintf(&b, "EXT %s\n", strings.Join(parts, " "))
	}

	if len(d.FileLineBuckets) > 0 {
		parts := make([]string, 0, len(d.FileLineBuckets))
		for _, bk := range d.FileLineBuckets {
			parts = append(parts, fmt.Sprintf("%s:%d", bk.Name, bk.Count))
		}
		fmt.Fprintf(&b, "FILE_LINES %s\n", strings.Join(parts, " "))
	}

	if len(d.ChunkTokenBuckets) > 0 {
		parts := make([]string, 0, len(d.ChunkTokenBuckets))
		for _, bk := range d.ChunkTokenBuckets {
			parts = append(parts, fmt.Sprintf("%s:%d", bk.Name, bk.Count))
		}
		fmt.Fprintf(&b, "CHUNK_TOKENS %s\n", strings.Join(parts, " "))
	}

	if len(d.ModuleDependencies) > 0 {
		parts := make([]string, 0, min(8, len(d.ModuleDependencies)))
		for _, dep := range d.ModuleDependencies[:min(8, len(d.ModuleDependencies))] {
			parts = append(parts, fmt.Sprintf("%s->%s:%d", dep.Source, dep.Target, dep.Count))
		}
		fmt.Fprintf(&b, "DEPS %s\n", strings.Join(parts, " "))
	}

	if len(d.TopCalledInternal) > 0 {
		parts := make([]string, 0, min(5, len(d.TopCalledInternal)))
		for _, s := range d.TopCalledInternal[:min(5, len(d.TopCalledInternal))] {
			parts = append(parts, fmt.Sprintf("%s(%d)", s.Name, s.Callers))
		}
		fmt.Fprintf(&b, "TOP_CALLS_INT %s\n", strings.Join(parts, " "))
	}

	if len(d.TopFanOutSymbols) > 0 {
		parts := make([]string, 0, min(5, len(d.TopFanOutSymbols)))
		for _, s := range d.TopFanOutSymbols[:min(5, len(d.TopFanOutSymbols))] {
			parts = append(parts, fmt.Sprintf("%s(%d)", s.Name, s.Calls))
		}
		fmt.Fprintf(&b, "TOP_FANOUT %s\n", strings.Join(parts, " "))
	}

	if len(d.TopFilesByLines) > 0 {
		parts := make([]string, 0, min(5, len(d.TopFilesByLines)))
		for _, f := range d.TopFilesByLines[:min(5, len(d.TopFilesByLines))] {
			parts = append(parts, fmt.Sprintf("%s(%dL,%ds)", f.Path, f.Lines, f.Symbols))
		}
		fmt.Fprintf(&b, "TOP_FILES_LINES %s\n", strings.Join(parts, " "))
	}

	return strings.TrimSpace(b.String())
}

func (m *Manager) handleProjectAnalytics(boundProjectID string) sdkmcp.ToolHandlerFor[projectAnalyticsInput, compactTextOutput] {
	return func(ctx context.Context, req *sdkmcp.CallToolRequest, input projectAnalyticsInput) (*sdkmcp.CallToolResult, compactTextOutput, error) {
		projectID, err := m.resolveProjectID(boundProjectID)
		if err != nil {
			return nil, compactTextOutput{}, err
		}

		section := strings.TrimSpace(input.Section)
		if section == "" {
			section = "overview"
		}
		limit := input.Limit
		if limit <= 0 {
			limit = 15
		} else if limit > 50 {
			limit = 50
		}
		offset := max(0, input.Offset)

		var b strings.Builder
		switch section {
		case "overview":
			basic, _ := m.projectService.GetProjectStats(projectID)
			d, err := m.projectService.GetProjectDetailedStats(projectID)
			if err != nil {
				return nil, compactTextOutput{}, err
			}
			if d == nil {
				return nil, compactTextOutput{}, fmt.Errorf("project detailed stats unavailable")
			}
			return nil, compactTextOutput{Result: formatOverviewReport(basic, d)}, nil

		case "directories":
			dirs, err := m.projectService.GetDirectoryBreakdown(projectID, input.Prefix)
			if err != nil {
				return nil, compactTextOutput{}, err
			}
			totalDirs := len(dirs)
			if len(dirs) > limit {
				dirs = dirs[:limit]
			}
			fmt.Fprintf(&b, "DIR prefix=%q total=%d count=%d\nName | Type | Files | Symbols | Chunks | Size\n", input.Prefix, totalDirs, len(dirs))
			for _, d := range dirs {
				typ := "file"
				if d.IsDir {
					typ = "dir"
				}
				fmt.Fprintf(&b, "%s | %s | %d | %d | %d | %s\n", d.Name, typ, d.Files, d.Symbols, d.Chunks, formatCompactBytes(d.SizeBytes))
			}

		case "topSymbols":
			scope := input.Scope
			if scope == "" {
				scope = "all"
			}
			page, err := m.projectService.GetTopSymbolsPage(projectID, scope, offset, limit)
			if err != nil {
				return nil, compactTextOutput{}, err
			}
			if page == nil {
				return nil, compactTextOutput{}, fmt.Errorf("top symbols unavailable")
			}
			fmt.Fprintf(&b, "TOP_SYMBOLS scope=%s total=%d offset=%d count=%d\nName | Kind | Calls | Scope | Location\n", scope, page.Total, offset, len(page.Items))
			for _, s := range page.Items {
				sc := "int"
				if s.IsExternal {
					sc = "ext"
				}
				fmt.Fprintf(&b, "%s | %s | %d | %s | %s:%d\n", s.Name, s.Kind, s.Callers, sc, s.FilePath, s.Line)
			}

		case "topFiles":
			sortBy := input.SortBy
			if sortBy != "symbols" {
				sortBy = "lines"
			}
			page, err := m.projectService.GetTopFilesPage(projectID, sortBy, offset, limit)
			if err != nil {
				return nil, compactTextOutput{}, err
			}
			if page == nil {
				return nil, compactTextOutput{}, fmt.Errorf("top files unavailable")
			}
			fmt.Fprintf(&b, "TOP_FILES sort=%s total=%d offset=%d count=%d\nPath | Lines | Symbols | Chunks | Size\n", sortBy, page.Total, offset, len(page.Items))
			for _, f := range page.Items {
				fmt.Fprintf(&b, "%s | %d | %d | %d | %s\n", f.Path, f.Lines, f.Symbols, f.Chunks, formatCompactBytes(f.SizeBytes))
			}

		case "fanOut":
			d, err := m.projectService.GetProjectDetailedStats(projectID)
			if err != nil {
				return nil, compactTextOutput{}, err
			}
			if d == nil {
				return nil, compactTextOutput{}, fmt.Errorf("fan-out stats unavailable")
			}
			fanOut := d.TopFanOutSymbols
			if len(fanOut) > limit {
				fanOut = fanOut[:limit]
			}
			fmt.Fprintf(&b, "FAN_OUT count=%d\nName | Kind | Targets | Location\n", len(fanOut))
			for _, s := range fanOut {
				fmt.Fprintf(&b, "%s | %s | %d | %s:%d\n", s.Name, s.Kind, s.Calls, s.FilePath, s.Line)
			}

		case "dependencies":
			d, err := m.projectService.GetProjectDetailedStats(projectID)
			if err != nil {
				return nil, compactTextOutput{}, err
			}
			if d == nil {
				return nil, compactTextOutput{}, fmt.Errorf("dependency stats unavailable")
			}
			deps := d.ModuleDependencies
			if len(deps) > limit {
				deps = deps[:limit]
			}
			fmt.Fprintf(&b, "DEPS count=%d\nSource -> Target | Calls\n", len(deps))
			for _, dep := range deps {
				fmt.Fprintf(&b, "%s -> %s | %d\n", dep.Source, dep.Target, dep.Count)
			}

		default:
			return nil, compactTextOutput{}, fmt.Errorf("unknown section %q (use: overview, directories, topSymbols, topFiles, fanOut, dependencies)", section)
		}

		return nil, compactTextOutput{Result: strings.TrimSpace(b.String())}, nil
	}
}

func (m *Manager) handleFindUnreferencedSymbols(boundProjectID string) sdkmcp.ToolHandlerFor[findUnreferencedInput, compactTextOutput] {
	return func(ctx context.Context, req *sdkmcp.CallToolRequest, input findUnreferencedInput) (*sdkmcp.CallToolResult, compactTextOutput, error) {
		projectID, err := m.resolveProjectID(boundProjectID)
		if err != nil {
			return nil, compactTextOutput{}, err
		}

		limit := input.Limit
		if limit <= 0 {
			limit = 30
		} else if limit > 100 {
			limit = 100
		}
		offset := max(0, input.Offset)

		page, err := m.projectService.GetUnreferencedSymbolsPage(projectID, input.Prefix, input.Kind, offset, limit)
		if err != nil {
			return nil, compactTextOutput{}, err
		}

		var b strings.Builder
		fmt.Fprintf(&b, "UNREFERENCED total=%d offset=%d count=%d prefix=%q kind=%q\n", page.Total, offset, len(page.Items), input.Prefix, input.Kind)
		if len(page.Items) > 0 {
			b.WriteString("Location | Kind | Name\n")
			for _, s := range page.Items {
				fmt.Fprintf(&b, "%s:%d | %s | %s\n", s.FilePath, s.Line, s.Kind, s.Name)
			}
		}
		b.WriteString("NOTE: excludes main/init and test files; verify dynamic/reflection/interface calls before deleting.")
		return nil, compactTextOutput{Result: b.String()}, nil
	}
}
