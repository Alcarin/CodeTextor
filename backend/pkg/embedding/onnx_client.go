package embedding

import (
	"CodeTextor/backend/pkg/models"
	"context"
	"fmt"
	"log"
	"math"
	"os"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/sugarme/tokenizer"
	"github.com/sugarme/tokenizer/pretrained"
	onnx "github.com/yalue/onnxruntime_go"
)

var (
	onnxRuntimeInitOnce     sync.Once
	onnxRuntimeInitErr      error
	onnxSharedLibraryPath   string
	activeSharedLibraryPath string
	activeExecutionProvider string = "CPU" // Default fallback
)

// ONNXEmbeddingClient uses ONNX Runtime + HuggingFace tokenizer.json files to compute embeddings.
//
// Architecture: Staged Pipeline with backpressure.
//   tokenChan (bounded) → tokenizerWorker (1) → collectorChan (bounded) → gpuWorker (1)
// Each request gets a resultChan that carries the final embedding back to the caller.
type (
	ONNXEmbeddingClient struct {
		session          *onnx.DynamicAdvancedSession
		tokenizer        *tokenizer.Tokenizer
		padID            int
		padTypeID        int
		padToken         string
		padDirection     tokenizer.PaddingDirection
		maxSeqLen        int
		inputNames       []string
		outputNames      []string
		expectTokenTypes bool
		dimension           int
		batchSize           atomic.Int32 // Max batch cap, updated by EmbeddingCoordinator
		maxTokensPerBatch   atomic.Int32 // Hardware/state-calibrated token budget per inference call
		interBatchPauseNano atomic.Int64 // Interruptible yield between background waves
		modelID             string
		mu                  sync.Mutex
		lastUsedNano        atomic.Int64
		stopChan            chan struct{}
		wg                  sync.WaitGroup
		closed              atomic.Bool

		// Global Throughput Stats
		totalTokenized atomic.Int64
		totalEmbedded  atomic.Int64
		lastEfficiency atomic.Int32 // Efficiency percentage (0-100) of the last GPU batch
		startTime      time.Time

		// 2-Lane Staged Pipeline Channels:
		// High-priority lanes (interactive Search) always pre-empt background lanes (Indexing).
		highPrioTokenChan chan tokenizeRequest
		tokenChan         chan tokenizeRequest // Stage 1: raw text → tokenizer
		highPrioGpuChan   chan gpuJob
		collectorChan     chan gpuJob          // Stage 2: tokenized chunk → GPU batcher
		gpuWaitTime       atomic.Int64         // Cumulative nanoseconds GPU spent waiting for work
	}

	// tokenizeRequest carries a single text through the entire pipeline.
	// The resultChan receives the final embedding (end-to-end).
	tokenizeRequest struct {
		text       string
		resultChan chan embeddingResult
		flushNow   bool // Interactive single-query fast-path (skip batching sleep timers)
	}
)

// computeHardwareBatchProfile returns (maxTokensPerBatch, maxBatchCap) calibrated
// to the host machine's execution provider and available VRAM.
// Sizing each inference call by a token budget (batchSize * bucketSeqLen <= maxTokensPerBatch)
// saturates GPUs on short chunks while guaranteeing long 512-token chunks never spill into
// Windows Shared GPU Memory.
func computeHardwareBatchProfile() (int, int) {
	provider := GetActiveExecutionProvider()
	if provider == "CPU" {
		return 512, 8
	}

	vramMB := detectAvailableGPUVRAM()
	if vramMB <= 0 {
		log.Printf("GPU VRAM: Detection unavailable, using safe default profile (1024 tokens, max batch 16)")
		return 1024, 16
	}

	vramGB := float64(vramMB) / 1024.0
	var maxTokens, maxBatch int
	switch {
	case vramGB < 2.0:
		maxTokens, maxBatch = 512, 8
	case vramGB < 4.5:
		// 4–6 GB laptop GPUs (e.g. RTX 3060 6GB with desktop overhead)
		maxTokens, maxBatch = 2048, 32
	case vramGB < 8.0:
		// 8–12 GB GPUs
		maxTokens, maxBatch = 4096, 64
	default:
		// 16+ GB GPUs
		maxTokens, maxBatch = 8192, 64
	}

	log.Printf("GPU VRAM Available: %.1f GB → Hardware profile: %d tokens/batch (max batch %d)", vramGB, maxTokens, maxBatch)
	return maxTokens, maxBatch
}

// detectAvailableGPUVRAM returns the available dedicated GPU VRAM in megabytes.
func detectAvailableGPUVRAM() int {
	return DetectAvailableGPUVRAM()
}

// GetBatchSize returns the current batch size for this client instance.
func (c *ONNXEmbeddingClient) GetBatchSize() int {
	return int(c.batchSize.Load())
}

// SetBatchSize updates the batch size for this client instance.
func (c *ONNXEmbeddingClient) SetBatchSize(batchSize int) {
	if batchSize < 1 {
		batchSize = 1
	}
	c.batchSize.Store(int32(batchSize))
}

// ApplyWorkloadConfig dynamically adjusts token budget, batch cap, and background
// pacing in response to EmbeddingCoordinator FSM transitions.
func (c *ONNXEmbeddingClient) ApplyWorkloadConfig(cfg WorkloadConfig) {
	if cfg.MaxTokensPerBatch > 0 {
		c.maxTokensPerBatch.Store(int32(cfg.MaxTokensPerBatch))
	}
	if cfg.MaxBatchSize > 0 {
		c.batchSize.Store(int32(cfg.MaxBatchSize))
	}
	if cfg.InterBatchPause >= 0 {
		c.interBatchPauseNano.Store(int64(cfg.InterBatchPause))
	}
}

