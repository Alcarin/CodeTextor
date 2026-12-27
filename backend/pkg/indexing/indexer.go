package indexing

import (
	"CodeTextor/backend/internal/chunker"
	"CodeTextor/backend/pkg/outline"
	"CodeTextor/backend/internal/store"
	"CodeTextor/backend/pkg/embedding"
	"CodeTextor/backend/pkg/models"
	"CodeTextor/backend/pkg/utils"
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/fsnotify/fsnotify"
)

// ClientProvider lazily acquires a ref-counted EmbeddingClient (and transparently
// recovers if Eco-Mode or multi-model eviction unloaded a previously idle client).
// Callers MUST invoke release() once the embedding call returns.
type ClientProvider func(ctx context.Context) (client embedding.EmbeddingClient, release func(), err error)

// WorkloadHooks integrates the Indexer with a global EmbeddingCoordinator FSM
// so bulk scans, incremental watcher updates, and cooperative preemption stay synchronized.
type WorkloadHooks struct {
	OnBulkStart        func(projectID, modelID string)
	OnBulkEnd          func(projectID string)
	OnIncrementalStart func(projectID, modelID string)
	OnIncrementalEnd   func(projectID string)
	WaitIfPaused       func(ctx context.Context, modelID string) error
}

// Indexer is responsible for indexing a single project.
type Indexer struct {
	project          *models.Project
	progress         *models.IndexingProgress
	stopChan         chan struct{}
	ctx              context.Context
	cancel           context.CancelFunc
	watcher          *fsnotify.Watcher
	semaphore        chan struct{}
	clientProvider   ClientProvider
	WorkloadHooks    *WorkloadHooks
	vectorStore      *store.VectorStore
	semanticChunker  *chunker.SemanticChunker
	chunkConfig      chunker.ChunkConfig
	debounceMu       sync.Mutex
	debounceTimers   map[string]*time.Timer
	debounceDelay    time.Duration
	eventEmitter     func(string, interface{})
	embeddingModelID string
	isInitialScan    bool
	
	// Callbacks for external components
	OnInitialScanComplete func()
	OnFileIndexed         func(filePath string)

	dbWriteMu      sync.Mutex // Serializes writes to the single-writer SQLite DB
	progressMu     sync.RWMutex // Protects access to non-atomic progress fields
	lastStatusEmit atomic.Int64 // UnixNano of last throttled UI status event during bulk scan

	pauseMu        sync.Mutex
	paused         bool
	pauseResume    chan struct{}
	prePauseStatus models.IndexingStatus
}

// embeddingTask holds pre-processed file data ready for GPU embedding.
type embeddingTask struct {
	filePath     string
	absPath      string
	dbChunks     []*models.Chunk
	dbSymbols    []*models.Symbol
	dbUsages     []*models.SymbolUsage
	outlineNodes []*models.OutlineNode
	rawChunks    []string // Only chunks that actually need new embeddings
	embedIndices []int    // Maps rawChunks[k] -> dbChunks[embedIndices[k]]
	budgetCost   int      // Chunk-budget tokens acquired while queued/embedding
	fileRecord   *models.File
	storeOutline bool
	isNewFile    bool
	embeddings   [][]float32 // Filled after GPU stage
}

// chunkBudgetGate enforces bounded chunk-based backpressure between CPU parsing
// and GPU wave embedding so memory stays flat across both tiny (2-chunk) and
// monolithic (500-chunk) files without ever deadlocking.
type chunkBudgetGate struct {
	mu       sync.Mutex
	inFlight int
	max      int
	notify   chan struct{}
}

func newChunkBudgetGate(maxChunks int) *chunkBudgetGate {
	if maxChunks < 1 {
		maxChunks = 256
	}
	return &chunkBudgetGate{
		max:    maxChunks,
		notify: make(chan struct{}, 1),
	}
}

