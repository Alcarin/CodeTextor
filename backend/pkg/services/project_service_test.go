package services

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"CodeTextor/backend/pkg/models"
)

func setupTestService(t *testing.T) (*ProjectService, func()) {
	tempHome := t.TempDir()
	t.Setenv("HOME", tempHome)
	t.Setenv("APPDATA", tempHome)
	t.Setenv("LOCALAPPDATA", tempHome)
	t.Setenv("USERPROFILE", tempHome)
	t.Setenv("XDG_CONFIG_HOME", tempHome)
	t.Setenv("CODETEXTOR_APP_DATA", tempHome)
	t.Setenv("CODETEXTOR_INDEXES_DIR", filepath.Join(tempHome, "indexes"))

    service, err := NewProjectService(context.Background())
	if err != nil {
		t.Fatalf("failed to create project service: %v", err)
	}

	cleanup := func() {
		service.Close()
	}

	return service, cleanup
}

func createProject(t *testing.T, service *ProjectService, name string) *models.Project {
	root := t.TempDir()
	project, err := service.CreateProject(CreateProjectRequest{
		Name:        name,
		Description: "test project",
		RootPath:    root,
	})
	if err != nil {
		t.Fatalf("failed to create project: %v", err)
	}
	return project
}

func TestListProjectsEmptyReturnsEmptyArray(t *testing.T) {
	service, cleanup := setupTestService(t)
	defer cleanup()

	projects, err := service.ListProjects()
	if err != nil {
		t.Fatalf("Failed to list projects: %v", err)
	}
	if projects == nil {
		t.Fatal("Expected non-nil slice, got nil")
	}
	if len(projects) != 0 {
		t.Errorf("Expected 0 projects, got %d", len(projects))
	}

	serialized, err := json.Marshal(projects)
	if err != nil {
		t.Fatalf("Failed to marshal projects: %v", err)
	}
	if string(serialized) != "[]" {
		t.Errorf("Expected JSON [], got %s", string(serialized))
	}
}

func TestCreateAndListProjects(t *testing.T) {
	service, cleanup := setupTestService(t)
	defer cleanup()

	project1 := createProject(t, service, "Test Project 1")
	if project1.ID == "" {
		t.Error("Expected generated project ID")
	}

	createProject(t, service, "Test Project 2")

	projects, err := service.ListProjects()
	if err != nil {
		t.Fatalf("Failed to list projects: %v", err)
	}
	if len(projects) != 2 {
		t.Errorf("Expected 2 projects, got %d", len(projects))
	}

	serialized, err := json.Marshal(projects)
	if err != nil {
		t.Fatalf("Failed to marshal projects: %v", err)
	}
	var unmarshaled []*interface{}
	if err := json.Unmarshal(serialized, &unmarshaled); err != nil {
		t.Fatalf("Failed to unmarshal JSON: %v", err)
	}
	if len(unmarshaled) != 2 {
		t.Errorf("Expected 2 projects after unmarshal, got %d", len(unmarshaled))
	}
}

func TestUpdateProjectConfig(t *testing.T) {
	service, cleanup := setupTestService(t)
	defer cleanup()

	project := createProject(t, service, "Config Project")
	newConfig := project.Config
	newConfig.IncludePaths = []string{"src", "backend"}
	newConfig.ChunkSizeMin = 50

	updated, err := service.UpdateProjectConfig(project.ID, newConfig)
	if err != nil {
		t.Fatalf("Failed to update project config: %v", err)
	}
	if len(updated.Config.IncludePaths) != 2 {
		t.Errorf("Expected 2 include paths, got %d", len(updated.Config.IncludePaths))
	}
	if updated.Config.ChunkSizeMin != 50 {
		t.Errorf("ChunkSizeMin mismatch, got %d", updated.Config.ChunkSizeMin)
	}
}

func TestDeleteProject(t *testing.T) {
	service, cleanup := setupTestService(t)
	defer cleanup()

	project := createProject(t, service, "ToDelete")

	if err := service.DeleteProject(project.ID); err != nil {
		t.Fatalf("Failed to delete project: %v", err)
	}

	if _, err := service.GetProject(project.ID); err == nil {
		t.Error("Expected error when fetching deleted project")
	}

	projects, err := service.ListProjects()
	if err != nil {
		t.Fatalf("Failed to list projects: %v", err)
	}
	if len(projects) != 0 {
		t.Errorf("Expected 0 projects, got %d", len(projects))
	}
}

func TestDeleteEmbeddingModelDownload_BlockedWhenUsedByProject(t *testing.T) {
	service, cleanup := setupTestService(t)
	defer cleanup()

	modelID := "fastembed/bge-small-en-v1.5"
	if _, err := service.SaveEmbeddingModel(models.EmbeddingModelInfo{
		ID:             modelID,
		DisplayName:    "Test In Use Model",
		Backend:        "fastembed",
		Dimension:      384,
		DownloadStatus: "ready",
	}); err != nil {
		t.Fatalf("failed to save embedding model: %v", err)
	}

	project := createProject(t, service, "Active Project")
	cfg := project.Config
	cfg.EmbeddingModel = modelID
	if _, err := service.UpdateProjectConfig(project.ID, cfg); err != nil {
		t.Fatalf("failed to update project config: %v", err)
	}

	_, err := service.DeleteEmbeddingModelDownload(modelID)
	if err == nil {
		t.Fatalf("expected error deleting model used by project, got nil")
	}
	if !strings.Contains(err.Error(), "Active Project") {
		t.Fatalf("expected error to mention blocking project name, got: %v", err)
	}
}

func TestGetIndexingProgressFallbackToPersistedCounts(t *testing.T) {
	service, cleanup := setupTestService(t)
	defer cleanup()

	project := createProject(t, service, "Partial Project")
	vs, err := service.GetVectorStore(project.ID)
	if err != nil {
		t.Fatalf("failed to open vector store: %v", err)
	}
	if err := vs.UpdateProjectProgress(project.ID, 100, 52); err != nil {
		t.Fatalf("failed to persist project progress: %v", err)
	}
	service.mu.Lock()
	if cached, ok := service.projectCache[project.ID]; ok {
		cached.ExpectedFiles = 100
		cached.ProcessedFiles = 52
	}
	service.mu.Unlock()

	progress, err := service.GetIndexingProgress(project.ID)
	if err != nil {
		t.Fatalf("GetIndexingProgress failed: %v", err)
	}
	if progress.TotalFiles != 100 || progress.ProcessedFiles != 52 {
		t.Fatalf("expected 52/100 persisted progress, got %d/%d", progress.ProcessedFiles, progress.TotalFiles)
	}
	if progress.Status != models.IndexingStatusIdle {
		t.Fatalf("expected status idle for partial persisted index, got %s", progress.Status)
	}
}
