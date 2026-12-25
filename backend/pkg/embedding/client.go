package embedding

import (
	"context"
	"time"
)

// WorkloadConfig defines dynamic resource parameters pushed by EmbeddingCoordinator
// whenever the global application FSM state or available VRAM changes.
type WorkloadConfig struct {
	MaxTokensPerBatch int
	MaxBatchSize      int
	InterBatchPause   time.Duration
}

// EmbeddingClient is the interface for any embedding service client.
type EmbeddingClient interface {
	GenerateEmbeddings(ctx context.Context, texts []string) ([][]float32, error)
	GenerateQueryEmbedding(ctx context.Context, text string) ([]float32, error)
	ApplyWorkloadConfig(cfg WorkloadConfig)
	GetBatchSize() int
	SetBatchSize(batchSize int)
	Close() error
	LastActivity() time.Time
	PendingWork() int
	ModelID() string
	EmbedTokenizedBatch(chunks []*TokenizedChunk) ([][]float32, error)
	IsClosed() bool
}

// TokenizedChunk represents a single chunk of text already converted to token IDs and masks.
type TokenizedChunk struct {
	IDs   []int64
	Masks []int64
	Types []int64
	Text  string // Original text for fallback or verification
}


// embeddingJob represents a unit of work sent to a background batching worker.
type embeddingJob struct {
	texts      []string
	chunks     []*TokenizedChunk
	resultChan chan jobResult
}

// jobResult contains the output of an embedding job.
type jobResult struct {
	embeddings [][]float32
	err        error
}