func (g *chunkBudgetGate) Acquire(ctx context.Context, chunks int) (int, error) {
	if chunks <= 0 {
		return 0, nil
	}
	want := chunks
	if want > g.max {
		// Monolithic files larger than max acquire the full budget once inFlight drains,
		// preventing deadlock while pausing sibling CPU workers.
		want = g.max
	}
	for {
		g.mu.Lock()
		if g.inFlight == 0 || g.inFlight+want <= g.max {
			g.inFlight += want
			g.mu.Unlock()
			return want, nil
		}
		g.mu.Unlock()

		select {
		case <-g.notify:
		case <-ctx.Done():
			return 0, ctx.Err()
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func (g *chunkBudgetGate) Release(cost int) {
	if cost <= 0 {
		return
	}
	g.mu.Lock()
	g.inFlight -= cost
	if g.inFlight < 0 {
		g.inFlight = 0
	}
	g.mu.Unlock()
	select {
	case g.notify <- struct{}{}:
	default:
	}
}

// NewIndexer creates a new Indexer for a project.
func NewIndexer(project *models.Project, vectorStore *store.VectorStore, clientProvider ClientProvider, eventEmitter func(string, interface{})) (*Indexer, error) {
	ctx, cancel := context.WithCancel(context.Background())

	chunkConfig := ResolveEffectiveChunkConfig(project.Config)

	if clientProvider == nil {
		cancel()
		return nil, fmt.Errorf("embedding client provider is required for project %s", project.ID)
	}

	modelID := strings.TrimSpace(project.Config.EmbeddingModel)
	if modelID == "" && project.Config.EmbeddingModelInfo != nil {
		modelID = project.Config.EmbeddingModelInfo.ID
	}
	if modelID == "" {
		modelID = "unknown"
	}

	concurrencyLimit := runtime.NumCPU()
	if concurrencyLimit < 2 {
		concurrencyLimit = 2
	}

	log.Printf("[%s] Indexer chunk config: min=%d max=%d tokens (model=%s)", project.Name, chunkConfig.MinChunkSize, chunkConfig.MaxChunkSize, modelID)

	return &Indexer{
		project:          project,
		progress:         &models.IndexingProgress{Status: models.IndexingStatusIdle},
		stopChan:         make(chan struct{}),
		ctx:              ctx,
		cancel:           cancel,
		semaphore:        make(chan struct{}, concurrencyLimit),
		clientProvider:   clientProvider,
		vectorStore:      vectorStore,
		semanticChunker:  chunker.NewSemanticChunker(chunkConfig),
		chunkConfig:      chunkConfig,
		debounceTimers:   make(map[string]*time.Timer),
		debounceDelay:    2 * time.Second,
		eventEmitter:     eventEmitter,
		embeddingModelID: modelID,
	}, nil
}

// generateEmbeddings lazily acquires a ref-counted EmbeddingClient and retries once
// if the client was concurrently closed by Eco-Mode idle eviction.
func (i *Indexer) generateEmbeddings(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return [][]float32{}, nil
	}

	callOnce := func() ([][]float32, bool, error) {
		client, release, err := i.clientProvider(ctx)
		if err != nil {
			return nil, false, err
		}
		if release != nil {
			defer release()
		}
		embeddings, err := client.GenerateEmbeddings(ctx, texts)
		return embeddings, client.IsClosed(), err
	}

	embeddings, wasClosed, err := callOnce()
	if err != nil && wasClosed && ctx.Err() == nil {
		log.Printf("[%s] Embedding client was unloaded (Eco-Mode), reacquiring client and retrying...", i.project.Name)
		embeddings, _, err = callOnce()
	}
	return embeddings, err
}

func (i *Indexer) setProgressStatus(status models.IndexingStatus) {
	i.progressMu.Lock()
	i.progress.Status = status
	i.progressMu.Unlock()
	i.emitStatusUpdate()
}

func (i *Indexer) setProgressCurrentFile(filePath string) {
	i.progressMu.Lock()
	defer i.progressMu.Unlock()
	i.progress.CurrentFile = filePath
}

func (i *Indexer) setLinkingProgress(processed, total int32) {
	atomic.StoreInt32(&i.progress.LinkingProcessed, processed)
	atomic.StoreInt32(&i.progress.LinkingTotal, total)
	i.emitStatusUpdate()
}

func (i *Indexer) setProgressError(err string) {
	i.progressMu.Lock()
	i.progress.Error = err
	i.progressMu.Unlock()
	i.emitStatusUpdate()
}

func (i *Indexer) GetProgress() models.IndexingProgress {
	i.progressMu.RLock()
	defer i.progressMu.RUnlock()
	
	return models.IndexingProgress{
		TotalFiles:       atomic.LoadInt32(&i.progress.TotalFiles),
		ProcessedFiles:   atomic.LoadInt32(&i.progress.ProcessedFiles),
		LinkingTotal:     atomic.LoadInt32(&i.progress.LinkingTotal),
		LinkingProcessed: atomic.LoadInt32(&i.progress.LinkingProcessed),
		CurrentFile:      i.progress.CurrentFile,
		Status:           i.progress.Status,
		Error:            i.progress.Error,
	}
}

// Run executes the 3-stage decoupled indexing pipeline:
//   Stage 0: File Scanner (1 goroutine) → fileChan
//   Stage 1: CPU Worker Pool (2–4 goroutines) → parse, chunk, deduplicate → embedChan (bounded 12 files)
//            (files with 0 uncached chunks bypass embedChan and go directly to dbWriteChan)
//   Stage 2: Wave Collector (1 goroutine) → aggregates chunks across multiple files into one wave,
//            honors cooperative coordinator pauses, embeds with file-by-file fallback on error → dbWriteChan
//   Stage 3: DB Writer (1 goroutine) → serialized SQLite writes
func (i *Indexer) Run(filePreviews []*models.FilePreview) {
	scanStart := time.Now()
	var totalChunksEmbedded atomic.Int64
	i.isInitialScan = true
	i.setProgressStatus(models.IndexingStatusIndexing)

	if i.WorkloadHooks != nil && i.WorkloadHooks.OnBulkStart != nil {
		i.WorkloadHooks.OnBulkStart(i.project.ID, i.embeddingModelID)
	}
	bulkEnded := false
	endBulk := func() {
		if !bulkEnded {
			bulkEnded = true
			if i.WorkloadHooks != nil && i.WorkloadHooks.OnBulkEnd != nil {
				i.WorkloadHooks.OnBulkEnd(i.project.ID)
			}
		}
	}
	defer endBulk()

	totalCount := int32(len(filePreviews))
	atomic.StoreInt32(&i.progress.TotalFiles, totalCount)
	atomic.StoreInt32(&i.progress.ProcessedFiles, 0)
	i.setProgressCurrentFile("")
	i.setProgressError("")

	// Synchronize with project model and persist progress counters only (never overwrite config_json)
	i.project.ExpectedFiles = totalCount
	i.project.ProcessedFiles = 0
	if err := i.vectorStore.UpdateProjectProgress(i.project.ID, totalCount, 0); err != nil {
		log.Printf("[%s] Warning: failed to persist initial indexing progress: %v", i.project.Name, err)
	}

	log.Printf("Starting indexing for project %s: %d files to process", i.project.Name, len(filePreviews))

	// Clean up artifacts for files that no longer exist.
	i.cleanupRemovedFiles(filePreviews)

	// Cap CPU workers to avoid saturating the user's machine during background/auto indexing
	cpuWorkers := runtime.NumCPU() / 2
	if cpuWorkers < 1 {
		cpuWorkers = 1
	}
	if cpuWorkers > 4 {
		cpuWorkers = 4
	}

	// Stage 0: File Scanner — feeds fileChan with bounded buffer
	fileChan := make(chan *models.FilePreview, cpuWorkers*2)
	go func() {
		defer close(fileChan)
		for _, file := range filePreviews {
			if !i.waitIfPaused() {
				return
			}
			select {
			case fileChan <- file:
			case <-i.ctx.Done():
				return
			}
		}
	}()

	// Stage 3: DB Writer — single goroutine serializes SQLite writes
	dbWriteChan := make(chan *embeddingTask, 16)
	var dbWriterWg sync.WaitGroup
	dbWriterWg.Add(1)
	go func() {
		defer dbWriterWg.Done()
		for task := range dbWriteChan {
			if !i.waitIfPaused() {
				return
			}
			i.persistTask(task)

			// Periodically persist progress counters to DB (every 10 files)
			processed := atomic.LoadInt32(&i.progress.ProcessedFiles)
			if processed > 0 && processed%10 == 0 {
				_ = i.vectorStore.UpdateProjectProgress(i.project.ID, totalCount, processed)
			}
		}
	}()

	// Chunk-budget backpressure between CPU parsing and GPU wave embedding:
	// allows up to ~128 small files to pack into full 128-chunk waves while
	// capping memory cleanly on monolithic 500-chunk files.
	const maxBufferedChunks = 256
	const maxWaveChunks = 128
	const maxWaveFiles = 64
	chunkGate := newChunkBudgetGate(maxBufferedChunks)
	embedChan := make(chan *embeddingTask, 128)

	// Stage 2: Double-Buffered Wave Collectors (2 goroutines) — while Wave A is
	// executing on the GPU, Wave B is already submitted and being tokenized on CPU,
	// eliminating zero-GPU valleys between waves.
	var waveWg sync.WaitGroup
	const waveWorkers = 2
	for w := 0; w < waveWorkers; w++ {
		waveWg.Add(1)
		go func() {
			defer waveWg.Done()

			sendToDB := func(t *embeddingTask) {
				chunkGate.Release(t.budgetCost)
				t.budgetCost = 0
				select {
				case dbWriteChan <- t:
				case <-i.ctx.Done():
					atomic.AddInt32(&i.progress.ProcessedFiles, 1)
				}
			}
			dropTask := func(t *embeddingTask) {
				chunkGate.Release(t.budgetCost)
				t.budgetCost = 0
				atomic.AddInt32(&i.progress.ProcessedFiles, 1)
			}

			for {
				first, ok := <-embedChan
				if !ok {
					return
				}
				if i.ctx.Err() != nil {
					dropTask(first)
					continue
				}

				wave := []*embeddingTask{first}
				totalChunks := len(first.rawChunks)

				// Non-blocking drain of additional parsed files already ready in embedChan
				// up to maxWaveChunks so small files pack into full, low-switch waves.
				for len(wave) < maxWaveFiles && totalChunks < maxWaveChunks {
					select {
					case next, ok := <-embedChan:
						if !ok {
							goto dispatchWave
						}
						wave = append(wave, next)
						totalChunks += len(next.rawChunks)
					default:
						goto dispatchWave
					}
				}

			dispatchWave:
				// User-initiated pause check
				if !i.waitIfPaused() {
					for _, t := range wave {
						dropTask(t)
					}
					continue
				}
				// Cooperative pause check (e.g. high-priority Search needs a model swap on a 1-slot GPU)
				if i.WorkloadHooks != nil && i.WorkloadHooks.WaitIfPaused != nil {
					if err := i.WorkloadHooks.WaitIfPaused(i.ctx, i.embeddingModelID); err != nil {
						for _, t := range wave {
							dropTask(t)
						}
						continue
					}
				}

				// Combine chunks across all files in this wave
				combined := make([]string, 0, totalChunks)
				for _, t := range wave {
					combined = append(combined, t.rawChunks...)
				}
				i.setProgressCurrentFile(wave[len(wave)-1].filePath)

				gpuStart := time.Now()
				embeddings, err := i.generateEmbeddings(i.ctx, combined)
				if err == nil && len(embeddings) == len(combined) {
					totalChunksEmbedded.Add(int64(len(combined)))
					offset := 0
					for _, t := range wave {
						n := len(t.rawChunks)
						t.embeddings = embeddings[offset : offset+n]
						offset += n
						sendToDB(t)
					}
					if len(wave) > 1 {
						log.Printf("[%s] Wave embedded %d files (%d chunks) in %s",
							i.project.Name, len(wave), len(combined), time.Since(gpuStart).Round(time.Millisecond))
					}
					continue
				}

				// Blast-radius isolation: if a multi-file wave failed, retry file-by-file
				// so a single malformed file never fails healthy sibling files.
				if len(wave) == 1 || i.ctx.Err() != nil {
					log.Printf("[%s] Failed to generate embeddings for %s: %v", i.project.Name, wave[0].filePath, err)
					for _, t := range wave {
						dropTask(t)
					}
					continue
				}

				log.Printf("[%s] Wave of %d files failed (%v); retrying file-by-file for isolation", i.project.Name, len(wave), err)
				for _, t := range wave {
					if i.ctx.Err() != nil {
						dropTask(t)
						continue
					}
					fileEmbeds, fileErr := i.generateEmbeddings(i.ctx, t.rawChunks)
					if fileErr != nil {
						log.Printf("[%s] Failed to generate embeddings for %s: %v", i.project.Name, t.filePath, fileErr)
						dropTask(t)
						continue
					}
					totalChunksEmbedded.Add(int64(len(t.rawChunks)))
					t.embeddings = fileEmbeds
					sendToDB(t)
				}
			}
		}()
	}

	// Stage 1: CPU Worker Pool — parse, chunk, deduplicate (bounded by chunkGate)
	var cpuWg sync.WaitGroup
	for w := 0; w < cpuWorkers; w++ {
		cpuWg.Add(1)
		go func() {
			defer cpuWg.Done()
			for file := range fileChan {
				if i.ctx.Err() != nil {
					atomic.AddInt32(&i.progress.ProcessedFiles, 1)
					continue
				}

				task := i.buildEmbeddingTask(file, true)
				if task == nil {
					atomic.AddInt32(&i.progress.ProcessedFiles, 1)
					continue
				}

				// 100% deduplicated file (0 new chunks) bypasses embedChan straight to DB Writer
				if len(task.rawChunks) == 0 {
					select {
					case dbWriteChan <- task:
					case <-i.ctx.Done():
						atomic.AddInt32(&i.progress.ProcessedFiles, 1)
					}
					continue
				}

				cost, err := chunkGate.Acquire(i.ctx, len(task.rawChunks))
				if err != nil {
					atomic.AddInt32(&i.progress.ProcessedFiles, 1)
					continue
				}
				task.budgetCost = cost

				select {
				case embedChan <- task:
				case <-i.ctx.Done():
					chunkGate.Release(cost)
					atomic.AddInt32(&i.progress.ProcessedFiles, 1)
				}
			}
		}()
	}

	// Wait for CPU workers → close embedChan → wait for Wave Collector → close DB Writer
	cpuWg.Wait()
	close(embedChan)
	waveWg.Wait()
	close(dbWriteChan)
	dbWriterWg.Wait()

	if i.ctx.Err() != nil {
		return
	}

	i.isInitialScan = false
	endBulk()

	scanElapsed := time.Since(scanStart)
	embeddedChunks := totalChunksEmbedded.Load()
	chunksPerSec := 0.0
	if scanElapsed.Seconds() > 0 {
		chunksPerSec = float64(embeddedChunks) / scanElapsed.Seconds()
	}
	if errMsg := i.getProgressError(); errMsg != "" {
		log.Printf("[%s] Initial scan complete in %s. Processed: %d files, Embedded: %d chunks (%.1f chunks/s), Errors: %v",
			i.project.Name, scanElapsed.Round(time.Millisecond), atomic.LoadInt32(&i.progress.ProcessedFiles), embeddedChunks, chunksPerSec, errMsg)
	} else {
		log.Printf("[%s] Initial scan complete in %s. Processed: %d files, Embedded: %d chunks (%.1f chunks/s)",
			i.project.Name, scanElapsed.Round(time.Millisecond), atomic.LoadInt32(&i.progress.ProcessedFiles), embeddedChunks, chunksPerSec)
	}

	if i.OnInitialScanComplete != nil {
		i.setProgressStatus(models.IndexingStatusLinking)
		i.OnInitialScanComplete()
		atomic.StoreInt32(&i.progress.LinkingProcessed, 0)
		atomic.StoreInt32(&i.progress.LinkingTotal, 0)
	}

	if i.project.Config.ContinuousIndexing {
		log.Printf("[%s] Starting file watcher for continuous indexing...", i.project.Name)
		i.startWatcher()
	} else {
		// Final progress persistence for manual indexing
		processed := atomic.LoadInt32(&i.progress.ProcessedFiles)
		i.project.ProcessedFiles = processed
		if err := i.vectorStore.UpdateProjectProgress(i.project.ID, i.project.ExpectedFiles, processed); err != nil {
			log.Printf("[%s] Warning: failed to persist final indexing progress: %v", i.project.Name, err)
		}
		i.setProgressStatus(models.IndexingStatusCompleted)
	}
}

func (i *Indexer) startWatcher() {
	log.Printf("Entering Continuous Indexing (File Watcher) mode for project %s", i.project.Name)
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Printf("Failed to create file watcher: %v", err)
		i.setProgressStatus(models.IndexingStatusIdle)
		return
	}
	i.watcher = watcher
	defer i.watcher.Close()

	// Transition to Idle as soon as indexing/linking completes so the UI doesn't stay
	// stuck on "Indexing" while registering subdirectories on large repositories.
	i.setProgressStatus(models.IndexingStatusIdle)

	includePaths := resolveIncludePaths(i.project.Config.RootPath, i.project.Config.IncludePaths)
	for _, path := range includePaths {
		filepath.WalkDir(path, func(p string, d os.DirEntry, err error) error {
			if err == nil && d.IsDir() {
				if !utils.ShouldSkipPath(i.project.Config.RootPath, p, i.project.Config.ExcludePatterns, i.project.Config.AutoExcludeHidden) {
					_ = i.watcher.Add(p)
				} else {
					return filepath.SkipDir
				}
			}
			return nil
		})
	}

	for {
		select {
		case <-i.ctx.Done():
			return
		case event, ok := <-i.watcher.Events:
			if !ok { return }
			if event.Has(fsnotify.Write) || event.Has(fsnotify.Create) {
				if !utils.ShouldSkipPath(i.project.Config.RootPath, event.Name, i.project.Config.ExcludePatterns, i.project.Config.AutoExcludeHidden) {
					if info, err := os.Stat(event.Name); err == nil {
						if info.IsDir() {
							i.watchDirectoryRecursive(event.Name, true)
						} else if i.semanticChunker.IsSupported(event.Name) {
							i.debounceFileUpdate(event.Name)
						}
					}
				}
			} else if event.Has(fsnotify.Remove) || event.Has(fsnotify.Rename) {
				// On Windows, atomic saves (write temp -> rename over target) can emit Rename
				// while the target file still exists on disk. Treat existing files as updates.
				if info, err := os.Stat(event.Name); err == nil && !info.IsDir() {
					if !utils.ShouldSkipPath(i.project.Config.RootPath, event.Name, i.project.Config.ExcludePatterns, i.project.Config.AutoExcludeHidden) && i.semanticChunker.IsSupported(event.Name) {
						i.debounceFileUpdate(event.Name)
					}
				} else {
					i.cancelDebounceTimer(event.Name)
					i.handleDeletion(event.Name)
				}
			}
		case err, ok := <-i.watcher.Errors:
			if !ok { return }
			log.Printf("Watcher error: %v", err)
		}
	}
}

// persistTask handles the DB write stage for a completed embedding task.
// Called from the dedicated DB writer goroutine (serialized, no lock contention).
func (i *Indexer) persistTask(task *embeddingTask) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[%s] CRITICAL PANIC during DB stage for %s: %v", i.project.Name, task.filePath, r)
			atomic.AddInt32(&i.progress.ProcessedFiles, 1)
		}
	}()

	for idx, emb := range task.embeddings {
		targetIdx := idx
		if idx < len(task.embedIndices) {
			targetIdx = task.embedIndices[idx]
		}
		if targetIdx < len(task.dbChunks) {
			task.dbChunks[targetIdx].Embedding = emb
		}
	}

	// DB Stage: Atomic Transaction (already serialized by dbWriteChan, no mutex needed)
	i.dbWriteMu.Lock()
	isNewActual, err := i.vectorStore.InsertFileTasksInTransaction(
		task.fileRecord,
		task.dbChunks,
		task.dbSymbols,
		task.outlineNodes,
		task.dbUsages,
	)
	i.dbWriteMu.Unlock()

	if err != nil {
		log.Printf("[%s] Failed to persist file %s: %v", i.project.Name, task.filePath, err)
		atomic.AddInt32(&i.progress.ProcessedFiles, 1)
		return
	}

	processed := atomic.LoadInt32(&i.progress.ProcessedFiles)
	if isNewActual || i.isInitialScan {
		processed = atomic.AddInt32(&i.progress.ProcessedFiles, 1)
	}
	total := atomic.LoadInt32(&i.progress.TotalFiles)

	if i.OnFileIndexed != nil && !i.isInitialScan {
		i.OnFileIndexed(task.filePath)
	}
	i.emitFileUpdate(task.filePath)

	percent := 0.0
	if total > 0 {
		percent = float64(processed) / float64(total) * 100
	}
	i.setProgressCurrentFile(task.filePath)
	log.Printf("[%s] Indexed (%d/%d, %.1f%%): %s", i.project.Name, processed, total, percent, task.filePath)
}

