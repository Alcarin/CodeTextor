/*
  File: indexes_watcher.go
  Purpose: Watch the indexes directory for project database additions/removals and notify the UI.
  Author: CodeTextor project
*/

package services

import (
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
		s.emitProjectsChanged(added, removed)
	})
	if err != nil {
		log.Printf("Warning: failed to start indexes watcher on %s: %v", s.indexesDir, err)
		return
	}

	s.mu.Lock()
	s.indexesWatcherStop = stopCh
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
	added, removed, err := s.reconcileProjectsRegistry()
	if err != nil {
		log.Printf("Warning: failed to reconcile project watchers: %v", err)
		return nil, nil
	}

	for _, project := range s.getCachedProjects() {
		if project.Config.ContinuousIndexing && !s.indexerManager.HasActiveIndexer(project.ID) {
			log.Printf("Auto-starting indexing for discovered project %s (%s)", project.Name, project.ID)
			if err := s.StartIndexing(project.ID); err != nil {
				log.Printf("Failed to auto-start indexing for project %s: %v", project.ID, err)
			}
		}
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
