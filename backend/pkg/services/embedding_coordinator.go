package services

import (
	"CodeTextor/backend/pkg/embedding"
	"CodeTextor/backend/pkg/models"
	"context"
	"fmt"
	"log"
	"os"
	"sort"
	"sync"
	"time"
)

// CoordinatorState represents the global embedding workload state derived
// deterministically from active job counters and recent activity timestamps.
type CoordinatorState string

const (
	StateIdle             CoordinatorState = "idle"
	StateSearchOnly       CoordinatorState = "search_only"
	StateIncrementalWatch CoordinatorState = "incremental_watch"
	StateBulkIndexing     CoordinatorState = "bulk_indexing"
)

// hardwareBudget holds machine-calibrated resource ceilings.
type hardwareBudget struct {
	maxResidentModels int
	appVRAMBudgetMB   int
	bulkMaxTokens     int
	bulkMaxBatch      int
	totalGPUVRAMMB    int
}

type managedEmbeddingClient struct {
	client      embedding.EmbeddingClient
	modelID     string
	footprintMB int
	inFlight    int
	retired     bool
	lastUsed    time.Time
}

// clientFactoryFunc creates a new EmbeddingClient for the given model metadata.
type clientFactoryFunc func(meta *models.EmbeddingModelInfo) (embedding.EmbeddingClient, error)

// EmbeddingCoordinator is the single holistic manager for embedding model
// lifecycles, counter-derived FSM states, multi-model VRAM/RAM budgets,
// reference-counted LRU eviction, and cooperative bulk pausing.
type EmbeddingCoordinator struct {
	mu      sync.Mutex
	cond    *sync.Cond
	clients          map[string]*managedEmbeddingClient
	loading          map[string]chan struct{}
	loadingFootprint map[string]int

	// Counter-derived FSM inputs
	activeBulk       map[string]string // projectID -> modelID
	activeWatchEdits int
	lastWatchEditAt  time.Time
	lastSearchAt     time.Time

	// Cooperative preemption: incremented when a high-priority Search needs a
	// different model while a bulk job is holding the sole resident slot.
	pauseBulkRequests int
	activeBulkModelID string // On 1-slot machines, serializes bulk indexing across different models

	budget           hardwareBudget
	idleTTL          time.Duration
	pressureIdleTTL  time.Duration
	factory          clientFactoryFunc
	liveUsedVRAMFunc func() int
	nowFunc          func() time.Time

	stopChan chan struct{}
	closed   bool
}

func computeHardwareBudget(provider string, totalVRAMMB, initialUsedVRAMMB int) hardwareBudget {
	if provider == "CPU" || totalVRAMMB <= 0 {
		return hardwareBudget{
			maxResidentModels: 1,
			appVRAMBudgetMB:   2200,
			bulkMaxTokens:     512,
			bulkMaxBatch:      8,
			totalGPUVRAMMB:    0,
		}
	}

	availMB := totalVRAMMB - initialUsedVRAMMB - 512
	if availMB < 512 {
		availMB = 512
	}
	availGB := float64(availMB) / 1024.0

	switch {
	case availGB < 2.0:
		return hardwareBudget{
			maxResidentModels: 1,
			appVRAMBudgetMB:   availMB,
			bulkMaxTokens:     512,
			bulkMaxBatch:      8,
			totalGPUVRAMMB:    totalVRAMMB,
		}
	case availGB < 4.5:
		// 4–6 GB consumer / laptop GPUs (e.g. RTX 3060 Laptop 6GB)
		return hardwareBudget{
			maxResidentModels: 1,
			appVRAMBudgetMB:   maxInt(availMB, 2800),
			bulkMaxTokens:     2048,
			bulkMaxBatch:      32,
			totalGPUVRAMMB:    totalVRAMMB,
		}
	case availGB < 8.0:
		// 8–12 GB GPUs
		return hardwareBudget{
			maxResidentModels: 2,
			appVRAMBudgetMB:   availMB,
			bulkMaxTokens:     4096,
			bulkMaxBatch:      64,
			totalGPUVRAMMB:    totalVRAMMB,
		}
	default:
		// 16+ GB GPUs
		return hardwareBudget{
			maxResidentModels: 3,
			appVRAMBudgetMB:   availMB,
			bulkMaxTokens:     8192,
			bulkMaxBatch:      64,
			totalGPUVRAMMB:    totalVRAMMB,
		}
	}
}

