package store

import (
	"CodeTextor/backend/pkg/models"
	"testing"
)

func TestVectorCacheSearchAndInvalidation(t *testing.T) {
	t.Setenv("CODETEXTOR_APP_DATA", t.TempDir())

	vs, err := NewVectorStore("vcache-test", "vcache-test")
	if err != nil {
		t.Fatal(err)
	}
	defer vs.Close()

	insert := func(path, id string, vec []float32) {
		t.Helper()
		_, err := vs.InsertFileTasksInTransaction(
			&models.File{ID: path, Path: path, Hash: id, LastModified: 1, SizeBytes: 10, ChunkCount: 1},
			[]*models.Chunk{{
				ID:               id,
				FilePath:         path,
				Content:          "content-" + id,
				Embedding:        vec,
				EmbeddingModelID: "m1",
			}},
			nil, nil, nil,
		)
		if err != nil {
			t.Fatal(err)
		}
	}

	insert("a.go", "c1", []float32{1, 0, 0, 0})
	insert("b.go", "c2", []float32{0, 1, 0, 0})

	res, err := vs.SearchSimilarChunks([]float32{1, 0, 0, 0}, "m1", 2)
	if err != nil || len(res) != 2 || res[0].ID != "c1" {
		t.Fatalf("unexpected initial search results: %v (err=%v)", res, err)
	}

	// Delete a.go -> cache must invalidate and return only c2
	if _, err := vs.RemoveFileAndArtifacts("a.go"); err != nil {
		t.Fatal(err)
	}
	res, err = vs.SearchSimilarChunks([]float32{1, 0, 0, 0}, "m1", 2)
	if err != nil || len(res) != 1 || res[0].ID != "c2" {
		t.Fatalf("expected cache invalidation after delete, got %v (err=%v)", res, err)
	}

	// Reset -> cache must invalidate and return empty
	if err := vs.ResetProjectData(); err != nil {
		t.Fatal(err)
	}
	res, err = vs.SearchSimilarChunks([]float32{1, 0, 0, 0}, "m1", 2)
	if err != nil || len(res) != 0 {
		t.Fatalf("expected empty results after reset, got %v (err=%v)", res, err)
	}
}