// ModelID returns the unique identifier for the model used by this client.
func (c *ONNXEmbeddingClient) ModelID() string {
	return c.modelID
}
// NewONNXEmbeddingClient constructs an embedding client backed by an ONNX model.
func NewONNXEmbeddingClient(meta *models.EmbeddingModelInfo) (*ONNXEmbeddingClient, error) {
	if meta == nil {
		return nil, fmt.Errorf("embedding metadata is required")
	}
	if strings.TrimSpace(meta.LocalPath) == "" {
		return nil, fmt.Errorf("model %s is missing a local ONNX path", meta.ID)
	}
	if strings.TrimSpace(meta.TokenizerLocalPath) == "" {
		return nil, fmt.Errorf("model %s is missing a tokenizer.json path", meta.ID)
	}
	if err := ensureONNXRuntimeInitialized(); err != nil {
		log.Printf("ONNX: Failed to initialize runtime: %v", err)
		return nil, err
	}
	log.Printf("ONNX: Runtime initialized. Provider: %s", GetActiveExecutionProvider())

	// Compute hardware-calibrated token budget & batch cap based on ACTUAL available VRAM.
	maxTokensPerBatch, batchSize := computeHardwareBatchProfile()

	log.Printf("ONNX: Loading tokenizer from %s", meta.LocalPath)
	tk, err := pretrained.FromFile(meta.TokenizerLocalPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load tokenizer for %s: %w", meta.ID, err)
	}

	maxSeq := meta.MaxSequenceLength
	if maxSeq <= 0 {
		maxSeq = 512
	}
	padParams := tk.GetPadding()
	padID := 0
	padType := 0
	padToken := "[PAD]"
	padDirection := tokenizer.Right
	if padParams != nil {
		padID = padParams.PadId
		padType = padParams.PadTypeId
		if padParams.PadToken != "" {
			padToken = padParams.PadToken
		}
		padDirection = padParams.Direction
	}

	// Forziamo l'ispezione dei metadati sulla CPU per evitare spike di VRAM all'avvio.
	// Una SessionOptions appena creata senza provider aggiunti usa di default la CPU.
	infoOptions, _ := onnx.NewSessionOptions()
	defer infoOptions.Destroy()

	log.Printf("ONNX: Inspecting model %s", meta.LocalPath)
	inputInfo, outputInfo, err := onnx.GetInputOutputInfoWithOptions(meta.LocalPath, infoOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to inspect ONNX file %s: %w", meta.LocalPath, err)
	}
	if len(inputInfo) == 0 || len(outputInfo) == 0 {
		return nil, fmt.Errorf("ONNX model %s is missing inputs or outputs", meta.LocalPath)
	}

	inputNames := make([]string, len(inputInfo))
	for i, info := range inputInfo {
		inputNames[i] = info.Name
	}
	outputNames := make([]string, len(outputInfo))
	for i, info := range outputInfo {
		outputNames[i] = info.Name
	}

	log.Printf("ONNX: Creating session for %s...", meta.ID)
	session, err := newONNXSessionWithBestProvider(meta.LocalPath, inputNames, outputNames)
	if err != nil {
		log.Printf("ONNX: Failed to create session: %v", err)
		return nil, fmt.Errorf("failed to create ONNX session: %w", err)
	}
	log.Printf("ONNX: Session created. Profile: %d tokens/batch (max batch %d)", maxTokensPerBatch, batchSize)

	chanBuf := batchSize * 4
	if chanBuf < 128 {
		chanBuf = 128
	}

	client := &ONNXEmbeddingClient{
		session:           session,
		tokenizer:         tk,
		padID:             padID,
		padTypeID:         padType,
		padToken:          padToken,
		padDirection:      padDirection,
		maxSeqLen:         maxSeq,
		inputNames:        inputNames,
		outputNames:       outputNames,
		expectTokenTypes:  hasTokenTypeInput(inputNames),
		dimension:         meta.Dimension,
		modelID:           meta.ID,
		stopChan:          make(chan struct{}),
		startTime:         time.Now(),
		highPrioTokenChan: make(chan tokenizeRequest, 16),
		tokenChan:         make(chan tokenizeRequest, chanBuf),
		highPrioGpuChan:   make(chan gpuJob, 16),
		collectorChan:     make(chan gpuJob, chanBuf),
	}
	client.batchSize.Store(int32(batchSize))
	client.maxTokensPerBatch.Store(int32(maxTokensPerBatch))
	client.lastUsedNano.Store(time.Now().UnixNano())

	// Start exactly 1 tokenizer worker (eliminates CGO data race on shared tokenizer instance)
	client.wg.Add(1)
	go client.tokenizerWorker()

	// Start exactly 1 GPU inference worker
	client.wg.Add(1)
	go client.gpuWorker()

	return client, nil
}