// NewEmbeddingCoordinator constructs a coordinator calibrated to the host hardware.
func NewEmbeddingCoordinator(factory clientFactoryFunc) *EmbeddingCoordinator {
	provider := embedding.GetActiveExecutionProvider()
	totalVRAM := embedding.DetectGPUVRAM()
	initialUsed := embedding.GetTotalVRAMUsage()
	budget := computeHardwareBudget(provider, totalVRAM, initialUsed)

	log.Printf("EmbeddingCoordinator: Provider=%s TotalVRAM=%dMB BaselineUsed=%dMB → MaxModels=%d AppBudget=%dMB BulkTokens=%d",
		provider, totalVRAM, initialUsed, budget.maxResidentModels, budget.appVRAMBudgetMB, budget.bulkMaxTokens)

	return newEmbeddingCoordinatorWithBudget(budget, factory, embedding.GetTotalVRAMUsage, time.Now)
}

func newEmbeddingCoordinatorWithBudget(
	budget hardwareBudget,
	factory clientFactoryFunc,
	liveUsedVRAMFunc func() int,
	nowFunc func() time.Time,
) *EmbeddingCoordinator {
	c := &EmbeddingCoordinator{
		clients:          make(map[string]*managedEmbeddingClient),
		loading:          make(map[string]chan struct{}),
		activeBulk:       make(map[string]string),
		budget:           budget,
		idleTTL:          2 * time.Minute,
		pressureIdleTTL:  30 * time.Second,
		factory:          factory,
		liveUsedVRAMFunc: liveUsedVRAMFunc,
		nowFunc:          nowFunc,
		stopChan:         make(chan struct{}),
	}
	c.cond = sync.NewCond(&c.mu)
	return c
}

// StartCleaner launches the background Eco-Mode eviction and VRAM pressure monitor.
func (c *EmbeddingCoordinator) StartCleaner() {
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				c.RunMaintenancePass()
			case <-c.stopChan:
				return
			}
		}
	}()
}

// Close shuts down the cleaner and releases all loaded embedding clients.
func (c *EmbeddingCoordinator) Close() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.closed = true
	close(c.stopChan)
	toClose := make([]embedding.EmbeddingClient, 0, len(c.clients))
	for id, entry := range c.clients {
		toClose = append(toClose, entry.client)
		delete(c.clients, id)
	}
	c.cond.Broadcast()
	c.mu.Unlock()

	for _, cl := range toClose {
		_ = cl.Close()
	}
}

// InvalidateModel unloads and removes a cached model if present (e.g. after re-downloading weights).
func (c *EmbeddingCoordinator) InvalidateModel(modelID string) {
	c.mu.Lock()
	var victim embedding.EmbeddingClient
	if entry, ok := c.clients[modelID]; ok {
		delete(c.clients, modelID)
		if entry.inFlight == 0 {
			victim = entry.client
		} else {
			entry.retired = true
		}
	}
	c.cond.Broadcast()
	c.mu.Unlock()

	if victim != nil {
		_ = victim.Close()
	}
}

// UnloadLlamaCppClients closes and evicts all resident llama.cpp sidecar clients.
// This releases OS file locks on llama-server.exe and its DLLs before a runtime update.
func (c *EmbeddingCoordinator) UnloadLlamaCppClients() {
	c.mu.Lock()
	var victims []embedding.EmbeddingClient
	for id, entry := range c.clients {
		if _, ok := entry.client.(*embedding.LlamaCppEmbeddingClient); ok {
			delete(c.clients, id)
			if entry.inFlight == 0 {
				victims = append(victims, entry.client)
			} else {
				entry.retired = true
			}
		}
	}
	c.cond.Broadcast()
	c.mu.Unlock()

	closeClients(victims)
}