func (i *Indexer) getProgressError() string {
	i.progressMu.RLock()
	defer i.progressMu.RUnlock()
	return i.progress.Error
}

// buildEmbeddingTask prepares the CPU-side data for a file (read, parse, chunk).
// Returns nil if the file hasn't changed or can't be processed.
func (i *Indexer) buildEmbeddingTask(file *models.FilePreview, useMtimeFastPath bool) *embeddingTask {
	i.setProgressCurrentFile(file.RelativePath)

	// Fast path (initial bulk scan only): skip disk read and SHA-256 hashing when
	// the file's 1-second modification timestamp matches the last indexed snapshot.
	// Watcher updates always verify the content hash so rapid edits within the same
	// second are never dropped.
	existingFile, err := i.vectorStore.GetFile(file.RelativePath)
	if useMtimeFastPath && err == nil && existingFile != nil && existingFile.LastModified == file.LastModified {
		return nil // Don't increment here, let Run handle it
	}

	sourceRaw, err := os.ReadFile(file.AbsolutePath)
	if err != nil {
		log.Printf("[%s] Error reading %s: %v", i.project.Name, file.AbsolutePath, err)
		return nil
	}

	source := sourceRaw

	fileHash := utils.ComputeHash(source)
	if existingFile != nil && existingFile.Hash == fileHash {
		return nil // Content unchanged (e.g. mtime touched by git checkout)
	}

	var dbChunks []*models.Chunk
	var dbSymbols []*models.Symbol
	var dbUsages []*models.SymbolUsage
	var outlineNodes []*models.OutlineNode

	if i.semanticChunker.IsSupported(file.RelativePath) {
		semanticChunks, parseResult, err := i.semanticChunker.ChunkFileWithResult(file.RelativePath, source)
		if err != nil {
			log.Printf("[%s] Error chunking %s: %v", i.project.Name, file.RelativePath, err)
			return nil // Incremented by Run
		}

		dbChunks = make([]*models.Chunk, len(semanticChunks))
		for idx, chunk := range semanticChunks {
			dbChunks[idx] = &models.Chunk{
				ID:               chunk.ID,
				FilePath:         file.RelativePath,
				Content:          chunk.Content,
				LineStart:        int(chunk.StartLine),
				LineEnd:          int(chunk.EndLine),
				CharStart:        int(chunk.StartByte),
				CharEnd:          int(chunk.EndByte),
				Language:         chunk.Language,
				SymbolName:       chunk.SymbolName,
				SymbolKind:       string(chunk.SymbolKind),
				Parent:           chunk.Parent,
				Signature:        chunk.Signature,
				Visibility:       chunk.Visibility,
				PackageName:      chunk.PackageName,
				DocString:        chunk.DocString,
				TokenCount:       chunk.TokenCount,
				IsCollapsed:      chunk.IsCollapsed,
				SourceCode:       chunk.SourceCode,
				EmbeddingModelID: i.embeddingModelID,
			}
		}

		dbSymbols = make([]*models.Symbol, 0, len(parseResult.Symbols))
		idCounters := make(map[string]int)
		for _, sym := range parseResult.Symbols {
			idKey := fmt.Sprintf("%s:%d:%d:%s", file.RelativePath, sym.StartLine, sym.EndLine, sym.Name)
			idCounters[idKey]++
			dbSymbols = append(dbSymbols, &models.Symbol{
				ID:         utils.GenerateSymbolID(file.RelativePath, sym.StartLine, sym.EndLine, sym.Name, idCounters[idKey]),
				FilePath:   file.RelativePath,
				Name:       sym.Name,
				Kind:       string(sym.Kind),
				Line:       int(sym.StartLine),
				Character:  int(sym.StartByte),
				Parent:     sym.Parent,
				Implements: sym.Implements,
				Language:   sym.Language,
			})
		}

		outlineNodes, _ = outline.BuildOutlineNodes(file.RelativePath, parseResult.Symbols)
		
		symbolLookup := make(map[string][]*models.Symbol)
		for _, ds := range dbSymbols {
			symbolLookup[ds.Name] = append(symbolLookup[ds.Name], ds)
		}

		// Sort candidates by line to allow faster lookup
		for _, candidates := range symbolLookup {
			sort.Slice(candidates, func(i, j int) bool {
				return candidates[i].Line < candidates[j].Line
			})
		}

		for _, u := range parseResult.Usages {
			var callerID string
			if candidates, ok := symbolLookup[u.Caller]; ok {
				// Find the best candidate (the one starting closest but before the usage line)
				for _, cand := range candidates {
					if cand.Line <= int(u.Line) {
						callerID = cand.ID
					} else {
						// Since candidates are sorted, we can stop here
						break
					}
				}
			}
			if callerID == "" {
				callerID = utils.GenerateSymbolID(file.RelativePath, 0, 0, "root", 1)
			}
			
			var targetID string
			if candidates, ok := symbolLookup[u.Name]; ok && len(candidates) == 1 {
				targetID = candidates[0].ID
			}

			dbUsages = append(dbUsages, &models.SymbolUsage{
				FilePath:         file.RelativePath,
				CallerNodeID:     callerID,
				TargetNodeID:     targetID,
				RawTargetName:    u.Name,
				RawTargetContext: u.Context,
				Line:             int(u.Line),
				Column:           int(u.Column),
			})
		}

	} else {
		simpleChunks, _ := utils.ChunkFile(file.AbsolutePath, FallbackTextChunkChars(i.chunkConfig.MaxChunkSize))
		dbChunks = make([]*models.Chunk, len(simpleChunks))
		for idx, chunk := range simpleChunks {
			dbChunks[idx] = &models.Chunk{
				ID:               utils.GenerateSymbolID(file.RelativePath, uint32(chunk.LineStart), uint32(chunk.LineEnd), "chunk", idx+1),
				FilePath:         file.RelativePath,
				Content:          chunk.Content,
				LineStart:        chunk.LineStart,
				LineEnd:          chunk.LineEnd,
				CharStart:        chunk.CharacterStart,
				CharEnd:          chunk.CharacterEnd,
				Language:         "text",
				TokenCount:       chunker.EstimateTokenCount(chunk.Content),
				EmbeddingModelID: i.embeddingModelID,
			}
		}
	}



	// Chunk-level embedding deduplication: if the file was previously indexed with
	// the same embedding model, reuse embeddings for chunks whose content did not change.
	var reusableEmbeddings map[string][]float32
	if existingFile != nil {
		if prevEmbeddings, err := i.vectorStore.GetFileChunkEmbeddings(file.RelativePath, i.embeddingModelID); err == nil && len(prevEmbeddings) > 0 {
			reusableEmbeddings = prevEmbeddings
		}
	}

	passagePrefix := ""
	if i.project.Config.EmbeddingModelInfo != nil {
		passagePrefix = i.project.Config.EmbeddingModelInfo.PassagePrefix
	}

	rawChunks := make([]string, 0, len(dbChunks))
	embedIndices := make([]int, 0, len(dbChunks))
	for idx, chunk := range dbChunks {
		if reusableEmbeddings != nil {
			if prevEmb, ok := reusableEmbeddings[chunk.Content]; ok {
				chunk.Embedding = prevEmb
				continue
			}
		}
		embedIndices = append(embedIndices, idx)
		if passagePrefix != "" {
			rawChunks = append(rawChunks, passagePrefix+chunk.Content)
		} else {
			rawChunks = append(rawChunks, chunk.Content)
		}
	}

	return &embeddingTask{
		filePath:     file.RelativePath,
		absPath:      file.AbsolutePath,
		dbChunks:     dbChunks,
		dbSymbols:    dbSymbols,
		dbUsages:     dbUsages,
		outlineNodes: outlineNodes,
		rawChunks:    rawChunks,
		embedIndices: embedIndices,
		fileRecord: &models.File{
			ID:           utils.NormalizeRelativePath(file.RelativePath),
			Path:         file.RelativePath,
			Hash:         fileHash,
			LastModified: file.LastModified,
			SizeBytes:    int64(len(source)),
			ChunkCount:   len(dbChunks),
		},
		storeOutline: true,
		isNewFile:    existingFile == nil,
	}
}

