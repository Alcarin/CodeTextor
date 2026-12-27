package indexing

import (
	"CodeTextor/backend/internal/store"
	"CodeTextor/backend/pkg/embedding"
	"CodeTextor/backend/pkg/models"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type fakeEmbeddingClient struct {
	modelID    string
	batchSize  atomic.Int32
	closed     atomic.Bool
	calls      atomic.Int32
	lastUsed   atomic.Int64
	mu         sync.Mutex
	seenInputs []string
	failOnSub  string
}

func newFakeEmbeddingClient(modelID string) *fakeEmbeddingClient {
	c := &fakeEmbeddingClient{modelID: modelID}
	c.batchSize.Store(8)
	c.lastUsed.Store(time.Now().UnixNano())
	return c
}

func (f *fakeEmbeddingClient) GenerateEmbeddings(_ context.Context, texts []string) ([][]float32, error) {
	if f.closed.Load() {
		return nil, fmt.Errorf("embedding client is closed or closing")
	}
	if f.failOnSub != "" {
		for _, t := range texts {
			if stringsContains(t, f.failOnSub) {
				return nil, fmt.Errorf("simulated bad chunk containing %q", f.failOnSub)
			}
		}
	}
	f.calls.Add(1)
	f.lastUsed.Store(time.Now().UnixNano())
	f.mu.Lock()
	f.seenInputs = append(f.seenInputs, texts...)
	f.mu.Unlock()
	out := make([][]float32, len(texts))
	for i := range texts {
		out[i] = []float32{0.5, 0.5, 0.5, 0.5}
	}
	return out, nil
}

func (f *fakeEmbeddingClient) GetBatchSize() int           { return int(f.batchSize.Load()) }
func (f *fakeEmbeddingClient) SetBatchSize(b int)          { f.batchSize.Store(int32(b)) }
func (f *fakeEmbeddingClient) ApplyWorkloadConfig(cfg embedding.WorkloadConfig) {
	if cfg.MaxBatchSize > 0 {
		f.batchSize.Store(int32(cfg.MaxBatchSize))
	}
}
func (f *fakeEmbeddingClient) GenerateQueryEmbedding(ctx context.Context, text string) ([]float32, error) {
	vecs, err := f.GenerateEmbeddings(ctx, []string{text})
	if err != nil || len(vecs) == 0 {
		return nil, err
	}
	return vecs[0], nil
}
func (f *fakeEmbeddingClient) Close() error                { f.closed.Store(true); return nil }
func (f *fakeEmbeddingClient) LastActivity() time.Time     { return time.Unix(0, f.lastUsed.Load()) }
func (f *fakeEmbeddingClient) PendingWork() int            { return 0 }
func (f *fakeEmbeddingClient) ModelID() string             { return f.modelID }
func (f *fakeEmbeddingClient) IsClosed() bool              { return f.closed.Load() }
func (f *fakeEmbeddingClient) EmbedTokenizedBatch(chunks []*embedding.TokenizedChunk) ([][]float32, error) {
	texts := make([]string, len(chunks))
	for i, ch := range chunks {
		texts[i] = ch.Text
	}
	return f.GenerateEmbeddings(context.Background(), texts)
}

func TestIndexerLazyClientAcquisitionWhenNoFilesChanged(t *testing.T) {
	appData := t.TempDir()
	t.Setenv("CODETEXTOR_APP_DATA", appData)

	projDir := t.TempDir()
	filePath := filepath.Join(projDir, "main.go")
	if err := os.WriteFile(filePath, []byte("package main\nfunc hello() {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filePath)
	if err != nil {
		t.Fatal(err)
	}

	vs, err := store.NewVectorStore("lazy-test", "lazy-test")
	if err != nil {
		t.Fatal(err)
	}
	defer vs.Close()

	project := &models.Project{
		ID:   "lazy-test",
		Name: "LazyTest",
		Config: models.ProjectConfig{
			RootPath:           projDir,
			EmbeddingModel:     "test-model",
			ChunkSizeMin:       50,
			ChunkSizeMax:       500,
			ContinuousIndexing: false,
		},
	}

	files := []*models.FilePreview{{
		AbsolutePath: filePath,
		RelativePath: "main.go",
		LastModified: info.ModTime().Unix(),
	}}

	// First run indexes the file
	var providerCalls atomic.Int32
	client := newFakeEmbeddingClient("test-model")
	provider := func(_ context.Context) (embedding.EmbeddingClient, func(), error) {
		providerCalls.Add(1)
		return client, func() {}, nil
	}

	idx1, err := NewIndexer(project, vs, provider, nil)
	if err != nil {
		t.Fatal(err)
	}
	idx1.Run(files)
	if providerCalls.Load() == 0 {
		t.Fatalf("expected clientProvider to be called on initial index")
	}

	// Second run with unchanged file MUST NOT call clientProvider (0 VRAM loaded!)
	providerCalls.Store(0)
	idx2, err := NewIndexer(project, vs, provider, nil)
	if err != nil {
		t.Fatal(err)
	}
	idx2.Run(files)
	if providerCalls.Load() != 0 {
		t.Fatalf("expected 0 clientProvider calls when no files changed, got %d", providerCalls.Load())
	}
}

func TestContinuousIndexingRecoversAfterEcoModeClose(t *testing.T) {
	appData := t.TempDir()
	t.Setenv("CODETEXTOR_APP_DATA", appData)

	projDir := t.TempDir()
	filePath := filepath.Join(projDir, "app.go")
	if err := os.WriteFile(filePath, []byte("package app\nfunc v1() int { return 1 }\n"), 0644); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filePath)
	if err != nil {
		t.Fatal(err)
	}

	vs, err := store.NewVectorStore("eco-test", "eco-test")
	if err != nil {
		t.Fatal(err)
	}
	defer vs.Close()

	project := &models.Project{
		ID:   "eco-test",
		Name: "EcoTest",
		Config: models.ProjectConfig{
			RootPath:           projDir,
			EmbeddingModel:     "test-model",
			ChunkSizeMin:       50,
			ChunkSizeMax:       500,
			ContinuousIndexing: true,
		},
	}

	files := []*models.FilePreview{{
		AbsolutePath: filePath,
		RelativePath: "app.go",
		LastModified: info.ModTime().Unix(),
	}}

	var mu sync.Mutex
	activeClient := newFakeEmbeddingClient("test-model")
	recreatedCount := 0
	provider := func(_ context.Context) (embedding.EmbeddingClient, func(), error) {
		mu.Lock()
		defer mu.Unlock()
		if activeClient == nil || activeClient.IsClosed() {
			activeClient = newFakeEmbeddingClient("test-model")
			recreatedCount++
		}
		return activeClient, func() {}, nil
	}

	idx, err := NewIndexer(project, vs, provider, nil)
	if err != nil {
		t.Fatal(err)
	}
	idx.debounceDelay = 100 * time.Millisecond

	initialDone := make(chan struct{})
	idx.OnInitialScanComplete = func() {
		close(initialDone)
	}

	reindexed := make(chan string, 4)
	idx.OnFileIndexed = func(relPath string) {
		reindexed <- relPath
	}

	go idx.Run(files)
	defer idx.Stop()

	select {
	case <-initialDone:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for initial scan")
	}

	// Wait briefly for watcher to enter Idle
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if idx.GetProgress().Status == models.IndexingStatusIdle {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}

	// Simulate Eco-Mode closing the idle embedding client
	mu.Lock()
	_ = activeClient.Close()
	mu.Unlock()

	// Edit the file after Eco-Mode closed the client
	time.Sleep(50 * time.Millisecond)
	if err := os.WriteFile(filePath, []byte("package app\nfunc v2() int { return 2 }\n"), 0644); err != nil {
		t.Fatal(err)
	}

	select {
	case updated := <-reindexed:
		if updated != "app.go" {
			t.Fatalf("expected app.go to be reindexed, got %q", updated)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("continuous indexing failed to recover after Eco-Mode closed the client")
	}

	mu.Lock()
	count := recreatedCount
	mu.Unlock()
	if count != 1 {
		t.Fatalf("expected client to be recreated once after Eco-Mode close, got %d", count)
	}
}

func TestIndexerAppliesPassagePrefixWithoutMutatingStoredContent(t *testing.T) {
	appData := t.TempDir()
	t.Setenv("CODETEXTOR_APP_DATA", appData)

	projDir := t.TempDir()
	filePath := filepath.Join(projDir, "prefix.go")
	if err := os.WriteFile(filePath, []byte("package prefix\nfunc Greet() string { return \"hi\" }\n"), 0644); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filePath)
	if err != nil {
		t.Fatal(err)
	}

	vs, err := store.NewVectorStore("prefix-test", "prefix-test")
	if err != nil {
		t.Fatal(err)
	}
	defer vs.Close()

	project := &models.Project{
		ID:   "prefix-test",
		Name: "PrefixTest",
		Config: models.ProjectConfig{
			RootPath:       projDir,
			EmbeddingModel: "intfloat/multilingual-e5-base",
			EmbeddingModelInfo: &models.EmbeddingModelInfo{
				ID:            "intfloat/multilingual-e5-base",
				PassagePrefix: "passage: ",
				QueryPrefix:   "query: ",
			},
			ChunkSizeMin:       20,
			ChunkSizeMax:       500,
			ContinuousIndexing: false,
		},
	}

	client := newFakeEmbeddingClient("intfloat/multilingual-e5-base")
	idx, err := NewIndexer(project, vs, func(_ context.Context) (embedding.EmbeddingClient, func(), error) { return client, func() {}, nil }, nil)
	if err != nil {
		t.Fatal(err)
	}

	idx.Run([]*models.FilePreview{{
		AbsolutePath: filePath,
		RelativePath: "prefix.go",
		LastModified: info.ModTime().Unix(),
	}})

	client.mu.Lock()
	seen := append([]string{}, client.seenInputs...)
	client.mu.Unlock()
	if len(seen) == 0 {
		t.Fatal("expected at least one embedded chunk")
	}
	for _, s := range seen {
		if len(s) < len("passage: ") || s[:len("passage: ")] != "passage: " {
			t.Fatalf("expected embedded text to start with 'passage: ', got %q", s)
		}
	}

	stored, err := vs.GetFileChunks("prefix.go")
	if err != nil {
		t.Fatal(err)
	}
	if len(stored) == 0 {
		t.Fatal("expected stored chunks in vector store")
	}
	for _, ch := range stored {
		if len(ch.Content) >= len("passage: ") && ch.Content[:len("passage: ")] == "passage: " {
			t.Fatalf("stored chunk content must not contain passage prefix, got %q", ch.Content)
		}
	}
}

func TestIndexerReusesUnchangedChunkEmbeddings(t *testing.T) {
	appData := t.TempDir()
	t.Setenv("CODETEXTOR_APP_DATA", appData)

	projDir := t.TempDir()
	filePath := filepath.Join(projDir, "funcs.go")
	alphaFunc := "// Alpha performs a multi-step calculation with enough lines to form its own semantic chunk.\nfunc Alpha(x int) int {\n\ta := x + 1\n\tb := a * 2\n\tc := b + 3\n\td := c * 4\n\treturn a + b + c + d\n}\n"
	betaV1 := "// Beta performs an independent multi-step calculation that will be modified in v2.\nfunc Beta(y int) int {\n\tp := y + 10\n\tq := p * 20\n\tr := q + 30\n\ts := r * 40\n\treturn p + q + r + s\n}\n"
	betaV2 := "// Beta performs an independent multi-step calculation that was modified in v2.\nfunc Beta(y int) int {\n\tp := y + 99\n\tq := p * 20\n\tr := q + 30\n\ts := r * 40\n\treturn p + q + r + s\n}\n"
	v1 := "package funcs\n\n" + alphaFunc + "\n" + betaV1
	if err := os.WriteFile(filePath, []byte(v1), 0644); err != nil {
		t.Fatal(err)
	}
	info1, err := os.Stat(filePath)
	if err != nil {
		t.Fatal(err)
	}

	vs, err := store.NewVectorStore("dedup-test", "dedup-test")
	if err != nil {
		t.Fatal(err)
	}
	defer vs.Close()

	project := &models.Project{
		ID:   "dedup-test",
		Name: "DedupTest",
		Config: models.ProjectConfig{
			RootPath:           projDir,
			EmbeddingModel:     "test-model",
			ChunkSizeMin:       10,
			ChunkSizeMax:       120,
			ContinuousIndexing: false,
		},
	}

	client := newFakeEmbeddingClient("test-model")
	idx1, err := NewIndexer(project, vs, func(_ context.Context) (embedding.EmbeddingClient, func(), error) { return client, func() {}, nil }, nil)
	if err != nil {
		t.Fatal(err)
	}
	idx1.Run([]*models.FilePreview{{
		AbsolutePath: filePath,
		RelativePath: "funcs.go",
		LastModified: info1.ModTime().Unix(),
	}})

	client.mu.Lock()
	initialEmbedded := len(client.seenInputs)
	client.seenInputs = nil
	client.mu.Unlock()
	if initialEmbedded < 2 {
		t.Fatalf("expected at least 2 chunks on initial index, got %d", initialEmbedded)
	}

	// Modify only Beta(); Alpha() stays identical
	v2 := "package funcs\n\n" + alphaFunc + "\n" + betaV2
	if err := os.WriteFile(filePath, []byte(v2), 0644); err != nil {
		t.Fatal(err)
	}

	idx2, err := NewIndexer(project, vs, func(_ context.Context) (embedding.EmbeddingClient, func(), error) { return client, func() {}, nil }, nil)
	if err != nil {
		t.Fatal(err)
	}
	idx2.Run([]*models.FilePreview{{
		AbsolutePath: filePath,
		RelativePath: "funcs.go",
		LastModified: info1.ModTime().Unix() + 10,
	}})

	client.mu.Lock()
	reembedded := len(client.seenInputs)
	client.mu.Unlock()
	if reembedded >= initialEmbedded {
		t.Fatalf("expected chunk deduplication to embed fewer than %d chunks, got %d", initialEmbedded, reembedded)
	}
}

func stringsContains(s, substr string) bool {
	if len(substr) == 0 {
		return true
	}
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestIndexerWaveCollectorIsolatesSingleBadFile(t *testing.T) {
	appData := t.TempDir()
	t.Setenv("CODETEXTOR_APP_DATA", appData)

	projDir := t.TempDir()
	goodPath := filepath.Join(projDir, "good.go")
	badPath := filepath.Join(projDir, "bad.go")
	if err := os.WriteFile(goodPath, []byte("package demo\nfunc Healthy() int { return 42 }\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(badPath, []byte("package demo\nfunc POISON_CHUNK() int { return 0 }\n"), 0644); err != nil {
		t.Fatal(err)
	}
	goodInfo, _ := os.Stat(goodPath)
	badInfo, _ := os.Stat(badPath)

	vs, err := store.NewVectorStore("wave-iso", "wave-iso")
	if err != nil {
		t.Fatal(err)
	}
	defer vs.Close()

	project := &models.Project{
		ID:   "wave-iso",
		Name: "WaveIso",
		Config: models.ProjectConfig{
			RootPath:           projDir,
			EmbeddingModel:     "test-model",
			ChunkSizeMin:       10,
			ChunkSizeMax:       500,
			ContinuousIndexing: false,
		},
	}

	client := newFakeEmbeddingClient("test-model")
	client.failOnSub = "POISON_CHUNK"

	var bulkStarted, bulkEnded atomic.Int32
	idx, err := NewIndexer(project, vs, func(_ context.Context) (embedding.EmbeddingClient, func(), error) {
		return client, func() {}, nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	idx.WorkloadHooks = &WorkloadHooks{
		OnBulkStart: func(string, string) { bulkStarted.Add(1) },
		OnBulkEnd:   func(string) { bulkEnded.Add(1) },
	}

	idx.Run([]*models.FilePreview{
		{AbsolutePath: goodPath, RelativePath: "good.go", LastModified: goodInfo.ModTime().Unix()},
		{AbsolutePath: badPath, RelativePath: "bad.go", LastModified: badInfo.ModTime().Unix()},
	})

	if bulkStarted.Load() != 1 || bulkEnded.Load() != 1 {
		t.Fatalf("expected bulk hooks called once, got start=%d end=%d", bulkStarted.Load(), bulkEnded.Load())
	}

	// good.go MUST still be persisted even though bad.go failed in the same wave!
	goodChunks, err := vs.GetFileChunks("good.go")
	if err != nil || len(goodChunks) == 0 {
		t.Fatalf("expected good.go to be indexed despite sibling failure, got chunks=%d err=%v", len(goodChunks), err)
	}
}

func TestChunkBudgetGateMonolithicFileDoesNotDeadlock(t *testing.T) {
	gate := newChunkBudgetGate(256)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Acquiring 500 chunks (> max 256) must clamp to 256 and succeed immediately when empty
	cost, err := gate.Acquire(ctx, 500)
	if err != nil || cost != 256 {
		t.Fatalf("expected clamped cost=256 without deadlock, got cost=%d err=%v", cost, err)
	}

	// Second caller requesting 10 chunks must wait until monolithic file releases
	acquired := make(chan int, 1)
	go func() {
		c, err := gate.Acquire(ctx, 10)
		if err == nil {
			acquired <- c
		}
	}()

	time.Sleep(40 * time.Millisecond)
	select {
	case c := <-acquired:
		t.Fatalf("expected second acquire to wait while monolithic file holds budget, got %d", c)
	default:
	}

	gate.Release(cost)
	select {
	case c := <-acquired:
		if c != 10 {
			t.Fatalf("expected 10, got %d", c)
		}
		gate.Release(c)
	case <-time.After(1 * time.Second):
		t.Fatal("timed out waiting for second acquire after release")
	}
}

func TestIndexerPauseResumeAndStop(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	idx := &Indexer{
		progress:       &models.IndexingProgress{Status: models.IndexingStatusIndexing},
		ctx:            ctx,
		cancel:         cancel,
		debounceTimers: make(map[string]*time.Timer),
	}

	if !idx.Pause() {
		t.Fatal("expected Pause to succeed while indexing")
	}
	if got := idx.GetProgress().Status; got != models.IndexingStatusPaused {
		t.Fatalf("expected status paused, got %s", got)
	}

	waited := make(chan bool, 1)
	go func() {
		waited <- idx.waitIfPaused()
	}()

	select {
	case <-waited:
		t.Fatal("expected waitIfPaused to block while paused")
	case <-time.After(30 * time.Millisecond):
	}

	if !idx.Resume() {
		t.Fatal("expected Resume to succeed while paused")
	}
	if got := idx.GetProgress().Status; got != models.IndexingStatusIndexing {
		t.Fatalf("expected status restored to indexing, got %s", got)
	}

	select {
	case ok := <-waited:
		if !ok {
			t.Fatal("expected waitIfPaused to return true after resume")
		}
	case <-time.After(1 * time.Second):
		t.Fatal("timed out waiting for waitIfPaused to unblock after resume")
	}

	// Verify Stop unblocks a paused indexer and transitions status to idle
	if !idx.Pause() {
		t.Fatal("expected second Pause to succeed")
	}
	stopped := make(chan bool, 1)
	go func() {
		stopped <- idx.waitIfPaused()
	}()
	time.Sleep(20 * time.Millisecond)
	idx.Stop()

	select {
	case ok := <-stopped:
		if ok {
			t.Fatal("expected waitIfPaused to return false after Stop")
		}
	case <-time.After(1 * time.Second):
		t.Fatal("timed out waiting for waitIfPaused to unblock after Stop")
	}
	if got := idx.GetProgress().Status; got != models.IndexingStatusIdle {
		t.Fatalf("expected status idle after Stop, got %s", got)
	}
}