// CurrentState derives the global FSM state deterministically from active counters.
func (c *EmbeddingCoordinator) CurrentState() CoordinatorState {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.currentStateLocked()
}

func (c *EmbeddingCoordinator) currentStateLocked() CoordinatorState {
	now := c.nowFunc()
	if len(c.activeBulk) > 0 {
		return StateBulkIndexing
	}
	if c.activeWatchEdits > 0 || (!c.lastWatchEditAt.IsZero() && now.Sub(c.lastWatchEditAt) < 60*time.Second) {
		return StateIncrementalWatch
	}
	if len(c.clients) > 0 && !c.lastSearchAt.IsZero() && now.Sub(c.lastSearchAt) < c.idleTTL {
		return StateSearchOnly
	}
	return StateIdle
}

// BeginBulkIndexing registers a project entering initial scan / full reindex.
func (c *EmbeddingCoordinator) BeginBulkIndexing(projectID, modelID string) {
	c.mu.Lock()
	c.activeBulk[projectID] = modelID
	if c.activeBulkModelID == "" {
		c.activeBulkModelID = modelID
	}
	// Evict any idle models that are NOT needed by active bulk projects so VRAM is free
	evicted := c.collectIdleEvictionsExceptLocked(c.activeBulkModelsLocked())
	c.applyStateConfigLocked()
	c.mu.Unlock()

	closeClients(evicted)
}

// EndBulkIndexing unregisters a project leaving bulk indexing.
func (c *EmbeddingCoordinator) EndBulkIndexing(projectID string) {
	c.mu.Lock()
	finishedModel := c.activeBulk[projectID]
	delete(c.activeBulk, projectID)

	// If another bulk project with a different model is waiting on a 1-slot machine, hand off
	if c.activeBulkModelID == finishedModel {
		c.activeBulkModelID = ""
		for _, mID := range c.activeBulk {
			c.activeBulkModelID = mID
			break
		}
	}
	c.applyStateConfigLocked()
	c.cond.Broadcast()
	c.mu.Unlock()
}

// BeginIncrementalUpdate registers an active file-watcher update.
func (c *EmbeddingCoordinator) BeginIncrementalUpdate(projectID, modelID string) {
	c.mu.Lock()
	c.activeWatchEdits++
	c.lastWatchEditAt = c.nowFunc()
	c.applyStateConfigLocked()
	c.mu.Unlock()
}

// EndIncrementalUpdate unregisters a completed file-watcher update.
func (c *EmbeddingCoordinator) EndIncrementalUpdate(projectID string) {
	c.mu.Lock()
	if c.activeWatchEdits > 0 {
		c.activeWatchEdits--
	}
	c.lastWatchEditAt = c.nowFunc()
	c.applyStateConfigLocked()
	c.mu.Unlock()
}

// WaitIfBulkPaused is called by Indexer's Wave Collector between waves.
// It yields cooperatively if:
//  1. A high-priority Search requested a model swap on a tight-VRAM machine, OR
//  2. On a 1-slot machine, another project is actively bulk-indexing with a different model.
func (c *EmbeddingCoordinator) WaitIfBulkPaused(ctx context.Context, modelID string) error {
	for {
		c.mu.Lock()
		if c.closed {
			c.mu.Unlock()
			return fmt.Errorf("coordinator closed")
		}

		pausedForSearch := c.pauseBulkRequests > 0
		otherBulkOwnsSlot := c.budget.maxResidentModels <= 1 &&
			c.activeBulkModelID != "" &&
			c.activeBulkModelID != modelID

		if !pausedForSearch && !otherBulkOwnsSlot {
			c.mu.Unlock()
			return nil
		}
		c.mu.Unlock()

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-c.stopChan:
			return fmt.Errorf("coordinator stopping")
		case <-time.After(25 * time.Millisecond):
		}
	}
}

