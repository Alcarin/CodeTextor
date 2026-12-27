package services

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestIsProjectDBFile(t *testing.T) {
	cases := []struct {
		path string
		want bool
	}{
		{"codetextor.db", true},
		{"/tmp/indexes/my-project.DB", true},
		{"codetextor.db-wal", false},
		{"codetextor.db-shm", false},
		{"codetextor.db-journal", false},
		{"notes.txt", false},
	}
	for _, tc := range cases {
		if got := isProjectDBFile(tc.path); got != tc.want {
			t.Errorf("isProjectDBFile(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}
}

func TestWatchIndexesDir(t *testing.T) {
	dir := t.TempDir()
	var count atomic.Int32
	stopCh, err := watchIndexesDir(dir, 50*time.Millisecond, func() {
		count.Add(1)
	})
	if err != nil {
		t.Fatalf("watchIndexesDir failed: %v", err)
	}
	defer close(stopCh)

	// Sidecar files must be ignored
	if err := os.WriteFile(filepath.Join(dir, "demo.db-wal"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	time.Sleep(120 * time.Millisecond)
	if got := count.Load(); got != 0 {
		t.Fatalf("expected 0 callbacks for .db-wal, got %d", got)
	}

	// Creating a .db file should trigger one debounced callback
	dbPath := filepath.Join(dir, "demo.db")
	if err := os.WriteFile(dbPath, []byte("sqlite"), 0o644); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for count.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(25 * time.Millisecond)
	}
	if got := count.Load(); got != 1 {
		t.Fatalf("expected 1 callback after .db create, got %d", got)
	}

	// Removing a .db file should trigger another callback
	if err := os.Remove(dbPath); err != nil {
		t.Fatal(err)
	}
	deadline = time.Now().Add(2 * time.Second)
	for count.Load() < 2 && time.Now().Before(deadline) {
		time.Sleep(25 * time.Millisecond)
	}
	if got := count.Load(); got != 2 {
		t.Fatalf("expected 2 callbacks after .db remove, got %d", got)
	}
}

func TestDiffKnownProjects(t *testing.T) {
	if added, removed := diffKnownProjects(nil, map[string]string{"a": "A"}); len(added) != 0 || len(removed) != 0 {
		t.Fatalf("expected no diff on nil previous snapshot, got added=%v removed=%v", added, removed)
	}
	prev := map[string]string{"a": "Alpha", "b": "Beta"}
	curr := map[string]string{"b": "Beta", "c": "Gamma"}
	added, removed := diffKnownProjects(prev, curr)
	if len(added) != 1 || added[0] != "Gamma" {
		t.Fatalf("expected added=[Gamma], got %v", added)
	}
	if len(removed) != 1 || removed[0] != "Alpha" {
		t.Fatalf("expected removed=[Alpha], got %v", removed)
	}
}