// tokenizerWorker is the SINGLE tokenization goroutine (CPU).
// Runs overlapped with gpuWorker (GPU), with ZERO artificial wait timers:
// High-priority search requests always pre-empt background indexing requests.
func (c *ONNXEmbeddingClient) tokenizerWorker() {
	defer c.wg.Done()

	const maxBatchSize = 32
	batch := make([]tokenizeRequest, 0, maxBatchSize)

	processBuffer := func(highPriority bool) {
		if len(batch) == 0 {
			return
		}

		sanitizedInputs := make([]tokenizer.EncodeInput, len(batch))
		rawTexts := make([]string, len(batch))
		maxInputChars := c.maxSeqLen * 6
		for i, job := range batch {
			s := sanitizeTokenizerInput(job.text, maxInputChars)
			rawTexts[i] = s
			sanitizedInputs[i] = tokenizer.NewSingleEncodeInput(tokenizer.NewInputSequence(s))
		}

		encodings, err := func() (encs []tokenizer.Encoding, err error) {
			defer func() {
				if r := recover(); r != nil {
					err = fmt.Errorf("tokenizer batch crashed")
				}
			}()
			return c.tokenizer.EncodeBatch(sanitizedInputs, true)
		}()

		targetChan := c.collectorChan
		if highPriority {
			targetChan = c.highPrioGpuChan
		}

		if err != nil {
			for _, job := range batch {
				job.resultChan <- embeddingResult{err: fmt.Errorf("tokenization failed: %w", err)}
			}
		} else {
			for i := range encodings {
				encoding := &encodings[i]
				c.normalizeEncoding(encoding)

				if encoding.Len() > c.maxSeqLen {
					truncated, _ := encoding.Truncate(c.maxSeqLen, 0)
					if truncated != nil {
						encoding = truncated
					}
				}

				rawIDs := encoding.GetIds()
				rawMasks := encoding.GetAttentionMask()
				rawTypes := encoding.GetTypeIds()

				seqLen := len(rawIDs)
				if seqLen == 0 {
					seqLen = 1
				}
				if seqLen > c.maxSeqLen {
					seqLen = c.maxSeqLen
				}

				ids := make([]int64, seqLen)
				masks := make([]int64, seqLen)
				types := make([]int64, seqLen)

				for j := 0; j < seqLen; j++ {
					if j < len(rawIDs) {
						ids[j] = int64(rawIDs[j])
					} else {
						ids[j] = int64(c.padID)
					}
					if j < len(rawMasks) {
						masks[j] = int64(rawMasks[j])
					}
					if c.expectTokenTypes && j < len(rawTypes) {
						types[j] = int64(rawTypes[j])
					}
				}

				c.totalTokenized.Add(1)
				chunk := &TokenizedChunk{IDs: ids, Masks: masks, Types: types, Text: rawTexts[i]}

				select {
				case targetChan <- gpuJob{chunk: chunk, resultChan: batch[i].resultChan, flushNow: batch[i].flushNow}:
				case <-c.stopChan:
					batch[i].resultChan <- embeddingResult{err: fmt.Errorf("client stopping during tokenization")}
				}
			}
		}

		batch = batch[:0]
	}

	for {
		// 1. Always drain high-priority search requests first (non-blocking)
		select {
		case job := <-c.highPrioTokenChan:
			batch = append(batch, job)
			processBuffer(true)
			continue
		default:
		}

		// 2. Block waiting for either high-priority or background work
		select {
		case job := <-c.highPrioTokenChan:
			batch = append(batch, job)
			processBuffer(true)
		case job := <-c.tokenChan:
			batch = append(batch, job)
			// Immediately drain any already-buffered background texts (zero sleep!)
			preempted := false
			for len(batch) < maxBatchSize && !preempted {
				select {
				case hp := <-c.highPrioTokenChan:
					processBuffer(false)
					batch = append(batch, hp)
					processBuffer(true)
					preempted = true
				case more := <-c.tokenChan:
					batch = append(batch, more)
				default:
					preempted = true
				}
			}
			processBuffer(false)
		case <-c.stopChan:
			return
		}
	}
}

// GenerateQueryEmbedding embeds a single interactive search query through the
// dedicated High-Priority lane, pre-empting any queued background indexing work.
func (c *ONNXEmbeddingClient) GenerateQueryEmbedding(ctx context.Context, text string) ([]float32, error) {
	if c.closed.Load() {
		return nil, fmt.Errorf("embedding client is closed or closing")
	}
	c.updateActivity()

	resChan := make(chan embeddingResult, 1)
	select {
	case c.highPrioTokenChan <- tokenizeRequest{text: text, resultChan: resChan, flushNow: true}:
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-c.stopChan:
		return nil, fmt.Errorf("client stopping")
	}

	select {
	case res := <-resChan:
		if res.err != nil {
			return nil, res.err
		}
		return res.embedding, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-c.stopChan:
		return nil, fmt.Errorf("client closed during query embedding")
	}
}

// GenerateEmbeddings converts input strings into normalized embedding vectors.
// This is a synchronous, context-aware method. It sends texts to the tokenChan
// pipeline and collects results via per-request resultChans. Backpressure is
// applied naturally: if the GPU is slow, tokenChan fills up and we block.
func (c *ONNXEmbeddingClient) GenerateEmbeddings(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return [][]float32{}, nil
	}
	if c.closed.Load() {
		return nil, fmt.Errorf("embedding client is closed or closing")
	}
	c.updateActivity()

	results := make([][]float32, len(texts))
	pending := make([]chan embeddingResult, len(texts))

	// Interactive single-query fast-path: flush immediately without waiting for batch timers
	isSingleInteractive := len(texts) == 1 && len(c.tokenChan) == 0 && len(c.collectorChan) == 0

	// Phase 1: Submit all texts to the pipeline (blocking if tokenChan is full → backpressure)
	for i, text := range texts {
		resChan := make(chan embeddingResult, 1)
		pending[i] = resChan

		select {
		case c.tokenChan <- tokenizeRequest{text: text, resultChan: resChan, flushNow: isSingleInteractive}:
		case <-ctx.Done():
			// Cancel remaining: send error to already-pending channels is not needed
			// because they'll be garbage collected. Just return.
			return nil, ctx.Err()
		case <-c.stopChan:
			return nil, fmt.Errorf("client stopping")
		}
	}

	// Phase 2: Collect results in order
	for i, ch := range pending {
		select {
		case res := <-ch:
			if res.err != nil {
				return nil, res.err
			}
			results[i] = res.embedding
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-c.stopChan:
			return nil, fmt.Errorf("client closed during embedding")
		}
	}

	return results, nil
}

