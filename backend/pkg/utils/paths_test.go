package utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGetIndexesDir_EnvOverride(t *testing.T) {
	override := filepath.Join(t.TempDir(), "custom-indexes")
	t.Setenv("CODETEXTOR_INDEXES_DIR", override)

	got, err := GetIndexesDir()
	if err != nil {
		t.Fatalf("GetIndexesDir returned error: %v", err)
	}
	if got != override {
		t.Fatalf("expected %q, got %q", override, got)
	}
	info, err := os.Stat(override)
	if err != nil {
		t.Fatalf("expected override directory to be created: %v", err)
	}
	if !info.IsDir() {
		t.Fatalf("expected %q to be a directory", override)
	}
}
