package embedding

import (
	"CodeTextor/backend/internal/chunker"
	"CodeTextor/backend/pkg/models"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	llamaDefaultBatchSize  = 32
	llamaMinContextSize    = 512
	llamaMaxContextCap     = 8192
	llamaRequestTimeout    = 120 * time.Second
	llamaTokenSafetyMargin = 12
)

// LlamaCppEmbeddingClient implements EmbeddingClient backed by a managed llama-server sidecar.
type LlamaCppEmbeddingClient struct {
	meta          *models.EmbeddingModelInfo
	proc          *llamaServerProcess
	baseURL       string
	httpClient    *http.Client
	serverCtxSize int

	cfgMu             sync.Mutex
	maxBatchSize      int
	maxTokensPerBatch int
	interBatchPause   time.Duration

	lastUsedMu sync.Mutex
	lastUsed   time.Time

	// queryPriority ensures interactive search queries preempt the next bulk sub-batch
	// while keeping GPU requests serialized so VRAM stays bounded.
	reqMu       sync.Mutex
	queryWaiter atomic.Int32

	pending atomic.Int32
	closed  atomic.Bool
}

type openAIEmbeddingRequest struct {
	Model          string   `json:"model,omitempty"`
	Input          []string `json:"input"`
	EncodingFormat string   `json:"encoding_format,omitempty"`
}

type openAIEmbeddingResponse struct {
	Data []struct {
		Index     int       `json:"index"`
		Embedding []float32 `json:"embedding"`
	} `json:"data"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error,omitempty"`
}

// NewLlamaCppEmbeddingClient starts a managed llama-server sidecar for the given GGUF model.
func NewLlamaCppEmbeddingClient(meta *models.EmbeddingModelInfo) (*LlamaCppEmbeddingClient, error) {
	if meta == nil {
		return nil, fmt.Errorf("embedding model metadata is required")
	}

	modelPath := strings.TrimSpace(meta.LocalPath)
	if modelPath == "" {
		resolved, err := ResolveModelPath(meta)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve GGUF model path for %s: %w", meta.ID, err)
		}
		modelPath = resolved
	}

	binPath, err := ResolveLlamaServerPath()
	if err != nil {
		return nil, fmt.Errorf("llama-server runtime not installed: %w", err)
	}

	ctxSize := computeLlamaContextSizeForVRAM(meta, DetectGPUVRAM())
	pooling := resolveLlamaPoolingType(meta)
	proc, err := startLlamaServer(LlamaServerConfig{
		BinaryPath:  binPath,
		ModelPath:   modelPath,
		ContextSize: ctxSize,
		BatchSize:   ctxSize,
		PoolingType: pooling,
		GPULayers:   99,
	})
	if err != nil {
		return nil, err
	}

	return newLlamaCppClientWithURL(meta, proc.BaseURL(), ctxSize, proc), nil
}

func newLlamaCppClientWithURL(
	meta *models.EmbeddingModelInfo,
	baseURL string,
	ctxSize int,
	proc *llamaServerProcess,
) *LlamaCppEmbeddingClient {
	if ctxSize < llamaMinContextSize {
		ctxSize = llamaMinContextSize
	}
	return &LlamaCppEmbeddingClient{
		meta:          meta.Clone(),
		proc:          proc,
		baseURL:       strings.TrimRight(baseURL, "/"),
		serverCtxSize: ctxSize,
		httpClient: &http.Client{
			Timeout: llamaRequestTimeout,
			Transport: &http.Transport{
				MaxIdleConns:        8,
				MaxIdleConnsPerHost: 8,
				IdleConnTimeout:     90 * time.Second,
			},
		},
		maxBatchSize:      llamaDefaultBatchSize,
		maxTokensPerBatch: ctxSize,
		lastUsed:          time.Now(),
	}
}