func (c *ONNXEmbeddingClient) updateActivity() {
	c.lastUsedNano.Store(time.Now().UnixNano())
}

// LastActivity returns the time of the last embedding operation.
func (c *ONNXEmbeddingClient) LastActivity() time.Time {
	return time.Unix(0, c.lastUsedNano.Load())
}

// PendingWork returns the number of items currently waiting in the pipeline.
func (c *ONNXEmbeddingClient) PendingWork() int {
	return len(c.highPrioTokenChan) + len(c.tokenChan) + len(c.highPrioGpuChan) + len(c.collectorChan)
}

// gpuJob carries a tokenized chunk through the GPU inference stage.
type gpuJob struct {
	chunk      *TokenizedChunk
	resultChan chan embeddingResult
	flushNow   bool
}

type embeddingResult struct {
	embedding []float32
	err       error
}

func (c *ONNXEmbeddingClient) IsClosed() bool {
	return c.closed.Load()
}

// gpuWorker is the single GPU inference goroutine with strict 2-lane priority:
// High-priority interactive queries (highPrioGpuChan) ALWAYS pre-empt background
// indexing batches (collectorChan), including interrupting any inter-batch pacing sleep.
func (c *ONNXEmbeddingClient) gpuWorker() {
	defer c.wg.Done()

	runJobs := func(jobs []gpuJob) {
		chunks := make([]*TokenizedChunk, len(jobs))
		for i, j := range jobs {
			chunks[i] = j.chunk
		}
		embeddings, err := c.embedTokenizedBatch(chunks)
		for i, j := range jobs {
			if err != nil {
				j.resultChan <- embeddingResult{err: err}
			} else if i < len(embeddings) {
				j.resultChan <- embeddingResult{embedding: embeddings[i]}
			} else {
				j.resultChan <- embeddingResult{err: fmt.Errorf("missing result for chunk %d", i)}
			}
		}
	}

	for {
		// 1. Always serve any queued high-priority query first (non-blocking)
		select {
		case hpJob := <-c.highPrioGpuChan:
			runJobs([]gpuJob{hpJob})
			continue
		default:
		}

		// 2. Wait for next high-priority or background job
		var job gpuJob
		waitStart := time.Now()
		select {
		case hpJob := <-c.highPrioGpuChan:
			c.gpuWaitTime.Add(int64(time.Since(waitStart)))
			runJobs([]gpuJob{hpJob})
			continue
		case job = <-c.collectorChan:
			c.gpuWaitTime.Add(int64(time.Since(waitStart)))
		case <-c.stopChan:
			return
		}

		// 3. Background wave collection: drain up to 128 buffered chunks so length-sorted
		// token-budget batching runs long contiguous blocks of identical shapes (fewer
		// 128 <-> 256 <-> 512 DirectML shape switches).
		jobs := []gpuJob{job}
		maxBatch := c.GetBatchSize()
		drainCap := maxBatch * 4
		if drainCap < 64 {
			drainCap = 64
		}
		if drainCap > 128 {
			drainCap = 128
		}
		flushImmediate := job.flushNow

		for len(jobs) < drainCap {
			select {
			case hpJob := <-c.highPrioGpuChan:
				runJobs([]gpuJob{hpJob})
			case nextJob := <-c.collectorChan:
				if nextJob.flushNow {
					flushImmediate = true
				}
				jobs = append(jobs, nextJob)
			case <-c.stopChan:
				goto process
			default:
				if flushImmediate || len(jobs) >= maxBatch {
					goto process
				}
				timer := time.NewTimer(8 * time.Millisecond)
				select {
				case hpJob := <-c.highPrioGpuChan:
					timer.Stop()
					runJobs([]gpuJob{hpJob})
					goto process
				case nextJob := <-c.collectorChan:
					timer.Stop()
					if nextJob.flushNow {
						flushImmediate = true
					}
					jobs = append(jobs, nextJob)
				case <-timer.C:
					goto process
				case <-c.stopChan:
					timer.Stop()
					goto process
				}
			}
		}

	process:
		runJobs(jobs)

		// 4. Optional inter-batch pacing for background workloads (immediately
		// interrupted if a High-Priority search arrives!).
		if pause := time.Duration(c.interBatchPauseNano.Load()); pause > 0 && !flushImmediate {
			timer := time.NewTimer(pause)
			select {
			case hpJob := <-c.highPrioGpuChan:
				timer.Stop()
				runJobs([]gpuJob{hpJob})
			case <-timer.C:
			case <-c.stopChan:
				timer.Stop()
				return
			}
		}
	}
}

// Close releases ONNX runtime resources.
func (c *ONNXEmbeddingClient) Close() error {
	if !c.closed.CompareAndSwap(false, true) {
		return nil // Already closed
	}

	close(c.stopChan)
	c.wg.Wait()

	// I canali tokenChan e collectorChan non vengono chiusi per evitare "panic: send on closed channel"
	// da parte di sender concorrenti o esterni non tracciati. Il Garbage Collector li reclamerà.

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.session != nil {
		if err := c.session.Destroy(); err != nil {
			return err
		}
		c.session = nil
	}
	return nil
}

