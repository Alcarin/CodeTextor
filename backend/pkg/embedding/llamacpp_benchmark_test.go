package embedding

import (
	"CodeTextor/backend/pkg/models"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func setupLocalLlamaCppClient(tb testing.TB) *LlamaCppEmbeddingClient {
	tb.Helper()

	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		tb.Skipf("cannot resolve repo root: %v", err)
	}

	binPath := filepath.Join(root, ".tmp", "config", "bin", "llamacpp", LlamaServerBinaryName())
	if envBin := os.Getenv("CODETEXTOR_LLAMACPP_BIN"); envBin != "" {
		binPath = envBin
	}

	modelPath := filepath.Join(root, ".tmp", "models", "llamacpp-bge-small-en-v1.5", "bge-small-en-v1.5-q8_0.gguf")
	if envModel := os.Getenv("CODETEXTOR_LLAMACPP_BENCH_MODEL"); envModel != "" {
		modelPath = envModel
	}

	for _, p := range []string{binPath, modelPath} {
		if _, err := os.Stat(p); err != nil {
			tb.Skipf("skipping local llama.cpp benchmark (missing %s)", p)
		}
	}

	ConfigureLlamaServerPath(binPath)
	meta := &models.EmbeddingModelInfo{
		ID:                "llamacpp/bench-model",
		Backend:           "llamacpp",
		SourceType:        "gguf",
		LocalPath:         modelPath,
		MaxSequenceLength: 512,
	}

	client, err := NewLlamaCppEmbeddingClient(meta)
	if err != nil {
		tb.Fatalf("failed to create llama.cpp client: %v", err)
	}
	tb.Cleanup(func() {
		_ = client.Close()
	})
	return client
}

func BenchmarkLlamaCppSingleQuery(b *testing.B) {
	client := setupLocalLlamaCppClient(b)
	ctx := context.Background()

	// Warmup
	if _, err := client.GenerateQueryEmbedding(ctx, "auth token refresh flow"); err != nil {
		b.Fatalf("warmup failed: %v", err)
	}

	b.ResetTimer()
	start := time.Now()
	for i := 0; i < b.N; i++ {
		if _, err := client.GenerateQueryEmbedding(ctx, "how does continuous indexing handle file changes"); err != nil {
			b.Fatalf("GenerateQueryEmbedding failed: %v", err)
		}
	}
	elapsed := time.Since(start)
	b.ReportMetric(float64(elapsed.Milliseconds())/float64(b.N), "ms/query")
}

func BenchmarkLlamaCppMixedBatch32(b *testing.B) {
	client := setupLocalLlamaCppClient(b)
	ctx := context.Background()

	texts := make([]string, 32)
	for i := range texts {
		switch i % 4 {
		case 0:
			texts[i] = "func GetUser(id string) (*User, error) { return db.Find(id) }"
		case 1:
			texts[i] = "package indexing\n// Handle file deletion and remove symbols from SQLite vector store safely under mutex lock."
		case 2:
			texts[i] = "func (s *ProjectService) Search(projectID string, query string, k int) (*models.SearchResponse, error) { trimmed := strings.TrimSpace(query); if trimmed == \"\" { return nil, fmt.Errorf(\"query cannot be empty\") } return nil, nil }"
		case 3:
			texts[i] = "type EmbeddingClient interface { GenerateEmbeddings(ctx context.Context, texts []string) ([][]float32, error); Close() error }"
		}
	}

	// Warmup
	if _, err := client.GenerateEmbeddings(ctx, texts[:4]); err != nil {
		b.Fatalf("warmup failed: %v", err)
	}

	b.ResetTimer()
	start := time.Now()
	for i := 0; i < b.N; i++ {
		if _, err := client.GenerateEmbeddings(ctx, texts); err != nil {
			b.Fatalf("GenerateEmbeddings failed: %v", err)
		}
	}
	elapsed := time.Since(start)
	b.ReportMetric(float64(elapsed.Milliseconds())/float64(b.N), "ms/batch32")
}