// computeLlamaContextSizeForVRAM adapts llama-server's -c/-b/-ub budget to the host hardware
// so low-RAM/CPU machines stay lightweight while mid/high-VRAM GPUs process larger batches.
func computeLlamaContextSizeForVRAM(meta *models.EmbeddingModelInfo, totalVRAMMB int) int {
	seq := 512
	if meta != nil && meta.MaxSequenceLength > 0 {
		seq = meta.MaxSequenceLength
	}

	var hwCap int
	switch {
	case totalVRAMMB <= 0 || totalVRAMMB < 3500:
		// CPU-only or low-VRAM (<4GB) machines: keep context/KV footprint compact.
		hwCap = 2048
	case totalVRAMMB < 7500:
		// 4–6 GB consumer / laptop GPUs.
		hwCap = 4096
	default:
		// 8+ GB GPUs.
		hwCap = llamaMaxContextCap
	}

	ctx := seq * 4
	if ctx < 2048 {
		ctx = 2048
	}
	if ctx > hwCap {
		ctx = hwCap
	}
	// Never shrink below the model's own MaxSequenceLength (up to the global cap).
	if seq > ctx {
		ctx = seq
		if ctx > llamaMaxContextCap {
			ctx = llamaMaxContextCap
		}
	}
	return ctx
}

// GenerateEmbeddings generates normalized embeddings for a slice of passage texts.
func (c *LlamaCppEmbeddingClient) GenerateEmbeddings(ctx context.Context, texts []string) ([][]float32, error) {
	if c.closed.Load() {
		return nil, fmt.Errorf("llama.cpp client for %s is closed", c.ModelID())
	}
	if len(texts) == 0 {
		return [][]float32{}, nil
	}

	prepared := make([]string, len(texts))
	prefix := c.meta.PassagePrefix
	for i, t := range texts {
		if prefix != "" && !strings.HasPrefix(t, prefix) {
			t = prefix + t
		}
		prepared[i] = c.clampInputLength(t)
	}

	return c.embedTextsBatched(ctx, prepared, false)
}

// GenerateQueryEmbedding generates a normalized embedding for a single search query.
func (c *LlamaCppEmbeddingClient) GenerateQueryEmbedding(ctx context.Context, text string) ([]float32, error) {
	if c.closed.Load() {
		return nil, fmt.Errorf("llama.cpp client for %s is closed", c.ModelID())
	}
	if prefix := c.meta.QueryPrefix; prefix != "" && !strings.HasPrefix(text, prefix) {
		text = prefix + text
	}
	c.queryWaiter.Add(1)
	defer c.queryWaiter.Add(-1)
	vectors, err := c.embedTextsBatched(ctx, []string{c.clampInputLength(text)}, true)
	if err != nil {
		return nil, err
	}
	if len(vectors) == 0 {
		return nil, fmt.Errorf("llama-server returned empty embedding for query")
	}
	return vectors[0], nil
}

// EmbedTokenizedBatch delegates tokenization to llama-server's embedded GGUF tokenizer
// by extracting the raw text from each chunk.
func (c *LlamaCppEmbeddingClient) EmbedTokenizedBatch(chunks []*TokenizedChunk) ([][]float32, error) {
	if len(chunks) == 0 {
		return [][]float32{}, nil
	}
	texts := make([]string, len(chunks))
	for i, ch := range chunks {
		if ch != nil {
			texts[i] = ch.Text
		}
	}
	return c.GenerateEmbeddings(context.Background(), texts)
}

func (c *LlamaCppEmbeddingClient) embedTextsBatched(ctx context.Context, texts []string, isHighPriority bool) ([][]float32, error) {
	c.pending.Add(int32(len(texts)))
	defer c.pending.Add(-int32(len(texts)))
	c.touch()

	maxBatch, maxTokens, pause := c.snapshotWorkloadConfig()
	// Keep an 80% safety margin under the server's physical -ub budget for punctuation-dense code.
	safeCap := (c.serverCtxSize * 4) / 5
	if safeCap < llamaMinContextSize {
		safeCap = c.serverCtxSize
	}
	if maxTokens > safeCap {
		maxTokens = safeCap
	}

	results := make([][]float32, 0, len(texts))
	start := 0
	for start < len(texts) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		// Yield between bulk sub-batches if an interactive search query is waiting.
		if !isHighPriority && c.queryWaiter.Load() > 0 {
			time.Sleep(5 * time.Millisecond)
		}

		end := c.nextBatchEnd(texts, start, maxBatch, maxTokens)
		batchVecs, err := c.postEmbeddingsWithSplit(ctx, texts[start:end])
		if err != nil {
			return nil, err
		}
		results = append(results, batchVecs...)
		c.touch()

		start = end
		if start < len(texts) && pause > 0 && !isHighPriority {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(pause):
			}
		}
	}
	return results, nil
}