func (i *Indexer) waitIfPaused() bool {
	for {
		i.pauseMu.Lock()
		if !i.paused {
			i.pauseMu.Unlock()
			return i.ctx.Err() == nil
		}
		ch := i.pauseResume
		i.pauseMu.Unlock()

		select {
		case <-ch:
		case <-i.ctx.Done():
			return false
		}
	}
}

// Pause suspends the active indexing pipeline until Resume or Stop is called.
func (i *Indexer) Pause() bool {
	i.pauseMu.Lock()
	if i.paused {
		i.pauseMu.Unlock()
		return true
	}
	i.progressMu.Lock()
	status := i.progress.Status
	if status != models.IndexingStatusIndexing && status != models.IndexingStatusLinking {
		i.progressMu.Unlock()
		i.pauseMu.Unlock()
		return false
	}
	i.progress.Status = models.IndexingStatusPaused
	i.progressMu.Unlock()

	i.paused = true
	i.prePauseStatus = status
	i.pauseResume = make(chan struct{})
	i.pauseMu.Unlock()

	i.emitStatusUpdate()
	return true
}

// Resume continues a paused indexing pipeline.
func (i *Indexer) Resume() bool {
	i.pauseMu.Lock()
	if !i.paused {
		i.pauseMu.Unlock()
		return false
	}
	restoreStatus := i.prePauseStatus
	if restoreStatus == "" || restoreStatus == models.IndexingStatusPaused {
		restoreStatus = models.IndexingStatusIndexing
	}
	i.paused = false
	ch := i.pauseResume
	i.pauseResume = nil

	i.progressMu.Lock()
	i.progress.Status = restoreStatus
	i.progressMu.Unlock()
	i.pauseMu.Unlock()

	if ch != nil {
		close(ch)
	}
	i.emitStatusUpdate()
	return true
}

