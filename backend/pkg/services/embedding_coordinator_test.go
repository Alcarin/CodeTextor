package services

import (
	"CodeTextor/backend/pkg/embedding"
	"CodeTextor/backend/pkg/models"
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type stubCoordClient struct {
	modelID string
	closed  atomic.Bool
	mu      sync.Mutex
	lastCfg embedding.WorkloadConfig
}

func (s *stubCoordClient) GenerateEmbeddings(_ context.Context, texts []string) ([][]float32, error) {
	out := make([][]float32, len(texts))
	for i := range texts {
		out[i] = []float32{1, 0}
	}
	return out, nil
}
func (s *stubCoordClient) GenerateQueryEmbedding(_ context.Context, _ string) ([]float32, error) {
	return []float32{1, 0}, nil
}
func (s *stubCoordClient) ApplyWorkloadConfig(cfg embedding.WorkloadConfig) {
	s.mu.Lock()
	s.lastCfg = cfg
	s.mu.Unlock()
}
func (s *stubCoordClient) GetBatchSize() int           { return 8 }
func (s *stubCoordClient) SetBatchSize(int)            {}
func (s *stubCoordClient) Close() error                { s.closed.Store(true); return nil }
func (s *stubCoordClient) LastActivity() time.Time     { return time.Now() }
func (s *stubCoordClient) PendingWork() int            { return 0 }
func (s *stubCoordClient) ModelID() string             { return s.modelID }
func (s *stubCoordClient) IsClosed() bool              { return s.closed.Load() }
func (s *stubCoordClient) EmbedTokenizedBatch([]*embedding.TokenizedChunk) ([][]float32, error) {
	return nil, nil
}

func TestEmbeddingCoordinatorCounterDerivedFSM(t *testing.T) {
	now := time.Now()
	nowFn := func() time.Time { return now }

	coord := newEmbeddingCoordinatorWithBudget(
		hardwareBudget{maxResidentModels: 1, appVRAMBudgetMB: 3000, bulkMaxTokens: 2048, bulkMaxBatch: 32},
		func(meta *models.EmbeddingModelInfo) (embedding.EmbeddingClient, error) {
			return &stubCoordClient{modelID: meta.ID}, nil
		},
		func() int { return 0 },
		nowFn,
	)
	defer coord.Close()

	if got := coord.CurrentState(); got != StateIdle {
		t.Fatalf("expected initial IDLE state, got %s", got)
	}

	// Two overlapping bulk projects: ending one MUST keep BULK_INDEXING active!
	coord.BeginBulkIndexing("projA", "modelA")
	coord.BeginBulkIndexing("projB", "modelA")
	if got := coord.CurrentState(); got != StateBulkIndexing {
		t.Fatalf("expected BULK_INDEXING, got %s", got)
	}

	coord.EndBulkIndexing("projA")
	if got := coord.CurrentState(); got != StateBulkIndexing {
		t.Fatalf("expected BULK_INDEXING to remain while projB is active, got %s", got)
	}

	coord.EndBulkIndexing("projB")
	if got := coord.CurrentState(); got != StateIdle {
		t.Fatalf("expected IDLE after all bulk jobs end, got %s", got)
	}

	// Incremental watch transition
	coord.BeginIncrementalUpdate("projA", "modelA")
	if got := coord.CurrentState(); got != StateIncrementalWatch {
		t.Fatalf("expected INCREMENTAL_WATCH, got %s", got)
	}
	coord.EndIncrementalUpdate("projA")
	// Still INCREMENTAL_WATCH within 60s cooldown window
	if got := coord.CurrentState(); got != StateIncrementalWatch {
		t.Fatalf("expected INCREMENTAL_WATCH during cooldown, got %s", got)
	}
	now = now.Add(65 * time.Second)
	if got := coord.CurrentState(); got != StateIdle {
		t.Fatalf("expected IDLE after cooldown, got %s", got)
	}
}

func TestEmbeddingCoordinatorPreLoadLRUEvictionAndRefCounting(t *testing.T) {
	now := time.Now()
	var created []*stubCoordClient
	coord := newEmbeddingCoordinatorWithBudget(
		hardwareBudget{maxResidentModels: 1, appVRAMBudgetMB: 3000, bulkMaxTokens: 2048, bulkMaxBatch: 32},
		func(meta *models.EmbeddingModelInfo) (embedding.EmbeddingClient, error) {
			c := &stubCoordClient{modelID: meta.ID}
			created = append(created, c)
			return c, nil
		},
		func() int { return 0 },
		func() time.Time { return now },
	)
	defer coord.Close()

	metaA := &models.EmbeddingModelInfo{ID: "modelA", RAMRequirementBytes: 2000 * 1024 * 1024}
	metaB := &models.EmbeddingModelInfo{ID: "modelB", RAMRequirementBytes: 2000 * 1024 * 1024}

	// Acquire modelA for bulk indexing (inFlight = 1)
	coord.BeginBulkIndexing("projA", "modelA")
	clA, relA, err := coord.AcquireForIndexing(context.Background(), metaA)
	if err != nil || clA.ModelID() != "modelA" {
		t.Fatalf("AcquireForIndexing modelA failed: %v", err)
	}

	// Concurrently request Search on modelB -> MUST NOT evict modelA while inFlight > 0,
	// MUST trigger cooperative pause, and swap cleanly as soon as relA() runs!
	searchDone := make(chan error, 1)
	go func() {
		clB, relB, err := coord.AcquireForSearch(context.Background(), metaB)
		if err != nil {
			searchDone <- err
			return
		}
		if clB.ModelID() != "modelB" {
			t.Errorf("expected modelB, got %s", clB.ModelID())
		}
		relB()
		searchDone <- nil
	}()

	// Wait briefly to confirm modelA is NOT closed while inFlight == 1
	time.Sleep(60 * time.Millisecond)
	if created[0].IsClosed() {
		t.Fatal("modelA must NOT be evicted while inFlight > 0!")
	}

	// Release modelA -> modelA should now be evicted and modelB loaded cleanly
	relA()
	select {
	case err := <-searchDone:
		if err != nil {
			t.Fatalf("AcquireForSearch modelB failed: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("AcquireForSearch timed out waiting for model swap")
	}

	if !created[0].IsClosed() {
		t.Fatal("expected modelA to be evicted before loading modelB on 1-slot budget")
	}
	coord.EndBulkIndexing("projA")
}

func TestEmbeddingCoordinatorEcoModeMaintenanceAndVRAMPressure(t *testing.T) {
	now := time.Now()
	usedVRAM := 2000 // Low pressure (2000 / 6000 = 33%)
	var cl *stubCoordClient

	coord := newEmbeddingCoordinatorWithBudget(
		hardwareBudget{maxResidentModels: 1, appVRAMBudgetMB: 3000, bulkMaxTokens: 2048, bulkMaxBatch: 32, totalGPUVRAMMB: 6000},
		func(meta *models.EmbeddingModelInfo) (embedding.EmbeddingClient, error) {
			cl = &stubCoordClient{modelID: meta.ID}
			return cl, nil
		},
		func() int { return usedVRAM },
		func() time.Time { return now },
	)
	defer coord.Close()

	_, release, err := coord.AcquireForSearch(context.Background(), &models.EmbeddingModelInfo{ID: "m1"})
	if err != nil {
		t.Fatal(err)
	}
	release()

	// Under low pressure, 45s idle must NOT unload (TTL is 2m)
	now = now.Add(45 * time.Second)
	coord.RunMaintenancePass()
	if cl.IsClosed() {
		t.Fatal("model should stay loaded after 45s under low VRAM pressure")
	}

	// Simulate VRAM pressure > 82% (5200 / 6000 = 86%) -> pressure TTL is 30s -> must unload!
	usedVRAM = 5200
	coord.RunMaintenancePass()
	if !cl.IsClosed() {
		t.Fatal("expected model to be unloaded under high VRAM pressure after 45s idle")
	}
}
