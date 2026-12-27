package indexing

import (
	"CodeTextor/backend/internal/store"
	"CodeTextor/backend/pkg/models"
	"log"
	"sync"
	"sync/atomic"
	"time"
)

// Manager manages the lifecycle of indexing jobs for all projects.
type Manager struct {
	projectIndexers map[string]*Indexer
	projectDone     map[string]chan struct{}
	progressMap     sync.Map // Safely stores map[string]*models.IndexingProgress
	mu              sync.Mutex
	eventEmitter    func(string, interface{})
}

// NewManager creates a new IndexerManager.
func NewManager(eventEmitter func(string, interface{})) *Manager {
	return &Manager{
		projectIndexers: make(map[string]*Indexer),
		projectDone:     make(map[string]chan struct{}),
		eventEmitter:    eventEmitter,
	}
}

// StartIndexer starts a new indexing job for a given project.
// If an indexer is already running for the project, the existing one will be stopped first.
// This method ensures that only one indexer runs per project at a time.
func (m *Manager) StartIndexer(project *models.Project, files []*models.FilePreview, vectorStore *store.VectorStore, clientProvider ClientProvider, hooks *WorkloadHooks, onComplete func(models.IndexingStatus), onInitialScanComplete func(), onFileIndexed func(string)) error {
	m.mu.Lock()

	// If an indexer is already running, check if it's already busy with the same work
	if existingIndexer, exists := m.projectIndexers[project.ID]; exists {
		// If it's already indexing or in idle/watcher mode, don't stop it and don't restart it
		// This prevents frontend "refresh" calls from killing a running indexer.
		// Only stop if we specifically want to re-index (which is handled by StopIndexer calls before StartIndexer in ReindexProject).
		status := existingIndexer.GetProgress().Status
		if status == models.IndexingStatusPaused {
			m.mu.Unlock()
			existingIndexer.Resume()
			return nil
		}
		if status == models.IndexingStatusIndexing || status == models.IndexingStatusLinking || status == models.IndexingStatusIdle {
			m.mu.Unlock()
			return nil
		}
		// Otherwise, stop it and wait for its goroutine to exit before starting a replacement
		// on the same vectorStore.
		existingDone := m.projectDone[project.ID]
		delete(m.projectIndexers, project.ID)
		delete(m.projectDone, project.ID)
		m.mu.Unlock()

		stopIndexerAndWait(project.ID, existingIndexer, existingDone)

		m.mu.Lock()
		// Re-check if another caller started an indexer while we waited.
		if _, raced := m.projectIndexers[project.ID]; raced {
			m.mu.Unlock()
			return nil
		}
	}
	defer m.mu.Unlock()

	// Create and register the new indexer
	newIndexer, err := NewIndexer(project, vectorStore, clientProvider, m.eventEmitter)
	if err != nil {
		return err
	}
	newIndexer.WorkloadHooks = hooks
	newIndexer.OnInitialScanComplete = onInitialScanComplete
	newIndexer.OnFileIndexed = onFileIndexed
	done := make(chan struct{})
	m.projectIndexers[project.ID] = newIndexer
	m.projectDone[project.ID] = done
	m.progressMap.Store(project.ID, newIndexer.progress)

	// Start the indexer in a goroutine
	go func() {
		defer close(done)
		newIndexer.Run(files)
		if onComplete != nil {
			onComplete(newIndexer.GetProgress().Status)
		}

		// Clean up when done
		m.mu.Lock()
		// Only delete if this indexer is still the registered one
		// (it might have been replaced by another StartIndexer call)
		if currentIndexer, exists := m.projectIndexers[project.ID]; exists && currentIndexer == newIndexer {
			delete(m.projectIndexers, project.ID)
			delete(m.projectDone, project.ID)
		}
		m.mu.Unlock()
	}()

	return nil
}

// StopIndexer stops the indexing job for a given project and waits for its
// goroutine to exit (up to a safety timeout) so callers such as ReindexProject
// do not reset the database while the old indexer is still writing.
func (m *Manager) StopIndexer(projectID string) {
	m.mu.Lock()
	indexer, exists := m.projectIndexers[projectID]
	done := m.projectDone[projectID]
	if exists {
		delete(m.projectIndexers, projectID)
		delete(m.projectDone, projectID)
	}
	m.mu.Unlock()

	if !exists {
		return
	}

	stopIndexerAndWait(projectID, indexer, done)
}

func stopIndexerAndWait(projectID string, indexer *Indexer, done chan struct{}) {
	indexer.Stop()
	if done != nil {
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			log.Printf("Warning: timed out waiting for indexer %s to stop", projectID)
		}
	}
}

// ClearProgress removes the progress tracking for a given project.
func (m *Manager) ClearProgress(projectID string) {
	m.progressMap.Delete(projectID)
}

// GetIndexingProgress retrieves the current indexing progress for a project.
func (m *Manager) GetIndexingProgress(projectID string) (models.IndexingProgress, bool) {
	m.mu.Lock()
	indexer, exists := m.projectIndexers[projectID]
	m.mu.Unlock()

	if exists {
		return indexer.GetProgress(), true
	}

	progress, found := m.progressMap.Load(projectID)
	if !found {
		return models.IndexingProgress{}, false
	}
	
	// If the indexer is gone, we still have the last pointer in progressMap.
	// Since no one is writing to it anymore (indexer is dead), it's safe-ish,
	// but let's be consistent and return a copy.
	p := progress.(*models.IndexingProgress)
	return models.IndexingProgress{
		TotalFiles:       atomic.LoadInt32(&p.TotalFiles),
		ProcessedFiles:   atomic.LoadInt32(&p.ProcessedFiles),
		LinkingTotal:     atomic.LoadInt32(&p.LinkingTotal),
		LinkingProcessed: atomic.LoadInt32(&p.LinkingProcessed),
		CurrentFile:      p.CurrentFile,
		Status:           p.Status,
		Error:            p.Error,
	}, true
}

// SetLinkingProgress updates the symbol linking progress for an active project indexer.
func (m *Manager) SetLinkingProgress(projectID string, processed, total int32) {
	m.mu.Lock()
	indexer, exists := m.projectIndexers[projectID]
	m.mu.Unlock()
	if exists {
		indexer.setLinkingProgress(processed, total)
	}
}

// IsProjectIndexing returns true if an indexer is currently active for the given project.
func (m *Manager) IsProjectIndexing(projectID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, exists := m.projectIndexers[projectID]
	return exists
}

// PauseIndexer pauses the active indexing job for a given project.
func (m *Manager) PauseIndexer(projectID string) bool {
	m.mu.Lock()
	indexer, exists := m.projectIndexers[projectID]
	m.mu.Unlock()
	if !exists {
		return false
	}
	return indexer.Pause()
}

// ResumeIndexer resumes a paused indexing job for a given project.
func (m *Manager) ResumeIndexer(projectID string) bool {
	m.mu.Lock()
	indexer, exists := m.projectIndexers[projectID]
	m.mu.Unlock()
	if !exists {
		return false
	}
	return indexer.Resume()
}

// HasActiveIndexer returns true if the project has a running indexer or active file watcher.
func (m *Manager) HasActiveIndexer(projectID string) bool {
	m.mu.Lock()
	indexer, exists := m.projectIndexers[projectID]
	m.mu.Unlock()
	if !exists {
		return false
	}
	status := indexer.GetProgress().Status
	return status == models.IndexingStatusIndexing || status == models.IndexingStatusLinking || status == models.IndexingStatusPaused || status == models.IndexingStatusIdle
}
