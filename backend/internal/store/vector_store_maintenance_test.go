package store

import (
	"CodeTextor/backend/pkg/models"
	"fmt"
	"strings"
	"testing"
)

func TestShouldCompact(t *testing.T) {
	const mb = int64(1024 * 1024)
	cases := []struct {
		name  string
		free  int64
		total int64
		want  bool
	}{
		{"empty", 0, 0, false},
		{"no free pages", 0, 20 * mb, false},
		{"small free below ratio min", 1 * mb, 2 * mb, false},
		{"at ratio min and 25pct", 2 * mb, 8 * mb, true},
		{"above ratio min but below 25pct", 3 * mb, 20 * mb, false},
		{"above absolute min regardless of ratio", 10 * mb, 200 * mb, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := shouldCompact(tc.free, tc.total); got != tc.want {
				t.Fatalf("shouldCompact(%d, %d) = %v, want %v", tc.free, tc.total, got, tc.want)
			}
		})
	}
}

func TestResetProjectDataCompactsDatabase(t *testing.T) {
	t.Setenv("CODETEXTOR_APP_DATA", t.TempDir())

	vs, err := NewVectorStore("compact-test", "compact-test")
	if err != nil {
		t.Fatal(err)
	}
	defer vs.Close()

	// Insert enough data so VACUUM meaningfully reduces page_count.
	largeContent := strings.Repeat("abcdefghij", 200) // ~2 KB
	vec := make([]float32, 256)
	for i := 0; i < 40; i++ {
		path := fmt.Sprintf("pkg/file_%d.go", i)
		id := fmt.Sprintf("chunk_%d", i)
		_, err := vs.InsertFileTasksInTransaction(
			&models.File{ID: path, Path: path, Hash: id, LastModified: 1, SizeBytes: int64(len(largeContent)), ChunkCount: 1},
			[]*models.Chunk{{
				ID:               id,
				FilePath:         path,
				Content:          largeContent,
				Embedding:        vec,
				EmbeddingModelID: "m1",
			}},
			nil, nil, nil,
		)
		if err != nil {
			t.Fatal(err)
		}
	}

	_, totalBefore, err := vs.freelistStats()
	if err != nil {
		t.Fatal(err)
	}

	if err := vs.ResetProjectData(); err != nil {
		t.Fatal(err)
	}

	freeAfter, totalAfter, err := vs.freelistStats()
	if err != nil {
		t.Fatal(err)
	}

	if freeAfter != 0 {
		t.Fatalf("expected freelist to be 0 after ResetProjectData, got %d bytes", freeAfter)
	}
	if totalAfter >= totalBefore {
		t.Fatalf("expected database size to shrink after ResetProjectData: before=%d, after=%d", totalBefore, totalAfter)
	}
}