// planTokenBudgetBatches sorts chunk indices by token length and groups them into
// sub-batches where each sub-batch satisfies:
//   len(subBatch) <= maxBatchCap AND len(subBatch) * bucket(maxLen) <= maxTokensPerBatch
// (always placing at least 1 chunk per sub-batch).
func planTokenBudgetBatches(lengths []int, maxTokensPerBatch, maxBatchCap, maxSeqLen int) [][]int {
	n := len(lengths)
	if n == 0 {
		return nil
	}
	if maxBatchCap < 1 {
		maxBatchCap = 1
	}
	if maxTokensPerBatch < 32 {
		maxTokensPerBatch = 512
	}

	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(a, b int) bool {
		return lengths[order[a]] < lengths[order[b]]
	})

	var batches [][]int
	for i := 0; i < n; {
		end := i + 1
		for end < n && (end-i) < maxBatchCap {
			// Since order is sorted ascending, lengths[order[end]] is the max length so far.
			bucket := roundUpSeqBucket(lengths[order[end]], maxSeqLen)
			if (end-i+1)*bucket > maxTokensPerBatch {
				break
			}
			end++
		}
		batches = append(batches, order[i:end])
		i = end
	}
	return batches
}

// embedTokenizedBatch processes pre-tokenized chunks using length-sorted
// token-budget batching, preserving the original caller result order.
func (c *ONNXEmbeddingClient) embedTokenizedBatch(chunks []*TokenizedChunk) ([][]float32, error) {
	actualCount := len(chunks)
	if actualCount == 0 {
		return [][]float32{}, nil
	}
	if actualCount == 1 {
		return c.runInference(chunks)
	}

	lengths := make([]int, actualCount)
	for i, ch := range chunks {
		lengths[i] = len(ch.IDs)
	}

	maxBatchCap := c.GetBatchSize()
	maxTokens := int(c.maxTokensPerBatch.Load())
	if maxTokens <= 0 {
		maxTokens = 2048
	}

	planned := planTokenBudgetBatches(lengths, maxTokens, maxBatchCap, c.maxSeqLen)

	allResults := make([][]float32, actualCount)
	for _, idxs := range planned {
		subBatch := make([]*TokenizedChunk, len(idxs))
		for k, origIdx := range idxs {
			subBatch[k] = chunks[origIdx]
		}
		sub, err := c.runInference(subBatch)
		if err != nil {
			return nil, err
		}
		for k, vec := range sub {
			allResults[idxs[k]] = vec
		}
	}
	return allResults, nil
}

// EmbedTokenizedBatch is the public API for directly embedding pre-tokenized chunks.
// It sends them through the GPU pipeline via collectorChan for batch aggregation.
func (c *ONNXEmbeddingClient) EmbedTokenizedBatch(chunks []*TokenizedChunk) ([][]float32, error) {
	if len(chunks) == 0 {
		return [][]float32{}, nil
	}
	c.updateActivity()

	results := make([][]float32, len(chunks))
	pending := make([]chan embeddingResult, len(chunks))

	for i, ch := range chunks {
		resChan := make(chan embeddingResult, 1)
		pending[i] = resChan

		select {
		case c.collectorChan <- gpuJob{chunk: ch, resultChan: resChan}:
		case <-c.stopChan:
			return nil, fmt.Errorf("client stopping")
		}
	}

	for i, ch := range pending {
		select {
		case res := <-ch:
			if res.err != nil {
				return nil, res.err
			}
			results[i] = res.embedding
		case <-c.stopChan:
			return nil, fmt.Errorf("client closed during embedding")
		}
	}

	return results, nil
}

