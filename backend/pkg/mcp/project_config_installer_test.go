package mcp

import (
	"CodeTextor/backend/pkg/models"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallProjectMCPConfigPreservesExistingJSON(t *testing.T) {
	root := t.TempDir()
	existing := `{
  "theme": "dark",
  "mcpServers": {
    "other-server": { "url": "https://other.example/mcp" }
  }
}`
	if err := os.WriteFile(filepath.Join(root, ".mcp.json"), []byte(existing), 0o644); err != nil {
		t.Fatal(err)
	}

	mgr := &Manager{
		config: models.MCPServerConfig{
			Host:     "127.0.0.1",
			Port:     3031,
			Protocol: models.MCPProtocolHTTP,
		},
	}
	project := &models.Project{
		ID:     "demo",
		Name:   "Demo",
		Config: models.ProjectConfig{RootPath: root},
	}

	res, err := mgr.InstallProjectMCPConfig(project, "claude")
	if err != nil {
		t.Fatalf("InstallProjectMCPConfig(claude) failed: %v", err)
	}
	if !res.IsLocal || res.RelativePath != ".mcp.json" {
		t.Fatalf("unexpected result: %+v", res)
	}

	raw, err := os.ReadFile(filepath.Join(root, ".mcp.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if doc["theme"] != "dark" {
		t.Fatalf("lost unrelated key 'theme': %+v", doc)
	}
	servers := doc["mcpServers"].(map[string]any)
	if _, ok := servers["other-server"]; !ok {
		t.Fatalf("lost existing mcpServers entry: %+v", servers)
	}
	entry := servers["codetextor-demo"].(map[string]any)
	if entry["type"] != "http" || entry["url"] != "http://127.0.0.1:3031/mcp/demo" {
		t.Fatalf("unexpected entry: %+v", entry)
	}
}

func TestInstallProjectMCPConfigClientFormats(t *testing.T) {
	root := t.TempDir()
	mgr := &Manager{
		config: models.MCPServerConfig{
			Host:     "localhost",
			Port:     3030,
			Protocol: models.MCPProtocolHTTP,
		},
	}
	project := &models.Project{
		ID:     "app",
		Name:   "App",
		Config: models.ProjectConfig{RootPath: root},
	}

	// Gemini CLI -> .gemini/settings.json with httpUrl
	if _, err := mgr.InstallProjectMCPConfig(project, "gemini"); err != nil {
		t.Fatal(err)
	}
	geminiRaw, _ := os.ReadFile(filepath.Join(root, ".gemini", "settings.json"))
	if !strings.Contains(string(geminiRaw), `"httpUrl": "http://localhost:3030/mcp/app"`) {
		t.Fatalf("unexpected gemini settings: %s", string(geminiRaw))
	}

	// VS Code -> .vscode/mcp.json with servers key
	if _, err := mgr.InstallProjectMCPConfig(project, "vscode"); err != nil {
		t.Fatal(err)
	}
	vscodeRaw, _ := os.ReadFile(filepath.Join(root, ".vscode", "mcp.json"))
	if !strings.Contains(string(vscodeRaw), `"servers"`) {
		t.Fatalf("unexpected vscode config: %s", string(vscodeRaw))
	}

	// Cursor -> .cursor/mcp.json with mcpServers key
	if _, err := mgr.InstallProjectMCPConfig(project, "cursor"); err != nil {
		t.Fatal(err)
	}
	cursorRaw, _ := os.ReadFile(filepath.Join(root, ".cursor", "mcp.json"))
	if !strings.Contains(string(cursorRaw), `"mcpServers"`) {
		t.Fatalf("unexpected cursor config: %s", string(cursorRaw))
	}
}

func TestInstallProjectMCPConfigCodexTOMLMerge(t *testing.T) {
	root := t.TempDir()
	codexDir := filepath.Join(root, ".codex")
	if err := os.MkdirAll(codexDir, 0o755); err != nil {
		t.Fatal(err)
	}
	initial := `model = "gpt-5"

[mcp_servers.other]
url = "https://other.example/mcp"

[mcp_servers.codetextor-app]
url = "http://localhost:9999/mcp/app"

[profiles.default]
approval_policy = "on-request"
`
	if err := os.WriteFile(filepath.Join(codexDir, "config.toml"), []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	mgr := &Manager{
		config: models.MCPServerConfig{
			Host:     "127.0.0.1",
			Port:     3031,
			Protocol: models.MCPProtocolHTTP,
		},
	}
	project := &models.Project{
		ID:     "app",
		Name:   "App",
		Config: models.ProjectConfig{RootPath: root},
	}

	if _, err := mgr.InstallProjectMCPConfig(project, "codex"); err != nil {
		t.Fatal(err)
	}

	raw, _ := os.ReadFile(filepath.Join(codexDir, "config.toml"))
	text := string(raw)
	if !strings.Contains(text, `model = "gpt-5"`) ||
		!strings.Contains(text, `[mcp_servers.other]`) ||
		!strings.Contains(text, `[profiles.default]`) {
		t.Fatalf("lost existing TOML sections:\n%s", text)
	}
	if strings.Contains(text, "9999") {
		t.Fatalf("expected old codetextor-app URL to be replaced:\n%s", text)
	}
	if !strings.Contains(text, `url = "http://127.0.0.1:3031/mcp/app"`) {
		t.Fatalf("missing updated codetextor-app URL:\n%s", text)
	}
}

func TestInstallProjectMCPConfigRefusesInvalidJSON(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".mcp.json"), []byte("{not valid json"), 0o644); err != nil {
		t.Fatal(err)
	}
	mgr := &Manager{config: models.MCPServerConfig{Host: "localhost", Port: 3030, Protocol: models.MCPProtocolHTTP}}
	project := &models.Project{ID: "app", Config: models.ProjectConfig{RootPath: root}}
	if _, err := mgr.InstallProjectMCPConfig(project, "claude"); err == nil {
		t.Fatalf("expected error on invalid existing JSON")
	}
}
