/*
  File: project_config_installer.go
  Purpose: Non-destructive per-project MCP configuration merger for supported IDEs/CLIs.
  Author: CodeTextor project
*/

package mcp

import (
	"CodeTextor/backend/pkg/models"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// InstallProjectMCPConfig safely merges the project's CodeTextor HTTP MCP endpoint
// into the client's workspace configuration file without overwriting existing entries.
// Supported clients: "claude", "gemini", "cursor", "vscode", "codex".
func (m *Manager) InstallProjectMCPConfig(project *models.Project, client string) (*models.AntigravityPluginInstallResult, error) {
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
	serverName := "codetextor-" + sanitizePluginSlug(project.ID)

	var relPath string
	switch strings.ToLower(strings.TrimSpace(client)) {
	case "claude":
		relPath = ".mcp.json"
		target := filepath.Join(rootPath, relPath)
		if err = ensureSafeWorkspaceTarget(rootPath, target); err == nil {
			err = mergeJSONServerConfig(target, "mcpServers", serverName, map[string]any{
				"type": "http",
				"url":  serverURL,
			})
		}
	case "gemini":
		relPath = filepath.ToSlash(filepath.Join(".gemini", "settings.json"))
		target := filepath.Join(rootPath, ".gemini", "settings.json")
		if err = ensureSafeWorkspaceTarget(rootPath, target); err == nil {
			err = mergeJSONServerConfig(target, "mcpServers", serverName, map[string]any{
				"httpUrl": serverURL,
			})
		}
	case "cursor":
		relPath = filepath.ToSlash(filepath.Join(".cursor", "mcp.json"))
		target := filepath.Join(rootPath, ".cursor", "mcp.json")
		if err = ensureSafeWorkspaceTarget(rootPath, target); err == nil {
			err = mergeJSONServerConfig(target, "mcpServers", serverName, map[string]any{
				"url": serverURL,
			})
		}
	case "vscode":
		relPath = filepath.ToSlash(filepath.Join(".vscode", "mcp.json"))
		target := filepath.Join(rootPath, ".vscode", "mcp.json")
		if err = ensureSafeWorkspaceTarget(rootPath, target); err == nil {
			err = mergeJSONServerConfig(target, "servers", serverName, map[string]any{
				"url": serverURL,
			})
		}
	case "codex":
		relPath = filepath.ToSlash(filepath.Join(".codex", "config.toml"))
		target := filepath.Join(rootPath, ".codex", "config.toml")
		if err = ensureSafeWorkspaceTarget(rootPath, target); err == nil {
			err = upsertCodexTOMLServer(target, serverName, serverURL)
		}
	default:
		return nil, fmt.Errorf("unsupported MCP target client: %s", client)
	}
	if err != nil {
		return nil, err
	}

	fullPath := filepath.Join(rootPath, filepath.FromSlash(relPath))
	return &models.AntigravityPluginInstallResult{
		PluginName:   serverName,
		PluginDir:    filepath.Dir(fullPath),
		RelativePath: relPath,
		ServerURL:    serverURL,
		IsLocal:      IsLocalHost(host),
		Files:        []string{relPath},
	}, nil
}

func mergeJSONServerConfig(filePath, rootKey, serverName string, entry map[string]any) error {
	doc := make(map[string]any)
	raw, err := os.ReadFile(filePath)
	if err == nil && len(strings.TrimSpace(string(raw))) > 0 {
		if err := json.Unmarshal(raw, &doc); err != nil {
			return fmt.Errorf("existing file %s is not valid JSON; refusing to overwrite: %w", filepath.Base(filePath), err)
		}
	} else if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to read %s: %w", filePath, err)
	}

	servers := make(map[string]any)
	if existing, ok := doc[rootKey]; ok {
		existingMap, ok := existing.(map[string]any)
		if !ok {
			return fmt.Errorf("existing key %q in %s is not an object; refusing to overwrite", rootKey, filepath.Base(filePath))
		}
		servers = existingMap
	}
	servers[serverName] = entry
	doc[rootKey] = servers

	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to serialize JSON for %s: %w", filePath, err)
	}
	out = append(out, '\n')

	if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
		return fmt.Errorf("failed to create directory for %s: %w", filePath, err)
	}
	if err := writeFileAtomic(filePath, out, 0o644); err != nil {
		return fmt.Errorf("failed to write %s: %w", filePath, err)
	}
	return nil
}

func upsertCodexTOMLServer(filePath, serverName, serverURL string) error {
	header := fmt.Sprintf("[mcp_servers.%s]", serverName)
	section := fmt.Sprintf("%s\nurl = %q\n", header, serverURL)

	raw, err := os.ReadFile(filePath)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to read %s: %w", filePath, err)
	}

	var updated string
	if len(raw) == 0 {
		updated = section
	} else {
		content := strings.ReplaceAll(string(raw), "\r\n", "\n")
		lines := strings.Split(content, "\n")
		startIdx := -1
		endIdx := len(lines)
		for i, line := range lines {
			trimmed := strings.TrimSpace(line)
			if startIdx == -1 {
				if trimmed == header {
					startIdx = i
				}
				continue
			}
			if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
				endIdx = i
				break
			}
		}

		if startIdx >= 0 {
			before := strings.Join(lines[:startIdx], "\n")
			after := strings.Join(lines[endIdx:], "\n")
			var parts []string
			if strings.TrimSpace(before) != "" {
				parts = append(parts, strings.TrimRight(before, "\n"))
			}
			parts = append(parts, strings.TrimRight(section, "\n"))
			if strings.TrimSpace(after) != "" {
				parts = append(parts, strings.TrimLeft(after, "\n"))
			}
			updated = strings.Join(parts, "\n\n") + "\n"
		} else {
			updated = strings.TrimRight(content, "\n") + "\n\n" + section
		}
	}

	if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
		return fmt.Errorf("failed to create directory for %s: %w", filePath, err)
	}
	if err := writeFileAtomic(filePath, []byte(updated), 0o644); err != nil {
		return fmt.Errorf("failed to write %s: %w", filePath, err)
	}
	return nil
}
