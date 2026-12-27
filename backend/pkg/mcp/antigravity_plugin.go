/*
  File: antigravity_plugin.go
  Purpose: Generate a project-scoped Antigravity workspace plugin (MCP + Rule + Skill).
  Author: CodeTextor project
*/

package mcp

import (
	"CodeTextor/backend/pkg/config"
	"CodeTextor/backend/pkg/models"
	_ "embed"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

//go:embed assets/logo.png
var pluginLogoPNG []byte

// PluginTemplateVersion tracks the schema/content version of generated plugins and skills.
// Bump this independently of the app version whenever SKILL.md, AGENTS.md, or plugin structure changes.
const PluginTemplateVersion = "1.1.0"

const pluginMetaFileName = ".codetextor-meta.json"

var nonSlugCharRe = regexp.MustCompile(`[^a-z0-9-]+`)
var multiHyphenRe = regexp.MustCompile(`-{2,}`)
var skillVersionRe = regexp.MustCompile(`<!--\s*codetextor-skill-version:\s*([^\s>]+)\s*-->`)

type pluginMetadata struct {
	TemplateVersion string `json:"templateVersion"`
	AppVersion      string `json:"appVersion,omitempty"`
}

type antigravityPluginManifest struct {
	Name             string   `json:"name"`
	DisplayName      string   `json:"displayName,omitempty"`
	Description      string   `json:"description,omitempty"`
	Version          string   `json:"version,omitempty"`
	Logo             string   `json:"logo,omitempty"`
	Author           string   `json:"author,omitempty"`
	SuggestedPrompts []string `json:"suggestedPrompts,omitempty"`
}

type antigravityMCPConfig struct {
	MCPServers map[string]antigravityMCPServer `json:"mcpServers"`
}

type antigravityMCPServer struct {
	URL string `json:"url"`
}

// ensureSafeWorkspaceTarget verifies that targetPath stays within rootPath and
// that no existing path component between rootPath and targetPath is a symlink.
func ensureSafeWorkspaceTarget(rootPath, targetPath string) error {
	if !isPathWithinBase(rootPath, targetPath) {
		return fmt.Errorf("path %q escapes workspace root", targetPath)
	}
	absRoot, err := filepath.Abs(rootPath)
	if err != nil {
		return err
	}
	absTarget, err := filepath.Abs(targetPath)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(absRoot, absTarget)
	if err != nil {
		return err
	}
	cur := absRoot
	for _, part := range strings.Split(rel, string(os.PathSeparator)) {
		if part == "" || part == "." {
			continue
		}
		cur = filepath.Join(cur, part)
		info, err := os.Lstat(cur)
		if err != nil {
			if os.IsNotExist(err) {
				break
			}
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing to follow symlink at %q", cur)
		}
	}
	return nil
}

// writeFileAtomic writes data to a temporary file in the same directory and
// renames it over targetPath so crashes never leave half-written config files.
func writeFileAtomic(targetPath string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(targetPath)
	tmp, err := os.CreateTemp(dir, ".codetextor-tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	if err := os.Rename(tmpPath, targetPath); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

// IsLocalHost returns true when the configured host refers to the local machine
// (loopback address, localhost, wildcard bind, or mDNS .local name).
func IsLocalHost(host string) bool {
	trimmed := strings.TrimSpace(strings.Trim(strings.ToLower(host), "[]"))
	if trimmed == "" {
		return true
	}
	if trimmed == "localhost" || strings.HasSuffix(trimmed, ".localhost") || strings.HasSuffix(trimmed, ".local") {
		return true
	}
	if ip := net.ParseIP(trimmed); ip != nil {
		return ip.IsLoopback() || ip.IsUnspecified()
	}
	return false
}

// InstallAntigravityPlugin creates or updates a workspace plugin under
// <project.Config.RootPath>/.agents/plugins/codetextor-<slug>/ containing:
//   - plugin.json
//   - assets/logo.png
//   - mcp_config.json (bound to /mcp/<project.ID>)
//   - rules/AGENTS.md (compact always-on guardrail)
//   - skills/codetextor/SKILL.md (progressive-disclosure workflow playbook)
func (m *Manager) InstallAntigravityPlugin(project *models.Project) (*models.AntigravityPluginInstallResult, error) {
	if project == nil {
		return nil, fmt.Errorf("project cannot be nil")
	}

	rootPath := strings.TrimSpace(project.Config.RootPath)
	if rootPath == "" {
		return nil, fmt.Errorf("project root path is empty")
	}

	info, err := os.Stat(rootPath)
	if err != nil {
		return nil, fmt.Errorf("project root path is not accessible: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("project root path is not a directory: %s", rootPath)
	}

	cfg := m.GetConfig()
	protocol := string(cfg.Protocol)
	if protocol == "" || protocol == string(models.MCPProtocolStdio) {
		protocol = string(models.MCPProtocolHTTP)
	}
	host := strings.TrimSpace(cfg.Host)
	if host == "" {
		host = "127.0.0.1"
	}
	serverURL := fmt.Sprintf("%s://%s:%d/mcp/%s", protocol, host, cfg.Port, url.PathEscape(project.ID))

	slug := sanitizePluginSlug(project.ID)
	pluginName := "codetextor-" + slug
	relativePath := filepath.ToSlash(filepath.Join(".agents", "plugins", pluginName))
	pluginDir := filepath.Join(rootPath, ".agents", "plugins", pluginName)

	displayLabel := strings.TrimSpace(project.Name)
	if displayLabel == "" {
		displayLabel = project.ID
	}
	manifest := antigravityPluginManifest{
		Name:        pluginName,
		DisplayName: fmt.Sprintf("CodeTextor (%s)", displayLabel),
		Description: fmt.Sprintf("Local semantic and AST code indexer for %s via CodeTextor MCP (outline, symbol search, call graphs, and impact analysis).", displayLabel),
		Version:     PluginTemplateVersion,
		Logo:        "assets/logo.png",
		Author:      "CodeTextor",
		SuggestedPrompts: []string{
			fmt.Sprintf("Map the architecture and main entry points of %s using CodeTextor", displayLabel),
			"Find all references and call graph for a symbol before refactoring",
			"Search for TODO/FIXME comments and high-coupling hotspots in the codebase",
		},
	}
	manifestBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal plugin.json: %w", err)
	}
	manifestBytes = append(manifestBytes, '\n')

	mcpConfigBytes, err := json.MarshalIndent(antigravityMCPConfig{
		MCPServers: map[string]antigravityMCPServer{
			"mcp": {URL: serverURL},
		},
	}, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal mcp_config.json: %w", err)
	}
	mcpConfigBytes = append(mcpConfigBytes, '\n')

	ruleContent := buildAntigravityRuleMarkdown(project, pluginName)
	skillContent := buildAntigravitySkillMarkdown(project, pluginName)
	metaBytes, err := json.MarshalIndent(pluginMetadata{
		TemplateVersion: PluginTemplateVersion,
		AppVersion:      config.Version,
	}, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal %s: %w", pluginMetaFileName, err)
	}
	metaBytes = append(metaBytes, '\n')

	filesToWrite := []struct {
		rel  string
		data []byte
	}{
		{rel: "plugin.json", data: manifestBytes},
		{rel: filepath.Join("assets", "logo.png"), data: pluginLogoPNG},
		{rel: "mcp_config.json", data: mcpConfigBytes},
		{rel: pluginMetaFileName, data: metaBytes},
		{rel: filepath.Join("rules", "AGENTS.md"), data: []byte(ruleContent)},
		{rel: filepath.Join("skills", "codetextor", "SKILL.md"), data: []byte(skillContent)},
	}

	written := make([]string, 0, len(filesToWrite))
	for _, f := range filesToWrite {
		fullPath := filepath.Join(pluginDir, f.rel)
		if err := ensureSafeWorkspaceTarget(rootPath, fullPath); err != nil {
			return nil, fmt.Errorf("unsafe target path for %s: %w", f.rel, err)
		}
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			return nil, fmt.Errorf("failed to create directory for %s: %w", f.rel, err)
		}
		if err := writeFileAtomic(fullPath, f.data, 0o644); err != nil {
			return nil, fmt.Errorf("failed to write %s: %w", f.rel, err)
		}
		written = append(written, filepath.ToSlash(filepath.Join(relativePath, f.rel)))
	}

	return &models.AntigravityPluginInstallResult{
		PluginName:      pluginName,
		PluginDir:       pluginDir,
		RelativePath:    relativePath,
		ServerURL:       serverURL,
		IsLocal:         IsLocalHost(host),
		TemplateVersion: PluginTemplateVersion,
		Files:           written,
	}, nil
}

func sanitizePluginSlug(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = nonSlugCharRe.ReplaceAllString(s, "-")
	s = multiHyphenRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		return "project"
	}
	return s
}

// InstallWorkspaceSkill writes a standalone, Git-safe CodeTextor SKILL.md into the
// project root for the given client ("claude" -> .claude/skills/codetextor/SKILL.md,
// "agents" -> .agents/skills/codetextor/SKILL.md). Unlike InstallAntigravityPlugin,
// the generated file contains no local host/port and is safe to commit.
func (m *Manager) InstallWorkspaceSkill(project *models.Project, client string) (*models.AntigravityPluginInstallResult, error) {
	if project == nil {
		return nil, fmt.Errorf("project cannot be nil")
	}

	rootPath := strings.TrimSpace(project.Config.RootPath)
	if rootPath == "" {
		return nil, fmt.Errorf("project root path is empty")
	}

	info, err := os.Stat(rootPath)
	if err != nil {
		return nil, fmt.Errorf("project root path is not accessible: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("project root path is not a directory: %s", rootPath)
	}

	var baseDir string
	switch strings.ToLower(strings.TrimSpace(client)) {
	case "claude":
		baseDir = filepath.Join(".claude", "skills", "codetextor")
	case "", "agents", "ide", "codex", "cursor", "vscode":
		baseDir = filepath.Join(".agents", "skills", "codetextor")
	default:
		return nil, fmt.Errorf("unsupported skill target client: %s", client)
	}

	serverRef := "codetextor-" + sanitizePluginSlug(project.ID)
	skillContent := buildSkillMarkdown(project, serverRef)

	skillDir := filepath.Join(rootPath, baseDir)
	skillFile := filepath.Join(skillDir, "SKILL.md")
	if err := ensureSafeWorkspaceTarget(rootPath, skillFile); err != nil {
		return nil, fmt.Errorf("unsafe skill target path: %w", err)
	}
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		return nil, fmt.Errorf("failed to create skill directory: %w", err)
	}
	if err := writeFileAtomic(skillFile, []byte(skillContent), 0o644); err != nil {
		return nil, fmt.Errorf("failed to write SKILL.md: %w", err)
	}

	relDir := filepath.ToSlash(baseDir)
	relFile := filepath.ToSlash(filepath.Join(baseDir, "SKILL.md"))

	return &models.AntigravityPluginInstallResult{
		PluginName:      "codetextor",
		PluginDir:       skillDir,
		RelativePath:    relDir,
		ServerURL:       "",
		IsLocal:         false,
		TemplateVersion: PluginTemplateVersion,
		Files:           []string{relFile},
	}, nil
}

// GetAntigravityPluginStatus inspects the project root for an installed Antigravity plugin
// and compares its recorded template version against PluginTemplateVersion.
func (m *Manager) GetAntigravityPluginStatus(project *models.Project) (*models.PluginInstallStatus, error) {
	if project == nil {
		return nil, fmt.Errorf("project cannot be nil")
	}
	slug := sanitizePluginSlug(project.ID)
	pluginName := "codetextor-" + slug
	relativePath := filepath.ToSlash(filepath.Join(".agents", "plugins", pluginName))
	status := &models.PluginInstallStatus{
		LatestVersion: PluginTemplateVersion,
		RelativePath:  relativePath,
	}

	rootPath := strings.TrimSpace(project.Config.RootPath)
	if rootPath == "" {
		return status, nil
	}
	pluginDir := filepath.Join(rootPath, ".agents", "plugins", pluginName)
	if _, err := os.Stat(filepath.Join(pluginDir, "plugin.json")); err != nil {
		return status, nil
	}

	status.Installed = true
	metaRaw, err := os.ReadFile(filepath.Join(pluginDir, pluginMetaFileName))
	if err == nil {
		var meta pluginMetadata
		if json.Unmarshal(metaRaw, &meta) == nil && strings.TrimSpace(meta.TemplateVersion) != "" {
			status.InstalledVersion = strings.TrimSpace(meta.TemplateVersion)
		}
	}
	status.UpdateAvailable = status.InstalledVersion != PluginTemplateVersion
	return status, nil
}

// GetWorkspaceSkillStatus inspects the project root for a standalone SKILL.md
// and compares its embedded version comment against PluginTemplateVersion.
func (m *Manager) GetWorkspaceSkillStatus(project *models.Project, client string) (*models.PluginInstallStatus, error) {
	if project == nil {
		return nil, fmt.Errorf("project cannot be nil")
	}
	var baseDir string
	switch strings.ToLower(strings.TrimSpace(client)) {
	case "claude":
		baseDir = filepath.Join(".claude", "skills", "codetextor")
	case "", "agents", "ide", "codex", "cursor", "vscode":
		baseDir = filepath.Join(".agents", "skills", "codetextor")
	default:
		return nil, fmt.Errorf("unsupported skill target client: %s", client)
	}

	relFile := filepath.ToSlash(filepath.Join(baseDir, "SKILL.md"))
	status := &models.PluginInstallStatus{
		LatestVersion: PluginTemplateVersion,
		RelativePath:  relFile,
	}

	rootPath := strings.TrimSpace(project.Config.RootPath)
	if rootPath == "" {
		return status, nil
	}
	raw, err := os.ReadFile(filepath.Join(rootPath, baseDir, "SKILL.md"))
	if err != nil {
		return status, nil
	}

	status.Installed = true
	if match := skillVersionRe.FindStringSubmatch(string(raw)); len(match) == 2 {
		status.InstalledVersion = strings.TrimSpace(match[1])
	}
	status.UpdateAvailable = status.InstalledVersion != PluginTemplateVersion
	return status, nil
}

func buildAntigravityRuleMarkdown(project *models.Project, pluginName string) string {
	return fmt.Sprintf(`# CodeTextor MCP Guardrails (%s)

- **Mandatory tool priority:** On %s, always use the %s_mcp tools before generic shell commands or full-file reads.
  - Filesystem listing (`+"`ls`"+`, `+"`find`"+`) -> `+"`listFiles`"+`
  - Text/regex search (`+"`grep`"+`, `+"`rg`"+`) -> `+"`grepSearch`"+`; conceptual search -> `+"`semanticSearchFiles`"+` / `+"`search`"+`
  - Reading source files > 50 lines -> `+"`outline`"+` first, then `+"`nodeSource`"+`
- **Impact analysis is required:** Before renaming, deleting, or changing the signature of a shared symbol, run `+"`findReferences`"+` (and `+"`getCallGraph`"+` when callers/callees matter).
- **Load the `+"`codetextor`"+` skill** for the complete tool reference, exact parameter names, fuzzy ID syntax, and step-by-step playbooks.
`, project.Name, project.Name, pluginName)
}

func buildAntigravitySkillMarkdown(project *models.Project, pluginName string) string {
	return buildSkillMarkdown(project, pluginName+"_mcp")
}

func buildSkillMarkdown(project *models.Project, serverRef string) string {
	return fmt.Sprintf(`---
name: codetextor
description: Mandatory primary workflow for exploring, searching, reading symbols, tracing call graphs, analyzing refactoring impact, and auditing code quality in %s using the CodeTextor MCP server (%s). Activate BEFORE calling read_file on large source files, running grep/ls/find commands, tracing bugs, or modifying shared code.
---

# CodeTextor MCP Playbook (%s)

You have a local semantic + AST index bound to **%s** (`+"`%s`"+`) exposed through **%s**.
**Treat CodeTextor MCP as your default lens on this codebase.** Do not fall back to brute-force file reads or shell searches when an indexed tool answers the question faster, cheaper, and more accurately.

> **Path rule:** Always pass **project-root-relative** paths (e.g., `+"`backend/pkg/mcp/manager.go`"+`), never absolute paths. No project ID argument is needed.

---

## Mandatory Substitution Rules (Stop & Use CodeTextor First)

| If you are about to... | **STOP — call this instead** |
| :--- | :--- |
| Run `+"`ls`"+`, `+"`find`"+`, or `+"`dir`"+` to inspect folders | `+"`listFiles`"+` (compact table: size, lines, symbol count) |
| Run `+"`grep`"+`, `+"`rg`"+`, or `+"`Select-String`"+` for exact text/regex | `+"`grepSearch`"+` (fast, OS-agnostic tabular output) |
| Guess which file implements a concept or feature | `+"`semanticSearchFiles`"+` (ranked files + key node IDs) |
| Search by natural-language intent across code chunks | `+"`search`"+` (semantic snippet retrieval) |
| Call `+"`read_file`"+` on a source file > 50 lines | `+"`outline`"+` first, then `+"`nodeSource`"+` on exact symbols |
| Edit/rename/delete a function, type, or method | `+"`findReferences`"+` (+ `+"`getCallGraph`"+` / `+"`findImplementations`"+`) |
| Check recent work before debugging a regression | `+"`getRecentChanges`"+` |
| Survey codebase size, coupling, or technical debt | `+"`getProjectAnalytics`"+`, `+"`getPackageGraph`"+`, `+"`findTodos`"+` |

---

## Complete Tool Reference (Exact Parameters)

| Tool | Parameters | Purpose |
| :--- | :--- | :--- |
| `+"`getProjectDetails`"+` | `+"`{}`"+` | **Call first** in any new task. Returns root path, languages, entry points, and index stats. |
| `+"`listFiles`"+` | `+"`path?`"+`, `+"`depth?`"+`, `+"`extension?`"+` | Browse directory layout with size, line counts, and symbol density. |
| `+"`semanticSearchFiles`"+` | `+"`query`"+` (req), `+"`k?`"+` | Rank the most relevant **files** for a concept (e.g., `+"`\"auth token refresh\"`"+`). |
| `+"`search`"+` | `+"`query`"+` (req), `+"`k?`"+` | Find relevant **code chunks** by natural-language intent. |
| `+"`grepSearch`"+` | `+"`query`"+` (req), `+"`path?`"+`, `+"`isRegex?`"+`, `+"`limit?`"+` | Literal or regex search returning `+"`[File, Line, Content]`"+`. |
| `+"`outline`"+` | `+"`path`"+` (req), `+"`depth?`"+` | Map classes, structs, functions, and line ranges without loading file bodies. |
| `+"`nodeSource`"+` | `+"`id`"+` (req, string[]), `+"`collapseBody?`"+` | Fetch exact source for one or more node IDs or **fuzzy IDs** (see below). |
| `+"`findReferences`"+` | `+"`symbolName?`"+`, `+"`path?`"+`, `+"`nodeID?`"+` | Find all call sites/usages across the project. Mandatory before refactoring. |
| `+"`findImplementations`"+` | `+"`nodeId`"+` (req) | Find classes/structs/interfaces implementing a target. *(Note camelCase `+"`nodeId`"+`!)* |
| `+"`getCallGraph`"+` | `+"`symbolName?`"+`, `+"`path?`"+`, `+"`nodeID?`"+`, `+"`direction?`"+`, `+"`depth?`"+` | Trace callers/callees tree for architecture mapping and bug triage. |
| `+"`getPackageGraph`"+` | `+"`depth?`"+` | High-level dependency graph between packages and external modules. |
| `+"`getRecentChanges`"+` | `+"`limit?`"+` | Recently indexed files and working-copy VCS changes. |
| `+"`findTodos`"+` | `+"`category?`"+` | Structured map of `+"`TODO`"+`, `+"`FIXME`"+`, `+"`HACK`"+`, and `+"`NOTE`"+` comments. |
| `+"`getProjectAnalytics`"+` | `+"`section?`"+`, `+"`scope?`"+`, `+"`prefix?`"+`, `+"`sortBy?`"+`, `+"`limit?`"+`, `+"`offset?`"+` | Compact metrics. Sections: `+"`overview`"+`, `+"`directories`"+`, `+"`topSymbols`"+`, `+"`topFiles`"+`, `+"`fanOut`"+`, `+"`dependencies`"+`. |

### Fuzzy ID Syntax for `+"`nodeSource`"+`
You do not always need an exact ID from `+"`search`"+` — pass an array of fuzzy IDs:
- By symbol name: `+"`[\"backend/pkg/mcp/manager.go|buildServerInstructions\"]`"+`
- By line range: `+"`[\"frontend/src/views/MCPView.vue|L1-40\"]`"+`
- Batch multiple symbols in one call instead of making sequential reads.

---

## Step-by-Step Playbooks

### 1. Onboarding / Feature Exploration
1. Call `+"`getProjectDetails`"+` once to verify stack, entry points, and `+"`lastIndexedAt`"+`.
2. Call `+"`semanticSearchFiles`"+` with a short concept query (and `+"`listFiles`"+` if you need folder layout).
3. Call `+"`outline`"+` on the top 1–3 relevant files.
4. Batch `+"`nodeSource`"+` calls on **only** the symbols needed to answer the task.

### 2. Bug Triage & Regression Tracing
1. Call `+"`getRecentChanges`"+` to see what changed in the working copy or recent indexing.
2. Locate the failing symbol with `+"`grepSearch`"+` (exact error text/symbol) or `+"`search`"+` (symptom).
3. Call `+"`getCallGraph`"+` (`+"`depth: 2`"+`) to trace upstream callers and downstream callees.
4. Fetch only the involved function bodies with `+"`nodeSource`"+`.

### 3. Safe Refactoring (Impact Analysis)
1. Locate the symbol via `+"`outline`"+` or `+"`grepSearch`"+`.
2. Call `+"`findReferences`"+` — do **not** edit until you inspect every call site.
3. For interfaces or public contracts, also call `+"`findImplementations`"+` (using exact `+"`nodeId`"+`) and `+"`getCallGraph`"+`.
4. After applying edits, run `+"`grepSearch`"+` to verify no stale references or orphaned strings remain.

### 4. Architecture & Code Quality Audit
1. Call `+"`getProjectAnalytics`"+` with `+"`section: \"overview\"`"+` (then `+"`topFiles`"+` or `+"`fanOut`"+` for hotspots).
2. Call `+"`getPackageGraph`"+` to spot tight coupling or unexpected cross-layer dependencies.
3. Call `+"`findTodos`"+` to surface `+"`TODO`"+`/`+"`FIXME`"+`/`+"`HACK`"+` debt.

---

## Handling Unindexed / Brand-New Files (Fallback Rule)
- CodeTextor MCP is read-only and serves the local index.
- If a file you **just created or heavily edited** is missing or stale in `+"`outline`"+`/`+"`nodeSource`"+`, use targeted `+"`read_file`"+` **only for that specific file** — then return to CodeTextor MCP for the rest of the codebase.
- Never silently abandon CodeTextor for an entire task because one query returned empty; retry with `+"`grepSearch`"+` or a broader `+"`semanticSearchFiles`"+` query first.

<!-- codetextor-skill-version: %s -->
`, project.Name, serverRef, project.Name, project.Name, project.ID, serverRef, PluginTemplateVersion)
}