// AcquireForSearch acquires a ref-counted client for an interactive search query.
// If loading a different model requires evicting a busy bulk-indexing model on a
// 1-slot machine, it cooperatively pauses bulk waves until the current batch finishes.
func (c *EmbeddingCoordinator) AcquireForSearch(ctx context.Context, meta *models.EmbeddingModelInfo) (embedding.EmbeddingClient, func(), error) {
	c.mu.Lock()
	c.lastSearchAt = c.nowFunc()
	c.mu.Unlock()
	return c.acquire(ctx, meta, true)
}

// AcquireForIndexing acquires a ref-counted client for background indexing or watcher updates.
func (c *EmbeddingCoordinator) AcquireForIndexing(ctx context.Context, meta *models.EmbeddingModelInfo) (embedding.EmbeddingClient, func(), error) {
	return c.acquire(ctx, meta, false)
}

func (c *EmbeddingCoordinator) acquire(ctx context.Context, meta *models.EmbeddingModelInfo, isSearch bool) (embedding.EmbeddingClient, func(), error) {
	if meta == nil || meta.ID == "" {
		return nil, nil, fmt.Errorf("embedding model metadata is required")
	}

	neededMB := estimateModelFootprintMB(meta)
	requestedBulkPause := false
	defer func() {
		if requestedBulkPause {
			c.mu.Lock()
			if c.pauseBulkRequests > 0 {
				c.pauseBulkRequests--
			}
			c.cond.Broadcast()
			c.mu.Unlock()
		}
	}()

	for {
		c.mu.Lock()
		if c.closed {
			c.mu.Unlock()
			return nil, nil, fmt.Errorf("embedding coordinator is closed")
		}

		// 1. Fast path: already loaded and alive
		if entry, ok := c.clients[meta.ID]; ok {
			if entry.client.IsClosed() {
				delete(c.clients, meta.ID)
			} else {
				entry.inFlight++
				entry.lastUsed = c.nowFunc()
				c.applyStateConfigLocked()
				cl := entry.client
				c.mu.Unlock()
				return cl, c.makeReleaseFunc(entry), nil
			}
		}

		// 2. Another goroutine is already loading this exact model -> wait for it
		if waitCh, isLoading := c.loading[meta.ID]; isLoading {
			c.mu.Unlock()
			select {
			case <-waitCh:
				continue
			case <-ctx.Done():
				return nil, nil, ctx.Err()
			case <-c.stopChan:
				return nil, nil, fmt.Errorf("coordinator stopping")
			case <-time.After(5 * time.Minute):
				return nil, nil, fmt.Errorf("timeout waiting for embedding model %s initialization", meta.ID)
			}
		}

		// 3. Check if we need to free memory/slots BEFORE loading this model
		if c.needsEvictionLocked(neededMB) {
			evicted := c.evictOneLRULocked(meta.ID)
			if len(evicted) > 0 {
				c.mu.Unlock()
				closeClients(evicted)
				continue
			}

			// All currently loaded models have inFlight > 0!
			// If this is a high-priority Search, signal cooperative bulk pause so
			// the running bulk wave yields between batches (~100ms).
			if isSearch && !requestedBulkPause {
				c.pauseBulkRequests++
				requestedBulkPause = true
			}
			c.mu.Unlock()

			select {
			case <-ctx.Done():
				return nil, nil, ctx.Err()
			case <-c.stopChan:
				return nil, nil, fmt.Errorf("coordinator stopping")
			case <-time.After(25 * time.Millisecond):
				continue
			}
		}

		// 4. Reserve loading slot and create the new client outside mutex
		waitCh := make(chan struct{})
		c.loading[meta.ID] = waitCh
		if c.loadingFootprint == nil {
			c.loadingFootprint = make(map[string]int)
		}
		c.loadingFootprint[meta.ID] = neededMB
		c.mu.Unlock()

		newClient, err := c.factory(meta)

		c.mu.Lock()
		delete(c.loading, meta.ID)
		delete(c.loadingFootprint, meta.ID)
		close(waitCh)

		if err != nil {
			c.cond.Broadcast()
			c.mu.Unlock()
			return nil, nil, err
		}

		if c.closed {
			c.cond.Broadcast()
			c.mu.Unlock()
			_ = newClient.Close()
			return nil, nil, fmt.Errorf("embedding coordinator is closed")
		}

		entry := &managedEmbeddingClient{
			client:      newClient,
			modelID:     meta.ID,
			footprintMB: neededMB,
			inFlight:    1,
			lastUsed:    c.nowFunc(),
		}
		c.clients[meta.ID] = entry
		c.applyStateConfigLocked()
		c.cond.Broadcast()
		c.mu.Unlock()

		return newClient, c.makeReleaseFunc(entry), nil
	}
}