func (i *Indexer) Stop() {
	// Cancel context first so waitIfPaused() always observes ctx.Err() != nil
	// when unblocked below.
	i.cancel()

	var ch chan struct{}
	statusChanged := false
	i.pauseMu.Lock()
	if i.paused {
		i.paused = false
		ch = i.pauseResume
		i.pauseResume = nil
	}
	i.progressMu.Lock()
	status := i.progress.Status
	if status == models.IndexingStatusIndexing || status == models.IndexingStatusLinking || status == models.IndexingStatusPaused {
		i.progress.Status = models.IndexingStatusIdle
		statusChanged = true
	}
	i.progressMu.Unlock()
	i.pauseMu.Unlock()

	if ch != nil {
		close(ch)
	}

	i.debounceMu.Lock()
	for _, timer := range i.debounceTimers { timer.Stop() }
	i.debounceTimers = make(map[string]*time.Timer)
	i.debounceMu.Unlock()
	if i.watcher != nil { i.watcher.Close() }

	if statusChanged {
		i.emitStatusUpdate()
	}
}

func (i *Indexer) watchDirectoryRecursive(dirPath string, indexExistingFiles bool) {
	if i.watcher == nil {
		return
	}
	_ = filepath.WalkDir(dirPath, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if utils.ShouldSkipPath(i.project.Config.RootPath, p, i.project.Config.ExcludePatterns, i.project.Config.AutoExcludeHidden) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			_ = i.watcher.Add(p)
		} else if indexExistingFiles && i.semanticChunker.IsSupported(p) {
			i.debounceFileUpdate(p)
		}
		return nil
	})
}