func (c *LlamaCppEmbeddingClient) nextBatchEnd(texts []string, start, maxBatch, maxTokens int) int {
	end := start
	tokenBudget := 0
	for end < len(texts) && (end-start) < maxBatch {
		est := estimateTokensConservative(texts[end])
		if end > start && tokenBudget+est > maxTokens {
			break
		}
		tokenBudget += est
		end++
	}
	if end == start {
		return start + 1
	}
	return end
}

// postEmbeddingsWithSplit sends a batch to llama-server and automatically bisects it
// if the server rejects an oversized micro-batch (HTTP 400/500 on dense/minified inputs).
func (c *LlamaCppEmbeddingClient) postEmbeddingsWithSplit(ctx context.Context, inputs []string) ([][]float32, error) {
	c.reqMu.Lock()
	vecs, err := c.postEmbeddings(ctx, inputs)
	c.reqMu.Unlock()
	if err == nil || len(inputs) <= 1 || ctx.Err() != nil {
		return vecs, err
	}
	// Only auto-split on server-side batch rejection (HTTP 400/500), not network/shutdown errors.
	errMsg := err.Error()
	if !strings.Contains(errMsg, "HTTP 400") && !strings.Contains(errMsg, "HTTP 500") {
		return nil, err
	}
	mid := len(inputs) / 2
	left, err := c.postEmbeddingsWithSplit(ctx, inputs[:mid])
	if err != nil {
		return nil, err
	}
	right, err := c.postEmbeddingsWithSplit(ctx, inputs[mid:])
	if err != nil {
		return nil, err
	}
	return append(left, right...), nil
}

func (c *LlamaCppEmbeddingClient) postEmbeddings(ctx context.Context, inputs []string) ([][]float32, error) {
	payload := openAIEmbeddingRequest{
		Model:          c.meta.ID,
		Input:          inputs,
		EncodingFormat: "float",
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal embedding request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/v1/embeddings", bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create embedding request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("llama-server embedding request failed: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read llama-server response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("llama-server returned HTTP %d: %s", resp.StatusCode, tailString(string(respBytes), 400))
	}

	var parsed openAIEmbeddingResponse
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return nil, fmt.Errorf("failed to decode llama-server embedding response: %w", err)
	}
	if parsed.Error != nil {
		return nil, fmt.Errorf("llama-server error: %s", parsed.Error.Message)
	}
	if len(parsed.Data) != len(inputs) {
		return nil, fmt.Errorf("llama-server returned %d embeddings for %d inputs", len(parsed.Data), len(inputs))
	}

	out := make([][]float32, len(inputs))
	targetDim := 0
	if c.meta != nil && c.meta.Dimension > 0 {
		targetDim = c.meta.Dimension
	}
	for _, item := range parsed.Data {
		if item.Index < 0 || item.Index >= len(out) {
			return nil, fmt.Errorf("llama-server returned out-of-range index %d", item.Index)
		}
		vec := item.Embedding
		// Support Matryoshka Representation Learning (MRL) truncation (e.g., nomic-v1.5 768->512/256)
		// before L2 normalization when configured dimension is smaller than the raw model output.
		if targetDim > 0 && targetDim < len(vec) {
			vec = vec[:targetDim]
		}
		out[item.Index] = normalizeL2(vec)
	}
	return out, nil
}

// resolveLlamaPoolingType guarantees an explicit pooling mode is always passed to llama-server
// so it returns a single sentence/chunk vector rather than per-token embeddings.
func resolveLlamaPoolingType(meta *models.EmbeddingModelInfo) string {
	if meta == nil {
		return "mean"
	}
	if p := strings.TrimSpace(meta.PoolingType); p != "" {
		return strings.ToLower(p)
	}
	id := strings.ToLower(meta.ID + " " + meta.LocalPath)
	switch {
	case strings.Contains(id, "qwen3-embedding"), strings.Contains(id, "qwen3_embedding"):
		return "last"
	case strings.Contains(id, "bge-"):
		return "cls"
	default:
		return "mean"
	}
}