func (c *EmbeddingCoordinator) makeReleaseFunc(entry *managedEmbeddingClient) func() {
	var once sync.Once
	return func() {
		once.Do(func() {
			var toClose embedding.EmbeddingClient
			c.mu.Lock()
			if entry != nil {
				if entry.inFlight > 0 {
					entry.inFlight--
				}
				entry.lastUsed = c.nowFunc()
				if entry.retired && entry.inFlight == 0 {
					toClose = entry.client
				}
			}
			c.cond.Broadcast()
			c.mu.Unlock()

			if toClose != nil {
				_ = toClose.Close()
			}
		})
	}
}

// RunMaintenancePass evicts idle models past TTL and refreshes dynamic VRAM throttling.
func (c *EmbeddingCoordinator) RunMaintenancePass() {
	highPressure := c.isUnderVRAMPressure()

	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}

	ttl := c.idleTTL
	if highPressure {
		ttl = c.pressureIdleTTL
	}

	now := c.nowFunc()
	var toClose []embedding.EmbeddingClient
	for id, entry := range c.clients {
		if entry.inFlight == 0 && entry.client.PendingWork() == 0 && now.Sub(entry.lastUsed) >= ttl {
			log.Printf("EmbeddingCoordinator (Eco-Mode): Unloading idle model %s (idle=%s, highPressure=%v)",
				id, now.Sub(entry.lastUsed).Round(time.Second), highPressure)
			toClose = append(toClose, entry.client)
			delete(c.clients, id)
		}
	}

	c.applyStateConfigWithPressureLocked(highPressure)
	c.cond.Broadcast()
	c.mu.Unlock()

	closeClients(toClose)
}

func (c *EmbeddingCoordinator) isUnderVRAMPressure() bool {
	if c.budget.totalGPUVRAMMB <= 0 || c.liveUsedVRAMFunc == nil {
		return false
	}
	used := c.liveUsedVRAMFunc()
	if used <= 0 {
		return false
	}
	return float64(used)/float64(c.budget.totalGPUVRAMMB) > 0.82
}

func (c *EmbeddingCoordinator) applyStateConfigLocked() {
	c.applyStateConfigWithPressureLocked(false)
}

func (c *EmbeddingCoordinator) applyStateConfigWithPressureLocked(highPressure bool) {
	if len(c.clients) == 0 {
		return
	}
	state := c.currentStateLocked()
	cfg := c.workloadConfigForState(state, highPressure)
	for _, entry := range c.clients {
		entry.client.ApplyWorkloadConfig(cfg)
	}
}