func (i *Indexer) cancelDebounceTimer(filePath string) {
	i.debounceMu.Lock()
	defer i.debounceMu.Unlock()
	if timer, exists := i.debounceTimers[filePath]; exists {
		timer.Stop()
		delete(i.debounceTimers, filePath)
	}
}

func (i *Indexer) debounceFileUpdate(filePath string) {
	i.debounceMu.Lock()
	defer i.debounceMu.Unlock()
	if timer, exists := i.debounceTimers[filePath]; exists { timer.Stop() }
	delay := i.debounceDelay
	if delay <= 0 {
		delay = 2 * time.Second
	}
	i.debounceTimers[filePath] = time.AfterFunc(delay, func() {
		if i.ctx.Err() != nil {
			return
		}
		i.updateFileIndex(filePath)
		i.debounceMu.Lock()
		delete(i.debounceTimers, filePath)
		i.debounceMu.Unlock()
	})
}

func (i *Indexer) updateFileIndex(filePath string) {
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		log.Printf("[%s] Indexer: invalid path %s: %v", i.project.Name, filePath, err)
		return
	}
	relPath := filePath
	if rel, ok := utils.RelativePathWithinRoot(i.project.Config.RootPath, absPath); ok {
		relPath = rel
	}
	
	info, err := os.Stat(absPath)
	if err != nil {
		// File vanished or inaccessible - stop indexing it
		if os.IsNotExist(err) {
			log.Printf("[%s] Indexer: file %s vanished during debounce, skipping", i.project.Name, relPath)
		} else {
			log.Printf("[%s] Indexer: error statting file %s: %v", i.project.Name, relPath, err)
		}
		return
	}

	// Just in case it's a directory
	if info.IsDir() {
		return
	}

	preview := &models.FilePreview{
		AbsolutePath: absPath,
		RelativePath: relPath,
		LastModified: info.ModTime().Unix(),
	}
	
	task := i.buildEmbeddingTask(preview, false)
	if task != nil {
		if task.isNewFile {
			atomic.AddInt32(&i.progress.TotalFiles, 1)
		}

		if len(task.rawChunks) > 0 {
			if i.WorkloadHooks != nil && i.WorkloadHooks.OnIncrementalStart != nil {
				i.WorkloadHooks.OnIncrementalStart(i.project.ID, i.embeddingModelID)
				defer func() {
					if i.WorkloadHooks.OnIncrementalEnd != nil {
						i.WorkloadHooks.OnIncrementalEnd(i.project.ID)
					}
				}()
			}

			embeddings, err := i.generateEmbeddings(i.ctx, task.rawChunks)
			if err != nil {
				log.Printf("[%s] Indexer: failed to embed %s: %v", i.project.Name, task.filePath, err)
				return
			}
			task.embeddings = embeddings
		}
		i.persistTask(task)
	}
}