func (c *LlamaCppEmbeddingClient) clampInputLength(text string) string {
	maxTokens := c.meta.MaxSequenceLength
	if maxTokens <= 0 || maxTokens > c.serverCtxSize {
		maxTokens = c.serverCtxSize
	}
	// Reserve headroom for special tokens (BOS/EOS) using code-aware token estimation.
	budget := maxTokens - llamaTokenSafetyMargin
	if budget <= 0 || chunker.EstimateTokenCount(text) <= budget {
		return text
	}
	// Trim proportionally to fit within the token budget.
	maxChars := budget * 3
	if maxChars > 0 && len(text) > maxChars {
		return text[:maxChars]
	}
	return text
}

func (c *LlamaCppEmbeddingClient) ApplyWorkloadConfig(cfg WorkloadConfig) {
	c.cfgMu.Lock()
	defer c.cfgMu.Unlock()
	if cfg.MaxBatchSize > 0 {
		c.maxBatchSize = cfg.MaxBatchSize
	}
	if cfg.MaxTokensPerBatch > 0 {
		c.maxTokensPerBatch = cfg.MaxTokensPerBatch
	}
	c.interBatchPause = cfg.InterBatchPause
}

func (c *LlamaCppEmbeddingClient) snapshotWorkloadConfig() (int, int, time.Duration) {
	c.cfgMu.Lock()
	defer c.cfgMu.Unlock()
	mb := c.maxBatchSize
	if mb <= 0 {
		mb = llamaDefaultBatchSize
	}
	mt := c.maxTokensPerBatch
	if mt <= 0 {
		mt = c.serverCtxSize
	}
	return mb, mt, c.interBatchPause
}

func (c *LlamaCppEmbeddingClient) GetBatchSize() int {
	c.cfgMu.Lock()
	defer c.cfgMu.Unlock()
	return c.maxBatchSize
}

func (c *LlamaCppEmbeddingClient) SetBatchSize(batchSize int) {
	if batchSize <= 0 {
		return
	}
	c.cfgMu.Lock()
	c.maxBatchSize = batchSize
	c.cfgMu.Unlock()
}

func (c *LlamaCppEmbeddingClient) Close() error {
	if !c.closed.CompareAndSwap(false, true) {
		return nil
	}
	c.httpClient.CloseIdleConnections()
	if c.proc != nil {
		return c.proc.Close()
	}
	return nil
}

func (c *LlamaCppEmbeddingClient) LastActivity() time.Time {
	c.lastUsedMu.Lock()
	defer c.lastUsedMu.Unlock()
	return c.lastUsed
}

func (c *LlamaCppEmbeddingClient) touch() {
	c.lastUsedMu.Lock()
	c.lastUsed = time.Now()
	c.lastUsedMu.Unlock()
}

func (c *LlamaCppEmbeddingClient) PendingWork() int {
	return int(c.pending.Load())
}

func (c *LlamaCppEmbeddingClient) ModelID() string {
	if c.meta == nil {
		return ""
	}
	return c.meta.ID
}

func (c *LlamaCppEmbeddingClient) IsClosed() bool {
	if c.closed.Load() {
		return true
	}
	if c.proc != nil && !c.proc.IsAlive() {
		return true
	}
	return false
}

func estimateTokensConservative(text string) int {
	if len(text) == 0 {
		return llamaTokenSafetyMargin
	}
	return chunker.EstimateTokenCount(text) + llamaTokenSafetyMargin
}

func normalizeL2(v []float32) []float32 {
	var sum float64
	for _, x := range v {
		sum += float64(x) * float64(x)
	}
	if sum == 0 {
		return v
	}
	norm := math.Sqrt(sum)
	if math.Abs(norm-1.0) < 1e-4 {
		return v
	}
	inv := float32(1.0 / norm)
	for i := range v {
		v[i] *= inv
	}
	return v
}
