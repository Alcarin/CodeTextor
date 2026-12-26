package embedding

import (
	"CodeTextor/backend/pkg/models"
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func newMockLlamaServer(t *testing.T, callCount *atomic.Int32, reverseOrder bool) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"ok"}`))
			return
		}
		if r.URL.Path != "/v1/embeddings" {
			http.NotFound(w, r)
			return
		}
		callCount.Add(1)

		var req openAIEmbeddingRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		type item struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		}
		data := make([]item, len(req.Input))
		for i, text := range req.Input {
			// Deterministic non-unit vector encoding input length so tests can verify ordering & L2 norm.
			vec := []float32{float32(len(text) + 1), 3.0, 4.0}
			idx := i
			if reverseOrder {
				data[len(req.Input)-1-i] = item{Index: idx, Embedding: vec}
			} else {
				data[i] = item{Index: idx, Embedding: vec}
			}
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	}))
}

func TestLlamaCppClient_BatchingPrefixesAndOrdering(t *testing.T) {
	var calls atomic.Int32
	srv := newMockLlamaServer(t, &calls, true)
	defer srv.Close()

	meta := &models.EmbeddingModelInfo{
		ID:                "llamacpp/test-model",
		Backend:           "llamacpp",
		Dimension:         3,
		MaxSequenceLength: 512,
		QueryPrefix:       "query: ",
		PassagePrefix:     "passage: ",
	}

	client := newLlamaCppClientWithURL(meta, srv.URL, 2048, nil)
	defer client.Close()

	// Limit to 2 items per batch so 5 inputs must split into 3 HTTP requests.
	client.ApplyWorkloadConfig(WorkloadConfig{
		MaxBatchSize:      2,
		MaxTokensPerBatch: 2048,
		InterBatchPause:   1 * time.Millisecond,
	})

	texts := []string{"a", "bb", "ccc", "dddd", "eeeee"}
	vecs, err := client.GenerateEmbeddings(context.Background(), texts)
	if err != nil {
		t.Fatalf("GenerateEmbeddings failed: %v", err)
	}
	if len(vecs) != len(texts) {
		t.Fatalf("expected %d vectors, got %d", len(texts), len(vecs))
	}
	if got := calls.Load(); got != 3 {
		t.Fatalf("expected 3 batched HTTP calls, got %d", got)
	}

	// Verify vectors are L2-normalized and in original input order despite reversed server response.
	for i, v := range vecs {
		var sum float64
		for _, x := range v {
			sum += float64(x) * float64(x)
		}
		if math.Abs(math.Sqrt(sum)-1.0) > 1e-4 {
			t.Fatalf("vector %d not unit-normalized: norm=%f", i, math.Sqrt(sum))
		}
		if i > 0 && v[0] <= vecs[i-1][0] {
			t.Fatalf("expected strictly increasing first component (ordered inputs), got %f <= %f", v[0], vecs[i-1][0])
		}
	}

	qVec, err := client.GenerateQueryEmbedding(context.Background(), "hello")
	if err != nil {
		t.Fatalf("GenerateQueryEmbedding failed: %v", err)
	}
	if len(qVec) != 3 {
		t.Fatalf("expected 3-dim query vector, got %d", len(qVec))
	}
}

func TestLlamaCppClient_EmbedTokenizedBatchAndClose(t *testing.T) {
	var calls atomic.Int32
	srv := newMockLlamaServer(t, &calls, false)
	defer srv.Close()

	meta := &models.EmbeddingModelInfo{
		ID:                "llamacpp/test-model",
		Backend:           "llamacpp",
		MaxSequenceLength: 512,
	}
	client := newLlamaCppClientWithURL(meta, srv.URL, 2048, nil)

	chunks := []*TokenizedChunk{
		{Text: "func alpha() {}"},
		{Text: "func beta() {}"},
	}
	vecs, err := client.EmbedTokenizedBatch(chunks)
	if err != nil {
		t.Fatalf("EmbedTokenizedBatch failed: %v", err)
	}
	if len(vecs) != 2 {
		t.Fatalf("expected 2 vectors, got %d", len(vecs))
	}
	if client.IsClosed() {
		t.Fatal("expected client to be open before Close()")
	}

	if err := client.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("second Close should be idempotent, got: %v", err)
	}
	if !client.IsClosed() {
		t.Fatal("expected client to report closed after Close()")
	}
	if _, err := client.GenerateQueryEmbedding(context.Background(), "after close"); err == nil {
		t.Fatal("expected error when calling closed client")
	}
}

func TestLlamaCppClient_HTTPErrorPropagation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":{"message":"input exceeds ubatch"}}`, http.StatusInternalServerError)
	}))
	defer srv.Close()

	meta := &models.EmbeddingModelInfo{ID: "llamacpp/err", MaxSequenceLength: 512}
	client := newLlamaCppClientWithURL(meta, srv.URL, 1024, nil)
	defer client.Close()

	_, err := client.GenerateEmbeddings(context.Background(), []string{"test"})
	if err == nil || !strings.Contains(err.Error(), "HTTP 500") {
		t.Fatalf("expected HTTP 500 error, got: %v", err)
	}
}