func (i *Indexer) cleanupRemovedFiles(currentFiles []*models.FilePreview) {
	tracked, _ := i.vectorStore.ListPhysicalFilePaths()
	current := make(map[string]bool)
	for _, f := range currentFiles { current[f.RelativePath] = true }
	for _, p := range tracked {
		if !current[p] {
			_, _ = i.vectorStore.RemoveFileAndArtifacts(p)
		}
	}
}

func (i *Indexer) emitFileUpdate(filePath string) {
	if i.eventEmitter == nil {
		return
	}
	// During bulk initial scan, throttle UI IPC events to at most ~6/sec so WebView2
	// doesn't contend for the GPU/main-thread on every single file.
	if i.isInitialScan {
		now := time.Now().UnixNano()
		prev := i.lastStatusEmit.Load()
		if now-prev < int64(150*time.Millisecond) {
			return
		}
		if !i.lastStatusEmit.CompareAndSwap(prev, now) {
			return
		}
		i.emitStatusUpdate()
		return
	}

	i.eventEmitter("project:fileIndexed", map[string]interface{}{
		"projectId": i.project.ID,
		"filePath":  filePath,
	})
	i.emitStatusUpdate()
}

func (i *Indexer) emitStatusUpdate() {
	if i.eventEmitter == nil {
		return
	}

	progress := i.GetProgress()
	i.eventEmitter("project:status", map[string]interface{}{
		"projectId":        i.project.ID,
		"totalFiles":       progress.TotalFiles,
		"processedFiles":   progress.ProcessedFiles,
		"linkingTotal":     progress.LinkingTotal,
		"linkingProcessed": progress.LinkingProcessed,
		"currentFile":      progress.CurrentFile,
		"status":           progress.Status,
		"error":            progress.Error,
	})
}

