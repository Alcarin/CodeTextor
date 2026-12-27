package embedding

import (
	"os"
	"path/filepath"
	"testing"

	"CodeTextor/backend/pkg/models"
	"CodeTextor/backend/pkg/utils"
)

func TestIsPathWithinDir(t *testing.T) {
	base := t.TempDir()
	childDir := filepath.Join(base, "my-model")
	childFile := filepath.Join(childDir, "model.onnx")
	outside := t.TempDir()

	if !isPathWithinDir(base, childDir) {
		t.Fatalf("expected %s to be within %s", childDir, base)
	}
	if !isPathWithinDir(base, childFile) {
		t.Fatalf("expected %s to be within %s", childFile, base)
	}
	if isPathWithinDir(base, base) {
		t.Fatalf("expected base dir itself not to be treated as removable child")
	}
	if isPathWithinDir(base, outside) {
		t.Fatalf("expected %s not to be within %s", outside, base)
	}
}

func TestRemoveLocalArtifacts_DoesNotDeleteExternalPaths(t *testing.T) {
	externalDir := t.TempDir()
	externalFile := filepath.Join(externalDir, "custom.gguf")
	if err := os.WriteFile(externalFile, []byte("weights"), 0644); err != nil {
		t.Fatalf("failed to create external file: %v", err)
	}

	modelsDir, err := utils.GetModelsDir()
	if err != nil {
		t.Fatalf("failed to get models dir: %v", err)
	}
	managedID := "test-remove-artifacts-unit"
	managedDir := filepath.Join(modelsDir, managedID)
	t.Cleanup(func() { _ = os.RemoveAll(managedDir) })

	if err := os.MkdirAll(managedDir, 0755); err != nil {
		t.Fatalf("failed to create managed dir: %v", err)
	}
	managedFile := filepath.Join(managedDir, "model.onnx")
	if err := os.WriteFile(managedFile, []byte("onnx"), 0644); err != nil {
		t.Fatalf("failed to create managed file: %v", err)
	}

	meta := &models.EmbeddingModelInfo{
		ID:        managedID,
		Backend:   "onnx",
		LocalPath: externalFile,
	}
	if err := RemoveLocalArtifacts(meta); err != nil {
		t.Fatalf("RemoveLocalArtifacts returned error: %v", err)
	}

	if _, err := os.Stat(managedDir); !os.IsNotExist(err) {
		t.Fatalf("expected managed directory %s to be removed", managedDir)
	}
	if _, err := os.Stat(externalFile); err != nil {
		t.Fatalf("expected external file %s to remain untouched, got err: %v", externalFile, err)
	}
}