func TestBuildLlamaServerArgsAndRuntimeFilter(t *testing.T) {
	args := buildLlamaServerArgs(LlamaServerConfig{
		ModelPath:   "model.gguf",
		ContextSize: 2048,
		BatchSize:   2048,
		PoolingType: "cls",
	}, 18080, 99)

	joined := strings.Join(args, " ")
	for _, want := range []string{
		"--embeddings",
		"--host 127.0.0.1",
		"--port 18080",
		"-c 2048",
		"-b 2048",
		"-ub 2048",
		"-ngl 99",
		"--pooling cls",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("expected args %q to contain %q", joined, want)
		}
	}

	if !isLlamaRuntimeFile("llama-server.exe") || !isLlamaRuntimeFile("ggml-vulkan.dll") || !isLlamaRuntimeFile("libllama.so.0") || !isLlamaRuntimeFile("libggml-metal.dylib") {
		t.Fatal("expected core runtime files to be accepted by isLlamaRuntimeFile")
	}
	if isLlamaRuntimeFile("llama-cli.exe") || isLlamaRuntimeFile("llama-bench") || isLlamaRuntimeFile("README.md") {
		t.Fatal("expected non-server tools and docs to be skipped by isLlamaRuntimeFile")
	}

	// Default pooling must always be set (never omitted) to avoid per-token output.
	defaultArgs := strings.Join(buildLlamaServerArgs(LlamaServerConfig{
		ModelPath:   "model.gguf",
		ContextSize: 2048,
		BatchSize:   2048,
	}, 18081, 0), " ")
	if !strings.Contains(defaultArgs, "--pooling mean") {
		t.Fatalf("expected default pooling 'mean', got: %s", defaultArgs)
	}

	if got := resolveLlamaPoolingType(&models.EmbeddingModelInfo{ID: "llamacpp/bge-small-en-v1.5"}); got != "cls" {
		t.Fatalf("expected cls pooling for bge, got %s", got)
	}
	if got := resolveLlamaPoolingType(&models.EmbeddingModelInfo{ID: "llamacpp/qwen3-embedding-0.6b"}); got != "last" {
		t.Fatalf("expected last pooling for qwen3-embedding, got %s", got)
	}
	if got := resolveLlamaPoolingType(&models.EmbeddingModelInfo{ID: "llamacpp/nomic-embed-text-v1.5"}); got != "mean" {
		t.Fatalf("expected mean pooling for nomic, got %s", got)
	}
}

func TestLlamaCppClient_MatryoshkaTruncation(t *testing.T) {
	var calls atomic.Int32
	srv := newMockLlamaServer(t, &calls, false) // returns 3-dim vectors
	defer srv.Close()

	meta := &models.EmbeddingModelInfo{
		ID:                "llamacpp/nomic-mrl",
		Backend:           "llamacpp",
		Dimension:         2, // request MRL truncation from 3 -> 2
		MaxSequenceLength: 512,
	}
	client := newLlamaCppClientWithURL(meta, srv.URL, 2048, nil)
	defer client.Close()

	vec, err := client.GenerateQueryEmbedding(context.Background(), "mrl test")
	if err != nil {
		t.Fatalf("GenerateQueryEmbedding failed: %v", err)
	}
	if len(vec) != 2 {
		t.Fatalf("expected MRL-truncated 2-dim vector, got %d", len(vec))
	}
	norm := math.Sqrt(float64(vec[0]*vec[0] + vec[1]*vec[1]))
	if math.Abs(norm-1.0) > 1e-4 {
		t.Fatalf("expected L2-normalized MRL vector, got norm=%f", norm)
	}
}

func TestLlamaCppClient_HardwareAdaptiveContextAndAutoSplit(t *testing.T) {
	meta512 := &models.EmbeddingModelInfo{MaxSequenceLength: 512}
	if got := computeLlamaContextSizeForVRAM(meta512, 0); got != 2048 {
		t.Fatalf("expected 2048 ctx on CPU, got %d", got)
	}
	meta2048 := &models.EmbeddingModelInfo{MaxSequenceLength: 2048}
	if got := computeLlamaContextSizeForVRAM(meta2048, 0); got != 2048 {
		t.Fatalf("expected 2048 ctx on CPU for 2048-seq model, got %d", got)
	}
	if got := computeLlamaContextSizeForVRAM(meta2048, 6000); got != 4096 {
		t.Fatalf("expected 4096 ctx on 6GB GPU, got %d", got)
	}
	if got := computeLlamaContextSizeForVRAM(meta2048, 12000); got != 8192 {
		t.Fatalf("expected 8192 ctx on 12GB GPU, got %d", got)
	}

	// Simulate a server that rejects batches > 2 items with HTTP 500 (ubatch overflow)
	// and verify the client transparently splits and succeeds.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req openAIEmbeddingRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		if len(req.Input) > 2 {
			http.Error(w, "batch exceeds ubatch", http.StatusInternalServerError)
			return
		}
		type item struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		}
		data := make([]item, len(req.Input))
		for i := range req.Input {
			data[i] = item{Index: i, Embedding: []float32{1, 0}}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	}))
	defer srv.Close()

	client := newLlamaCppClientWithURL(&models.EmbeddingModelInfo{ID: "llamacpp/split", MaxSequenceLength: 512}, srv.URL, 2048, nil)
	defer client.Close()

	vecs, err := client.GenerateEmbeddings(context.Background(), []string{"a", "b", "c", "d", "e"})
	if err != nil {
		t.Fatalf("expected auto-split to recover from HTTP 500, got: %v", err)
	}
	if len(vecs) != 5 {
		t.Fatalf("expected 5 embeddings after auto-split, got %d", len(vecs))
	}
}
