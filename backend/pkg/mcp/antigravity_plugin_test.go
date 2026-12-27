package mcp

import (
	"CodeTextor/backend/pkg/models"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsLocalHost(t *testing.T) {
	cases := []struct {
		host string
		want bool
	}{
		{"localhost", true},
		{"LOCALHOST", true},
		{"127.0.0.1", true},
		{"::1", true},
		{"[::1]", true},
		{"0.0.0.0", true},
		{"dev.local", true},
		{"", true},
		{"mcp.example.com", false},
		{"192.168.1.50", false},
		{"10.0.0.5", false},
	}

	for _, tc := range cases {
		if got := IsLocalHost(tc.host); got != tc.want {
			t.Errorf("IsLocalHost(%q) = %v, want %v", tc.host, got, tc.want)
		}
	}
}

func TestInstallAntigravityPlugin(t *testing.T) {
	root := t.TempDir()
	mgr := &Manager{
		config: models.MCPServerConfig{
			Host:     "127.0.0.1",
			Port:     3031,
			Protocol: models.MCPProtocolHTTP,
		},
	}
	project := &models.Project{
		ID:   "my_Project! 1",
		Name: "My Project",
		Config: models.ProjectConfig{
			RootPath: root,
		},
	}

	res, err := mgr.InstallAntigravityPlugin(project)
	if err != nil {
		t.Fatalf("InstallAntigravityPlugin failed: %v", err)
	}

	if res.PluginName != "codetextor-my-project-1" {
		t.Fatalf("unexpected pluginName: %q", res.PluginName)
	}
	if !res.IsLocal {
		t.Fatalf("expected IsLocal=true for 127.0.0.1")
	}
	if res.ServerURL != "http://127.0.0.1:3031/mcp/my_Project%21%201" {
		t.Fatalf("unexpected serverURL: %q", res.ServerURL)
	}
	if len(res.Files) != 6 {
		t.Fatalf("expected 6 written files (incl. logo and metadata), got %d: %v", len(res.Files), res.Files)
	}
	if res.TemplateVersion != PluginTemplateVersion {
		t.Fatalf("templateVersion = %q, want %q", res.TemplateVersion, PluginTemplateVersion)
	}

	// Validate plugin.json
	manifestData, err := os.ReadFile(filepath.Join(res.PluginDir, "plugin.json"))
	if err != nil {
		t.Fatalf("read plugin.json: %v", err)
	}
	var manifest antigravityPluginManifest
	if err := json.Unmarshal(manifestData, &manifest); err != nil {
		t.Fatalf("unmarshal plugin.json: %v", err)
	}
	if manifest.Name != res.PluginName {
		t.Fatalf("manifest.Name = %q, want %q", manifest.Name, res.PluginName)
	}
	if manifest.DisplayName != "CodeTextor (My Project)" {
		t.Fatalf("manifest.DisplayName = %q, want %q", manifest.DisplayName, "CodeTextor (My Project)")
	}
	if manifest.Version != PluginTemplateVersion {
		t.Fatalf("manifest.Version = %q, want %q", manifest.Version, PluginTemplateVersion)
	}
	if manifest.Logo != "assets/logo.png" {
		t.Fatalf("manifest.Logo = %q, want %q", manifest.Logo, "assets/logo.png")
	}
	if manifest.Author != "CodeTextor" {
		t.Fatalf("manifest.Author = %q, want %q", manifest.Author, "CodeTextor")
	}
	if len(manifest.SuggestedPrompts) != 3 {
		t.Fatalf("expected 3 suggestedPrompts, got %d", len(manifest.SuggestedPrompts))
	}
	logoInfo, err := os.Stat(filepath.Join(res.PluginDir, "assets", "logo.png"))
	if err != nil || logoInfo.Size() == 0 {
		t.Fatalf("expected non-empty assets/logo.png, err=%v", err)
	}

	// Validate mcp_config.json uses clean "mcp" server key
	mcpData, err := os.ReadFile(filepath.Join(res.PluginDir, "mcp_config.json"))
	if err != nil {
		t.Fatalf("read mcp_config.json: %v", err)
	}
	var mcpCfg antigravityMCPConfig
	if err := json.Unmarshal(mcpData, &mcpCfg); err != nil {
		t.Fatalf("unmarshal mcp_config.json: %v", err)
	}
	srv, ok := mcpCfg.MCPServers["mcp"]
	if !ok {
		t.Fatalf("expected 'mcp' key in mcpServers, got %+v", mcpCfg.MCPServers)
	}
	if srv.URL != res.ServerURL {
		t.Fatalf("server URL = %q, want %q", srv.URL, res.ServerURL)
	}

	// Validate SKILL.md contains frontmatter and namespaced tool reference
	skillData, err := os.ReadFile(filepath.Join(res.PluginDir, "skills", "codetextor", "SKILL.md"))
	if err != nil {
		t.Fatalf("read SKILL.md: %v", err)
	}
	skillText := string(skillData)
	if !strings.HasPrefix(skillText, "---\nname: codetextor\n") {
		t.Fatalf("SKILL.md missing expected frontmatter")
	}
	if !strings.Contains(skillText, res.PluginName+"_mcp") {
		t.Fatalf("SKILL.md missing namespaced server reference %s_mcp", res.PluginName)
	}
}

func TestInstallAntigravityPluginRemoteHost(t *testing.T) {
	root := t.TempDir()
	mgr := &Manager{
		config: models.MCPServerConfig{
			Host:     "mcp.company.internal",
			Port:     8080,
			Protocol: models.MCPProtocolHTTP,
		},
	}
	project := &models.Project{
		ID:   "demo",
		Name: "Demo",
		Config: models.ProjectConfig{
			RootPath: root,
		},
	}

	res, err := mgr.InstallAntigravityPlugin(project)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.IsLocal {
		t.Fatalf("expected IsLocal=false for remote host")
	}
}

func TestInstallAntigravityPluginErrors(t *testing.T) {
	mgr := &Manager{}
	if _, err := mgr.InstallAntigravityPlugin(nil); err == nil {
		t.Fatalf("expected error for nil project")
	}
	if _, err := mgr.InstallAntigravityPlugin(&models.Project{ID: "x"}); err == nil {
		t.Fatalf("expected error for empty rootPath")
	}
	if _, err := mgr.InstallAntigravityPlugin(&models.Project{
		ID:     "x",
		Config: models.ProjectConfig{RootPath: filepath.Join(t.TempDir(), "does-not-exist")},
	}); err == nil {
		t.Fatalf("expected error for non-existent rootPath")
	}
}

func TestInstallWorkspaceSkill(t *testing.T) {
	root := t.TempDir()
	mgr := &Manager{
		config: models.MCPServerConfig{
			Host:     "127.0.0.1",
			Port:     3031,
			Protocol: models.MCPProtocolHTTP,
		},
	}
	project := &models.Project{
		ID:   "demo",
		Name: "Demo",
		Config: models.ProjectConfig{
			RootPath: root,
		},
	}

	// Claude target -> .claude/skills/codetextor/SKILL.md
	claudeRes, err := mgr.InstallWorkspaceSkill(project, "claude")
	if err != nil {
		t.Fatalf("InstallWorkspaceSkill(claude) failed: %v", err)
	}
	if claudeRes.IsLocal {
		t.Fatalf("expected IsLocal=false for standalone skill")
	}
	if len(claudeRes.Files) != 1 || claudeRes.Files[0] != ".claude/skills/codetextor/SKILL.md" {
		t.Fatalf("unexpected files: %v", claudeRes.Files)
	}
	data, err := os.ReadFile(filepath.Join(root, ".claude", "skills", "codetextor", "SKILL.md"))
	if err != nil {
		t.Fatalf("read claude SKILL.md: %v", err)
	}
	if strings.Contains(string(data), "127.0.0.1") || strings.Contains(string(data), "3031") {
		t.Fatalf("standalone skill must not leak local host/port")
	}

	// Agents target -> .agents/skills/codetextor/SKILL.md
	agentsRes, err := mgr.InstallWorkspaceSkill(project, "agents")
	if err != nil {
		t.Fatalf("InstallWorkspaceSkill(agents) failed: %v", err)
	}
	if len(agentsRes.Files) != 1 || agentsRes.Files[0] != ".agents/skills/codetextor/SKILL.md" {
		t.Fatalf("unexpected files: %v", agentsRes.Files)
	}

	// Unsupported target rejected
	if _, err := mgr.InstallWorkspaceSkill(project, "../evil"); err == nil {
		t.Fatalf("expected error for unsupported client")
	}
}

func TestPluginAndSkillStatusTracking(t *testing.T) {
	root := t.TempDir()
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

	// Not installed yet
	status, err := mgr.GetAntigravityPluginStatus(project)
	if err != nil {
		t.Fatal(err)
	}
	if status.Installed || status.UpdateAvailable || status.LatestVersion != PluginTemplateVersion {
		t.Fatalf("unexpected initial plugin status: %+v", status)
	}

	// After install -> up to date
	if _, err := mgr.InstallAntigravityPlugin(project); err != nil {
		t.Fatal(err)
	}
	status, err = mgr.GetAntigravityPluginStatus(project)
	if err != nil {
		t.Fatal(err)
	}
	if !status.Installed || status.UpdateAvailable || status.InstalledVersion != PluginTemplateVersion {
		t.Fatalf("expected up-to-date plugin status, got %+v", status)
	}

	// Simulate older metadata -> update available
	metaPath := filepath.Join(root, ".agents", "plugins", "codetextor-demo", pluginMetaFileName)
	if err := os.WriteFile(metaPath, []byte(`{"templateVersion":"0.9.0"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	status, err = mgr.GetAntigravityPluginStatus(project)
	if err != nil {
		t.Fatal(err)
	}
	if !status.Installed || !status.UpdateAvailable || status.InstalledVersion != "0.9.0" {
		t.Fatalf("expected update available from 0.9.0, got %+v", status)
	}

	// Standalone skill tracking
	skillStatus, err := mgr.GetWorkspaceSkillStatus(project, "claude")
	if err != nil {
		t.Fatal(err)
	}
	if skillStatus.Installed {
		t.Fatalf("expected skill not installed yet: %+v", skillStatus)
	}
	if _, err := mgr.InstallWorkspaceSkill(project, "claude"); err != nil {
		t.Fatal(err)
	}
	skillStatus, err = mgr.GetWorkspaceSkillStatus(project, "claude")
	if err != nil {
		t.Fatal(err)
	}
	if !skillStatus.Installed || skillStatus.UpdateAvailable || skillStatus.InstalledVersion != PluginTemplateVersion {
		t.Fatalf("expected up-to-date skill status, got %+v", skillStatus)
	}
}