func (c *EmbeddingCoordinator) workloadConfigForState(state CoordinatorState, highPressure bool) embedding.WorkloadConfig {
	tokens := c.budget.bulkMaxTokens
	maxBatch := c.budget.bulkMaxBatch
	if highPressure {
		tokens = maxInt(512, tokens/2)
		maxBatch = maxInt(4, maxBatch/2)
	}

	switch state {
	case StateBulkIndexing:
		return embedding.WorkloadConfig{
			MaxTokensPerBatch: tokens,
			MaxBatchSize:      maxBatch,
			InterBatchPause:   0, // High-priority searches pre-empt via highPrioGpuChan with 0ms wait
		}
	case StateIncrementalWatch:
		return embedding.WorkloadConfig{
			MaxTokensPerBatch: maxInt(256, tokens/2),
			MaxBatchSize:      maxInt(4, maxBatch/2),
			InterBatchPause:   15 * time.Millisecond,
		}
	default: // StateSearchOnly, StateIdle
		return embedding.WorkloadConfig{
			MaxTokensPerBatch: 512,
			MaxBatchSize:      4,
			InterBatchPause:   0,
		}
	}
}

func (c *EmbeddingCoordinator) needsEvictionLocked(neededMB int) bool {
	resident := len(c.clients) + len(c.loading)
	if resident == 0 {
		return false
	}
	if resident >= c.budget.maxResidentModels {
		return true
	}
	totalMB := 0
	for _, entry := range c.clients {
		totalMB += entry.footprintMB
	}
	for _, mb := range c.loadingFootprint {
		totalMB += mb
	}
	return totalMB+neededMB > c.budget.appVRAMBudgetMB
}

// evictOneLRULocked removes the least-recently-used idle (inFlight == 0) model.
func (c *EmbeddingCoordinator) evictOneLRULocked(exceptModelID string) []embedding.EmbeddingClient {
	type candidate struct {
		id       string
		lastUsed time.Time
	}
	var candidates []candidate
	for id, entry := range c.clients {
		if id == exceptModelID {
			continue
		}
		if entry.inFlight == 0 && entry.client.PendingWork() == 0 {
			candidates = append(candidates, candidate{id: id, lastUsed: entry.lastUsed})
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].lastUsed.Before(candidates[j].lastUsed)
	})

	victimID := candidates[0].id
	victim := c.clients[victimID]
	delete(c.clients, victimID)
	log.Printf("EmbeddingCoordinator: Pre-load LRU eviction of idle model %s (%d MB) to make room for %s",
		victimID, victim.footprintMB, exceptModelID)
	return []embedding.EmbeddingClient{victim.client}
}

func (c *EmbeddingCoordinator) activeBulkModelsLocked() map[string]bool {
	keep := make(map[string]bool, len(c.activeBulk))
	for _, mID := range c.activeBulk {
		keep[mID] = true
	}
	return keep
}

func (c *EmbeddingCoordinator) collectIdleEvictionsExceptLocked(keep map[string]bool) []embedding.EmbeddingClient {
	var toClose []embedding.EmbeddingClient
	for id, entry := range c.clients {
		if keep[id] {
			continue
		}
		if entry.inFlight == 0 && entry.client.PendingWork() == 0 {
			toClose = append(toClose, entry.client)
			delete(c.clients, id)
		}
	}
	return toClose
}

// estimateModelFootprintMB estimates real resident VRAM/RAM usage from the
// actual ONNX weight file on disk (weights * 2.2 for session buffers/activations),
// falling back to metadata or a conservative 1500 MB default for custom models.
func estimateModelFootprintMB(meta *models.EmbeddingModelInfo) int {
	if meta != nil && meta.LocalPath != "" {
		if info, err := os.Stat(meta.LocalPath); err == nil && info.Size() > 0 {
			mb := int(float64(info.Size()) / (1024.0 * 1024.0) * 2.2)
			if mb < 256 {
				mb = 256
			}
			return mb
		}
	}
	if meta != nil && meta.RAMRequirementBytes > 0 {
		mb := int(meta.RAMRequirementBytes / (1024 * 1024))
		if mb >= 256 {
			return mb
		}
	}
	return 1500
}

func closeClients(clients []embedding.EmbeddingClient) {
	for _, cl := range clients {
		if cl != nil {
			if err := cl.Close(); err != nil {
				log.Printf("EmbeddingCoordinator: error closing evicted client: %v", err)
			}
		}
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
