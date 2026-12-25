package store

import (
	"CodeTextor/backend/pkg/models"
	"fmt"
	"math"
	"strings"
	"testing"
)

func BenchmarkSearchSimilarChunks(b *testing.B) {
	tmpDir := b.TempDir()
	b.Setenv("CODETEXTOR_APP_DATA", tmpDir)

	vs, err := NewVectorStore("bench-project", "bench-project")
	if err != nil {
		b.Fatalf("NewVectorStore failed: %v", err)
	}
	defer vs.Close()

	const (
		numFiles       = 100
		chunksPerFile  = 25 // 2,500 chunks total
		dim            = 768
		modelID        = "intfloat/multilingual-e5-base"
	)

	largeBody := strings.Repeat("func exampleHandler(ctx context.Context, req *Request) error { return processPayload(ctx, req) }\n", 25) // ~2.4KB per chunk

	for f := 0; f < numFiles; f++ {
		relPath := fmt.Sprintf("pkg/module_%03d/file_%03d.go", f/10, f)
		fileRec := &models.File{
			ID:           relPath,
			Path:         relPath,
			Hash:         fmt.Sprintf("hash-%d", f),
			LastModified: 1700000000,
			SizeBytes:    int64(len(largeBody) * chunksPerFile),
			ChunkCount:   chunksPerFile,
		}
		chunks := make([]*models.Chunk, chunksPerFile)
		for c := 0; c < chunksPerFile; c++ {
			vec := make([]float32, dim)
			var norm float64
			for d := 0; d < dim; d++ {
				v := float32(math.Sin(float64((f*chunksPerFile+c+1)*(d+1)) * 0.01))
				vec[d] = v
				norm += float64(v * v)
			}
			inv := float32(1.0 / math.Sqrt(norm))
			for d := range vec {
				vec[d] *= inv
			}
			chunks[c] = &models.Chunk{
				ID:               fmt.Sprintf("chunk-%d-%d", f, c),
				FilePath:         relPath,
				Content:          largeBody,
				SourceCode:       largeBody,
				DocString:        "Documentation comment for benchmark chunk",
				Embedding:        vec,
				EmbeddingModelID: modelID,
				LineStart:        c*25 + 1,
				LineEnd:          (c + 1) * 25,
				Language:         "go",
				SymbolName:       fmt.Sprintf("Func_%d_%d", f, c),
				SymbolKind:       "function",
			}
		}
		if _, err := vs.InsertFileTasksInTransaction(fileRec, chunks, nil, nil, nil); err != nil {
			b.Fatalf("insert failed: %v", err)
		}
	}

	query := make([]float32, dim)
	for d := range query {
		query[d] = 1.0 / float32(math.Sqrt(float64(dim)))
	}

	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		res, err := vs.SearchSimilarChunks(query, modelID, 10)
		if err != nil {
			b.Fatalf("SearchSimilarChunks failed: %v", err)
		}
		if len(res) != 10 {
			b.Fatalf("expected 10 results, got %d", len(res))
		}
	}
}