// runInference (renamed from old EmbedTokenizedBatch) performs the actual session.Run.
func (c *ONNXEmbeddingClient) runInference(chunks []*TokenizedChunk) ([][]float32, error) {
	actualCount := len(chunks)
	if actualCount == 0 {
		return [][]float32{}, nil
	}

	configuredBatch := c.GetBatchSize()
	efficiency := (actualCount * 100) / configuredBatch
	c.lastEfficiency.Store(int32(efficiency))
	c.totalEmbedded.Add(int64(actualCount))

	gpuStart := time.Now()

	// Power-of-2 Batch & Sequence Bucketing:
	// On DirectML, non-power-of-2 batch sizes (e.g. 5, 6, 7, 9, 11) trigger D3D12 shader
	// recompilations and miss tiled GEMM kernels (2x-5x slower than 4/8/16/32!).
	// Keeping single queries at batch=1 while snapping multi-chunk batches to {4,8,16,32,64}
	// and sequences to {32,64,128,256,512} limits total GPU graph shapes to a handful of
	// hot cached pipelines with zero recompilation stalls.
	batchSize := roundUpBatchBucket(actualCount, configuredBatch)
	maxLen := 1
	for _, chunk := range chunks {
		if len(chunk.IDs) > maxLen {
			maxLen = len(chunk.IDs)
		}
	}
	batchSeqLen := roundUpSeqBucket(maxLen, c.maxSeqLen)

	totalLen := int64(batchSize) * int64(batchSeqLen)
	allIds := make([]int64, totalLen)
	allMasks := make([]int64, totalLen)
	allTypes := make([]int64, totalLen)

	// Pre-fill with padID
	if c.padID != 0 {
		for j := range allIds {
			allIds[j] = int64(c.padID)
		}
	}

	for i, chunk := range chunks {
		base := i * batchSeqLen
		n := len(chunk.IDs)
		if n > batchSeqLen {
			n = batchSeqLen
		}
		copy(allIds[base:base+n], chunk.IDs[:n])
		if len(chunk.Masks) >= n {
			copy(allMasks[base:base+n], chunk.Masks[:n])
		}
		if c.expectTokenTypes && len(chunk.Types) >= n {
			copy(allTypes[base:base+n], chunk.Types[:n])
		}
	}

	shape := onnx.NewShape(int64(batchSize), int64(batchSeqLen))
	idTensor, err := onnx.NewTensor(shape, allIds)
	if err != nil {
		return nil, err
	}
	defer idTensor.Destroy()

	maskTensor, err := onnx.NewTensor(shape, allMasks)
	if err != nil {
		return nil, err
	}
	defer maskTensor.Destroy()

	var typeTensor *onnx.Tensor[int64]
	if c.expectTokenTypes {
		typeTensor, err = onnx.NewTensor(shape, allTypes)
		if err != nil {
			return nil, err
		}
		defer typeTensor.Destroy()
	}

	// Prepare inputs/outputs
	inputValues := make([]onnx.Value, 0, len(c.inputNames))
	for _, name := range c.inputNames {
		switch strings.ToLower(name) {
		case "input_ids":
			inputValues = append(inputValues, idTensor)
		case "attention_mask":
			inputValues = append(inputValues, maskTensor)
		case "token_type_ids":
			if typeTensor != nil {
				inputValues = append(inputValues, typeTensor)
			}
		}
	}

	outputValues := make([]onnx.Value, len(c.outputNames))
	err = c.session.Run(inputValues, outputValues)
	defer func() {
		for _, v := range outputValues {
			if v != nil {
				v.Destroy()
			}
		}
	}()
	if err != nil {
		return nil, err
	}

	if actualCount > 1 || time.Since(gpuStart) > 200*time.Millisecond {
		log.Printf("GPU Inference: %dms | shape:[%d x %d] (cap:%d, %d%% eff) | Queue:{Tok:%d, GPU:%d}",
			time.Since(gpuStart).Milliseconds(), batchSize, batchSeqLen, configuredBatch, efficiency, len(c.tokenChan), len(c.collectorChan))
	}

	// Post-process batch
	tensor, ok := outputValues[0].(*onnx.Tensor[float32])
	if !ok {
		return nil, fmt.Errorf("unexpected output tensor type")
	}

	rawData := tensor.GetData()
	outShape := tensor.GetShape()

	results := make([][]float32, actualCount)

	if len(outShape) == 2 {
		hidden := int(outShape[1])
		for i := 0; i < actualCount; i++ {
			vec := make([]float32, hidden)
			copy(vec, rawData[i*hidden:(i+1)*hidden])
			normalizeVector(vec)
			results[i] = vec
		}
	} else if len(outShape) == 3 {
		seqLen := int(outShape[1])
		hidden := int(outShape[2])
		for i := 0; i < actualCount; i++ {
			rowMask := make([]int, seqLen)
			base := i * batchSeqLen
			for j := 0; j < seqLen && j < batchSeqLen; j++ {
				rowMask[j] = int(allMasks[base+j])
			}

			rowOutput := rawData[i*seqLen*hidden : (i+1)*seqLen*hidden]
			vec, err := postProcessSingleEmbedding(rowOutput, seqLen, hidden, rowMask)
			if err != nil {
				return nil, err
			}
			normalizeVector(vec)
			results[i] = vec
		}
	} else {
		return nil, fmt.Errorf("unsupported output shape: %v", outShape)
	}

	return results[:actualCount], nil
}

func roundUpBatchBucket(actualCount, maxBatch int) int {
	if actualCount <= 1 {
		return 1
	}
	for _, b := range []int{4, 8, 16, 32, 64} {
		if actualCount <= b {
			if maxBatch > 0 && b > maxBatch {
				return maxBatch
			}
			return b
		}
	}
	if maxBatch > 0 && actualCount > maxBatch {
		return maxBatch
	}
	return actualCount
}

func roundUpSeqBucket(seqLen, maxSeqLen int) int {
	if maxSeqLen <= 0 {
		maxSeqLen = 512
	}
	if seqLen >= maxSeqLen {
		return maxSeqLen
	}
	// Strictly power-of-2 buckets: non-power-of-2 buckets like 384 measured ~166ms
	// on DirectML (virtually identical to 512 at ~169ms) while adding shape-switch overhead.
	// Extended up to 8192 so custom long-context models (1024/2048/8192) step smoothly
	// instead of jumping straight from 512 to maxSeqLen.
	for _, b := range []int{32, 64, 128, 256, 512, 1024, 2048, 4096, 8192} {
		if seqLen <= b {
			if b > maxSeqLen {
				return maxSeqLen
			}
			return b
		}
	}
	return maxSeqLen
}

func postProcessSingleEmbedding(data []float32, seqLen, hidden int, attMask []int) ([]float32, error) {
	result := make([]float32, hidden)
	var count float32
	for i := 0; i < seqLen && i < len(attMask); i++ {
		if attMask[i] == 0 {
			continue
		}
		start := i * hidden
		for j := 0; j < hidden; j++ {
			result[j] += data[start+j]
		}
		count++
	}
	if count == 0 {
		count = 1
	}
	scale := 1 / count
	for i := range result {
		result[i] *= scale
	}
	return result, nil
}