func (i *Indexer) handleDeletion(absPath string) {
	relPath := absPath
	if rel, ok := utils.RelativePathWithinRoot(i.project.Config.RootPath, absPath); ok { relPath = rel }
	
	// Serializzare le eliminazioni per evitare 'database is locked'
	i.dbWriteMu.Lock()
	defer i.dbWriteMu.Unlock()

	// Atomically remove from DB and get the count of physical files actually removed.
	removedFiles, err := i.vectorStore.RemoveFileAndArtifacts(relPath)
	if err != nil {
		log.Printf("[%s] Indexer: failed to remove file %s: %v", i.project.Name, relPath, err)
	}

	// Only attempt directory removal if no single file was removed or if we want to be exhaustive.
	// Actually, a path could be both a file name in one project and a directory prefix in another,
	// but here we just check if it's likely a directory or if RemoveFile found nothing.
	var removedFromDir int64
	if removedFiles == 0 {
		removedFromDir, err = i.vectorStore.RemoveDirectoryAndArtifacts(relPath)
		if err != nil {
			log.Printf("[%s] Indexer: failed to remove directory %s: %v", i.project.Name, relPath, err)
		}
	}

	totalRemoved := removedFiles + removedFromDir
	if totalRemoved > 0 {
		atomic.AddInt32(&i.progress.TotalFiles, -int32(totalRemoved))
		atomic.AddInt32(&i.progress.ProcessedFiles, -int32(totalRemoved))
	}

	i.emitFileUpdate(relPath)
}

func resolveIncludePaths(root string, includes []string) []string {
	if len(includes) == 0 { return []string{root} }
	var res []string
	for _, inc := range includes {
		res = append(res, filepath.Join(root, inc))
	}
	return res
}
