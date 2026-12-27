package services

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestReadFileContent(t *testing.T) {
	// Use a single temp directory for everything in this test
	testHome := t.TempDir()
	tempDir := testHome
	
	t.Setenv("HOME", testHome)
	t.Setenv("APPDATA", testHome)
	t.Setenv("LOCALAPPDATA", testHome)
	t.Setenv("XDG_CONFIG_HOME", testHome)
	t.Setenv("CODETEXTOR_APP_DATA", testHome)


	// Create a test file
	testFilePath := filepath.Join(tempDir, "test.txt")
	testContent := "Hello, World!\nThis is a test file.\n"
	if err := os.WriteFile(testFilePath, []byte(testContent), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Create test service
	service, err := NewProjectService(context.Background())
	if err != nil {
		t.Fatalf("Failed to create project service: %v", err)
	}
	defer service.Close()

	// Create a test project
	project, err := service.CreateProject(CreateProjectRequest{
		Name:        "Test Project",
		Description: "Test description",
		Slug:        "",
		RootPath:    tempDir,
	})
	if err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}

	// Test reading file content
	content, err := service.ReadFileContent(project.ID, "test.txt")
	if err != nil {
		t.Fatalf("Failed to read file content: %v", err)
	}

	if content != testContent {
		t.Errorf("Expected content %q, got %q", testContent, content)
	}
}

func TestReadFileContent_SecurityCheck(t *testing.T) {
	// Create temp directory for test
	tempDir := t.TempDir()

	// Use temporary HOME to avoid polluting real database
	testHome := t.TempDir()
	t.Setenv("HOME", testHome)
	t.Setenv("APPDATA", testHome)
	t.Setenv("LOCALAPPDATA", testHome)
	t.Setenv("XDG_CONFIG_HOME", testHome)
	t.Setenv("CODETEXTOR_APP_DATA", testHome)


	// Create a file outside project root
	outsideDir := t.TempDir()
	outsideFilePath := filepath.Join(outsideDir, "secret.txt")
	if err := os.WriteFile(outsideFilePath, []byte("secret data"), 0644); err != nil {
		t.Fatalf("Failed to create outside file: %v", err)
	}

	// Create test service
	service, err := NewProjectService(context.Background())
	if err != nil {
		t.Fatalf("Failed to create project service: %v", err)
	}
	defer service.Close()

	// Create a test project
	project, err := service.CreateProject(CreateProjectRequest{
		Name:        "Test Project",
		Description: "Test description",
		Slug:        "",
		RootPath:    tempDir,
	})
	if err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}

	// Try to read file outside project root using path traversal
	relativePath := filepath.Join("..", "..", filepath.Base(outsideDir), "secret.txt")
	_, err = service.ReadFileContent(project.ID, relativePath)
	if err == nil {
		t.Error("Expected error when trying to read file outside project root, got nil")
	}
}

func TestReadFileContent_NonExistentFile(t *testing.T) {
	// Create temp directory for test
	tempDir := t.TempDir()

	// Use temporary HOME to avoid polluting real database
	testHome := t.TempDir()
	t.Setenv("HOME", testHome)
	t.Setenv("APPDATA", testHome)
	t.Setenv("LOCALAPPDATA", testHome)
	t.Setenv("XDG_CONFIG_HOME", testHome)
	t.Setenv("CODETEXTOR_APP_DATA", testHome)


	// Create test service
	service, err := NewProjectService(context.Background())
	if err != nil {
		t.Fatalf("Failed to create project service: %v", err)
	}
	defer service.Close()

	// Create a test project
	project, err := service.CreateProject(CreateProjectRequest{
		Name:        "Test Project",
		Description: "Test description",
		Slug:        "",
		RootPath:    tempDir,
	})
	if err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}

	// Try to read non-existent file
	_, err = service.ReadFileContent(project.ID, "nonexistent.txt")
	if err == nil {
		t.Error("Expected error when reading non-existent file, got nil")
	}
}


func TestGetProjectStructureAndGrepSearchFunctional(t *testing.T) {
	testHome := t.TempDir()
	t.Setenv("HOME", testHome)
	t.Setenv("APPDATA", testHome)
	t.Setenv("LOCALAPPDATA", testHome)
	t.Setenv("XDG_CONFIG_HOME", testHome)
	t.Setenv("CODETEXTOR_APP_DATA", testHome)

	projRoot := t.TempDir()
	subDir := filepath.Join(projRoot, "pkg")
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projRoot, "main.go"), []byte("package main\nfunc Hello() {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(subDir, "util.go"), []byte("package pkg\nfunc HelperValue() int { return 42 }\n"), 0644); err != nil {
		t.Fatal(err)
	}

	service, err := NewProjectService(context.Background())
	if err != nil {
		t.Fatalf("NewProjectService failed: %v", err)
	}
	defer service.Close()

	project, err := service.CreateProject(CreateProjectRequest{
		Name:     "Functional Proj",
		RootPath: projRoot,
	})
	if err != nil {
		t.Fatalf("CreateProject failed: %v", err)
	}

	// Normal GetProjectStructure on root and subPath
	entries, err := service.GetProjectStructure(project.ID, "", 2)
	if err != nil {
		t.Fatalf("GetProjectStructure(root) failed: %v", err)
	}
	if len(entries) < 2 {
		t.Fatalf("expected at least 2 entries in root, got %d", len(entries))
	}

	subEntries, err := service.GetProjectStructure(project.ID, "pkg", 1)
	if err != nil {
		t.Fatalf("GetProjectStructure(pkg) failed: %v", err)
	}
	if len(subEntries) != 1 || filepath.Base(subEntries[0].RelativePath) != "util.go" {
		t.Fatalf("unexpected subEntries: %+v", subEntries)
	}

	// Traversal in GetProjectStructure is rejected
	if _, err := service.GetProjectStructure(project.ID, "..", 1); err == nil {
		t.Fatal("expected GetProjectStructure('..') to fail")
	}

	// Normal GrepSearch (literal + regex) on valid subPath
	grepRes, err := service.GrepSearch(project.ID, "HelperValue", false, "pkg", 20)
	if err != nil {
		t.Fatalf("GrepSearch(literal) failed: %v", err)
	}
	if grepRes.TotalMatches != 1 {
		t.Fatalf("TotalMatches = %d, want 1", grepRes.TotalMatches)
	}

	regexRes, err := service.GrepSearch(project.ID, `func\s+Hello`, true, "", 20)
	if err != nil {
		t.Fatalf("GrepSearch(regex) failed: %v", err)
	}
	if regexRes.TotalMatches != 1 {
		t.Fatalf("regex TotalMatches = %d, want 1", regexRes.TotalMatches)
	}

	// Traversal in GrepSearch is rejected
	if _, err := service.GrepSearch(project.ID, "Hello", false, "..", 20); err == nil {
		t.Fatal("expected GrepSearch with subPath '..' to fail")
	}
}