func newONNXSessionWithBestProvider(modelPath string, inputNames, outputNames []string) (*onnx.DynamicAdvancedSession, error) {
	options, err := onnx.NewSessionOptions()
	if err != nil {
		return nil, fmt.Errorf("failed to create session options: %w", err)
	}
	defer options.Destroy()

	// Use Basic optimization for GPU (node fusion) to minimize the buffer count
	// Impostiamo il livello di ottimizzazione massimo per massimizzare la fusione dei nodi e ridurre i buffer intermedi.
	options.SetGraphOptimizationLevel(onnx.GraphOptimizationLevelEnableAll)

	// Disable MemPattern on DirectML: benchmarked faster on RTX 3060 (78ms vs 83ms on 8x256,
	// 147ms vs 158ms on 4x512) and eliminates multi-shape pattern recalculation spikes (700-828ms)
	// when alternating between 256, 384, and 512 buckets during reindex.
	if GetActiveExecutionProvider() == "DirectML" {
		options.SetMemPattern(false)
	} else {
		options.SetMemPattern(true)
	}

	// Use Sequential execution to minimize concurrent activation buffers
	options.SetExecutionMode(onnx.ExecutionModeSequential)

	// Enable DirectML to use device allocator for initializers to reduce host->device copies
	options.AddSessionConfigEntry("session.use_device_allocator_for_initializers", "1")

	// Disable ONNX Runtime thread-pool spin-waiting so idle sessions consume 0% CPU.
	options.AddSessionConfigEntry("session.intra_op.allow_spinning", "0")
	options.AddSessionConfigEntry("session.inter_op.allow_spinning", "0")

	// Detect if we are using a GPU provider
	isGPU := GetActiveExecutionProvider() != "CPU"

	// Limit internal thread pool so CPU-only PCs stay responsive
	numThreads := runtime.NumCPU() / 2
	if numThreads < 1 {
		numThreads = 1
	}
	if numThreads > 4 {
		numThreads = 4
	}
	if isGPU {
		// For GPU, minimal threads reduce the DirectML workspace/arenas
		numThreads = 1
	}
	options.SetIntraOpNumThreads(numThreads)
	// Set Inter-Op threads to 1 for GPU stability and less memory overhead
	options.SetInterOpNumThreads(1)

	// Try to append specialized execution providers.
	// We use the globally detected execution provider.
	if GetActiveExecutionProvider() == "CoreML" {
		options.AppendExecutionProviderCoreMLV2(nil)
	} else if GetActiveExecutionProvider() == "DirectML" {
		options.AppendExecutionProviderDirectML(DetectBestDirectMLDeviceID())
	} else if GetActiveExecutionProvider() == "CUDA" {
		cudaOpts, err := onnx.NewCUDAProviderOptions()
		if err == nil {
			defer cudaOpts.Destroy()
			options.AppendExecutionProviderCUDA(cudaOpts)
		}
	}

	session, err := onnx.NewDynamicAdvancedSession(modelPath, inputNames, outputNames, options)
	if err != nil {
		return nil, fmt.Errorf("failed to create ONNX session: %w", err)
	}

	log.Printf("GPU Cache: ONNX session created (%s) for %s", GetActiveExecutionProvider(), modelPath)
	return session, nil
}

func detectBestExecutionProvider() {
	options, err := onnx.NewSessionOptions()
	if err != nil {
		return
	}
	defer options.Destroy()

	if runtime.GOOS == "darwin" {
		if err := options.AppendExecutionProviderCoreMLV2(nil); err == nil {
			log.Printf("DEBUG: CoreML execution provider detected")
			activeExecutionProvider = "CoreML"
			return
		}
	}

	// Prefer CUDA over DirectML when CUDA provider library is actually present
	// (avoids noisy C++ stderr errors on DirectML-only installs).
	if hasCUDAProviderLibrary() {
		cudaOpts, err := onnx.NewCUDAProviderOptions()
		if err == nil {
			defer cudaOpts.Destroy()
			if err := options.AppendExecutionProviderCUDA(cudaOpts); err == nil {
				log.Printf("DEBUG: CUDA execution provider detected")
				activeExecutionProvider = "CUDA"
				return
			}
		}
	}

	if runtime.GOOS == "windows" {
		devID := DetectBestDirectMLDeviceID()
		if err := options.AppendExecutionProviderDirectML(devID); err == nil {
			log.Printf("DEBUG: DirectML execution provider detected (device %d)", devID)
			activeExecutionProvider = "DirectML"
			return
		}
	}

	activeExecutionProvider = "CPU"
	log.Printf("DEBUG: CPU execution provider detected")
}

