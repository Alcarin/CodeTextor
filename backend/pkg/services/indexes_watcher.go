/*
  File: indexes_watcher.go
  Purpose: Watch the indexes directory for project database additions/removals and notify the UI.
  Author: CodeTextor project
*/

package services

import (
	"CodeTextor/backend/pkg/models"
	"log"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
)

const indexesWatchDebounce = 250 * time.Millisecond

// isProjectDBFile returns true only for SQLite project database files (*.db),
// ignoring transient WAL/SHM/journal sidecars created during normal writes.
func isProjectDBFile(path string) bool {
	return strings.HasSuffix(strings.ToLower(filepath.Base(path)), ".db")
}

func (s *ProjectService) startIndexesWatcher() {
	if s.eventEmitter == nil || strings.TrimSpace(s.indexesDir) == "" {
		return
	}

	stopCh, err := watchIndexesDir(s.indexesDir, indexesWatchDebounce, func() {
		added, removed := s.reconcileProjectWatchers()
		s.eventEmitter("projects:changed", map[string]interface{}{
			"added":   added,
			"removed": removed,
		})
	})
	if err != nil {
		log.Printf("Warning: failed to start indexes watcher on %s: %v", s.indexesDir, err)
		return
	}

	s.mu.Lock()
	s.indexesWatcherStop = stopCh
	s.mu.Unlock()
}

func (s *ProjectService) setKnownProjects(projects []*models.Project) {
	known := make(map[string]string, len(projects))
	for _, p := range projects {
		known[p.ID] = p.Name
	}
	s.mu.Lock()
	s.knownProjects = known
	s.mu.Unlock()
}

func (s *ProjectService) recordKnownProject(id, name string) {
	s.mu.Lock()
	if s.knownProjects == nil {
		s.knownProjects = make(map[string]string)
	}
	s.knownProjects[id] = name
	s.mu.Unlock()
}

func (s *ProjectService) removeKnownProject(id string) {
	s.mu.Lock()
	delete(s.knownProjects, id)
	s.mu.Unlock()
}

func diffKnownProjects(prev, curr map[string]string) (added, removed []string) {
	if prev == nil {
		return nil, nil
	}
	for id, name := range curr {
		if _, existed := prev[id]; !existed {
			added = append(added, name)
		}
	}
	for id, name := range prev {
		if _, exists := curr[id]; !exists {
			removed = append(removed, name)
		}
	}
	return added, removed
}

// reconcileProjectWatchers ensures externally added/removed project databases have
// matching active continuous indexers and no stale open VectorStore handles.
// It returns project names added or removed externally since the last snapshot.
func (s *ProjectService) reconcileProjectWatchers() (added, removed []string) {
	projects, err := s.ListProjects()
	if err != nil {
		log.Printf("Warning: failed to reconcile project watchers: %v", err)
		return nil, nil
	}

	present := make(map[string]string, len(projects))
	for _, project := range projects {
		present[project.ID] = project.Name
		if project.Config.ContinuousIndexing && !s.indexerManager.HasActiveIndexer(project.ID) {
			log.Printf("Auto-starting indexing for discovered project %s (%s)", project.Name, project.ID)
			if err := s.StartIndexing(project.ID); err != nil {
				log.Printf("Failed to auto-start indexing for project %s: %v", project.ID, err)
			}
		}
	}

	// Stop indexers and release cached stores for databases removed externally.
	s.mu.Lock()
	added, removed = diffKnownProjects(s.knownProjects, present)
	s.knownProjects = present
	var removedIDs []string
	for id := range s.vectorStores {
		if _, ok := present[id]; !ok {
			removedIDs = append(removedIDs, id)
		}
	}
	s.mu.Unlock()

	for _, id := range removedIDs {
		log.Printf("Stopping watcher and closing removed project store %s", id)
		s.indexerManager.StopIndexer(id)
		s.mu.Lock()
		if vs, ok := s.vectorStores[id]; ok {
			if err := vs.Close(); err != nil {
				log.Printf("Error closing removed vector store %s: %v", id, err)
			}
			delete(s.vectorStores, id)
		}
		s.mu.Unlock()
	}

	return added, removed
}

func (s *ProjectService) stopIndexesWatcher() {
	s.mu.Lock()
	stopCh := s.indexesWatcherStop
	s.indexesWatcherStop = nil
	s.mu.Unlock()

	if stopCh != nil {
		close(stopCh)
	}
}

func watchIndexesDir(dir string, debounce time.Duration, onChange func()) (chan struct{}, error) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	if err := watcher.Add(dir); err != nil {
		watcher.Close()
		return nil, err
	}

	stopCh := make(chan struct{})
	go func() {
		defer watcher.Close()

		var timer *time.Timer
		var timerC <-chan time.Time
		stopTimer := func() {
			if timer != nil {
				if !timer.Stop() {
					select {
					case <-timer.C:
					default:
					}
				}
				timer = nil
				timerC = nil
			}
		}
		defer stopTimer()

		for {
			select {
			case <-stopCh:
				return
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}
				if !event.Has(fsnotify.Create) && !event.Has(fsnotify.Remove) && !event.Has(fsnotify.Rename) {
					continue
				}
				if !isProjectDBFile(event.Name) {
					continue
				}
				stopTimer()
				timer = time.NewTimer(debounce)
				timerC = timer.C
			case <-timerC:
				timer = nil
				timerC = nil
				onChange()
			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				log.Printf("Warning: indexes watcher error: %v", err)
			}
		}
	}()

	return stopCh, nil
}
