package store

import (
	"CodeTextor/backend/pkg/models"
	"path/filepath"
	"testing"
)

func TestProjectMetadataDeduplicatesExcludePatternsAndProgressPreservesConfig(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("CODETEXTOR_APP_DATA", tmpDir)

	vs, err := NewVectorStore("testproj", "testproj")
	if err != nil {
		t.Fatalf("NewVectorStore failed: %v", err)
	}
	defer vs.Close()

	dbPath := filepath.Join(tmpDir, "indexes", "project-testproj.db")

	proj := models.NewProject("testproj", "Test Project", "")
	proj.Config.RootPath = tmpDir
	proj.Config.ExcludePatterns = []string{
		"node_modules", ".git", "node_modules", "build/bin", "build/bin", "  ", ".git",
	}

	if err := vs.SaveProjectMetadata(proj); err != nil {
		t.Fatalf("SaveProjectMetadata failed: %v", err)
	}

	loaded, err := LoadProjectMetadata(dbPath)
	if err != nil {
		t.Fatalf("LoadProjectMetadata failed: %v", err)
	}

	want := []string{"node_modules", ".git", "build/bin"}
	if len(loaded.Config.ExcludePatterns) != len(want) {
		t.Fatalf("expected %d deduplicated patterns, got %d: %v", len(want), len(loaded.Config.ExcludePatterns), loaded.Config.ExcludePatterns)
	}
	for i := range want {
		if loaded.Config.ExcludePatterns[i] != want[i] {
			t.Errorf("pattern[%d] = %q, want %q", i, loaded.Config.ExcludePatterns[i], want[i])
		}
	}

	// UpdateProjectProgress must update counters WITHOUT modifying config_json
	if err := vs.UpdateProjectProgress("testproj", 120, 45); err != nil {
		t.Fatalf("UpdateProjectProgress failed: %v", err)
	}

	afterProgress, err := LoadProjectMetadata(dbPath)
	if err != nil {
		t.Fatalf("LoadProjectMetadata after progress failed: %v", err)
	}
	if afterProgress.ExpectedFiles != 120 || afterProgress.ProcessedFiles != 45 {
		t.Fatalf("expected progress 45/120, got %d/%d", afterProgress.ProcessedFiles, afterProgress.ExpectedFiles)
	}
	if len(afterProgress.Config.ExcludePatterns) != len(want) {
		t.Fatalf("UpdateProjectProgress altered ExcludePatterns: %v", afterProgress.Config.ExcludePatterns)
	}
}