func hasCUDAProviderLibrary() bool {
	libPath := strings.TrimSpace(activeSharedLibraryPath)
	if libPath == "" {
		libPath = strings.TrimSpace(onnxSharedLibraryPath)
	}
	if libPath == "" {
		return true // Let ORT search system paths
	}
	dir := libPath
	if idx := strings.LastIndexAny(libPath, `/\`); idx >= 0 {
		dir = libPath[:idx]
	}
	providerName := "libonnxruntime_providers_cuda.so"
	if runtime.GOOS == "windows" {
		providerName = "onnxruntime_providers_cuda.dll"
	} else if runtime.GOOS == "darwin" {
		return false
	}
	_, err := os.Stat(dir + string(os.PathSeparator) + providerName)
	return err == nil
}

func ensureONNXRuntimeInitialized() error {
	onnxRuntimeInitOnce.Do(func() {
		trimmed := strings.TrimSpace(onnxSharedLibraryPath)
		if trimmed != "" {
			log.Printf("DEBUG: Setting ONNX shared library path to: %s", trimmed)
			onnx.SetSharedLibraryPath(trimmed)
		} else {
			log.Printf("DEBUG: No custom ONNX shared library path set. Using default search strategy.")
		}

		onnxRuntimeInitErr = onnx.InitializeEnvironment()
		if onnxRuntimeInitErr != nil {
			log.Printf("ERROR: ONNX Runtime initialization failed: %v", onnxRuntimeInitErr)
		} else {
			activeSharedLibraryPath = onnxSharedLibraryPath
			log.Printf("DEBUG: ONNX Runtime environment initialized successfully.")
			detectBestExecutionProvider()
		}
	})
	return onnxRuntimeInitErr
}

// ConfigureSharedLibraryPath sets the desired ONNX Runtime shared library path to be used on initialization.
func ConfigureSharedLibraryPath(path string) {
	onnxSharedLibraryPath = strings.TrimSpace(path)
}

// ActiveSharedLibraryPath returns the ONNX Runtime shared library path currently in use.
func ActiveSharedLibraryPath() string {
	return strings.TrimSpace(activeSharedLibraryPath)
}

// GetActiveExecutionProvider returns the name of the execution provider currently in use.
func GetActiveExecutionProvider() string {
	return activeExecutionProvider
}

// IsONNXRuntimeInstalled checks if the shared library exists without loading it.
func IsONNXRuntimeInstalled() bool {
	path := strings.TrimSpace(onnxSharedLibraryPath)
	if path != "" {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return true
		}
		return false
	}

	available, err := CheckONNXRuntimeAvailability()
	return err == nil && available
}

// CheckONNXRuntimeAvailability reports whether the ONNX runtime shared library
// can be loaded in the current process. The detection result is memoized, so
// subsequent calls return immediately without touching the runtime again.
func CheckONNXRuntimeAvailability() (bool, error) {
	if err := ensureONNXRuntimeInitialized(); err != nil {
		return false, err
	}
	return true, nil
}

func hasTokenTypeInput(inputNames []string) bool {
	for _, name := range inputNames {
		if strings.EqualFold(name, "token_type_ids") {
			return true
		}
	}
	return false
}

func toInt64(values []int, maxLen int) []int64 {
	out := make([]int64, maxLen)
	for i := 0; i < maxLen && i < len(values); i++ {
		out[i] = int64(values[i])
	}
	return out
}

func clampSlice(values []int, maxLen int) []int {
	if len(values) >= maxLen {
		return values[:maxLen]
	}
	out := make([]int, maxLen)
	copy(out, values)
	return out
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

func sanitizeTokenizerInput(s string, maxChars int) string {
	// Pre-truncate very large chunks before BPE tokenization (pure Go tokenizer).
	// A 512-token sequence is ~2000-2500 chars; capping at maxSeqLen*6 (e.g. 3072 chars)
	// avoids wasting seconds tokenizing 10KB+ chunks whose tail is discarded anyway.
	if maxChars > 0 && len(s) > maxChars {
		// Walk back to a valid UTF-8 rune boundary
		cut := maxChars
		for cut > 0 && (s[cut]&0xC0) == 0x80 {
			cut--
		}
		s = s[:cut]
	}

	// sugarme/tokenizer has a bug in offset mapping when strings have trailing newlines
	// or CRLF sequences that get normalized to LF (or vice versa) in a way that breaks
	// the internal range calculation.
	if strings.Contains(s, "\r") {
		s = strings.ReplaceAll(s, "\r\n", "\n")
		s = strings.ReplaceAll(s, "\r", "\n")
	}

	s = strings.TrimSpace(s)

	// Adding a trailing space is a common workaround for tokenizers that crash
	// when the last token ends exactly at the string boundary with certain normalizers.
	if s != "" && !strings.HasSuffix(s, " ") {
		return s + " "
	}
	return s
}

func normalizeVector(vec []float32) {
	var sum float64
	for _, v := range vec {
		sum += float64(v * v)
	}
	if sum == 0 {
		return
	}
	norm := float32(1 / math.Sqrt(sum))
	for i := range vec {
		vec[i] *= norm
	}
}

func (c *ONNXEmbeddingClient) normalizeEncoding(enc *tokenizer.Encoding) {
	if enc == nil {
		return
	}
	targetLen := len(enc.Ids)
	if targetLen == 0 {
		return
	}

	enc.TypeIds = padOrTrimInt(enc.TypeIds, targetLen, c.padTypeID)
	enc.Tokens = padOrTrimString(enc.Tokens, targetLen, c.padToken)
	enc.SpecialTokenMask = padOrTrimInt(enc.SpecialTokenMask, targetLen, 0)
	enc.AttentionMask = padOrTrimInt(enc.AttentionMask, targetLen, 1)
	enc.Offsets = padOrTrimOffsets(enc.Offsets, targetLen)
	enc.Words = padOrTrimInt(enc.Words, targetLen, -1)
}

func padOrTrimInt(values []int, targetLen int, fill int) []int {
	if len(values) == targetLen {
		return values
	}
	out := make([]int, targetLen)
	if len(values) > targetLen {
		copy(out, values[:targetLen])
		return out
	}
	copy(out, values)
	for i := len(values); i < targetLen; i++ {
		out[i] = fill
	}
	return out
}

func padOrTrimString(values []string, targetLen int, fill string) []string {
	if len(values) == targetLen {
		return values
	}
	out := make([]string, targetLen)
	if len(values) > targetLen {
		copy(out, values[:targetLen])
		return out
	}
	copy(out, values)
	for i := len(values); i < targetLen; i++ {
		out[i] = fill
	}
	return out
}

func padOrTrimOffsets(values [][]int, targetLen int) [][]int {
	if len(values) == targetLen {
		return values
	}
	out := make([][]int, targetLen)
	if len(values) > targetLen {
		copy(out, values[:targetLen])
		return out
	}
	copy(out, values)
	for i := len(values); i < targetLen; i++ {
		out[i] = []int{0, 0}
	}
	return out
}
