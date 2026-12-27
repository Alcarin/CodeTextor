/*
  File: project_registry.go
  Purpose: Centralized in-memory project registry, one-time migration tracking, and live state hydration.
  Author: CodeTextor project
*/

package services

import (
	"CodeTextor/backend/internal/store"
	"CodeTextor/backend/pkg/models"
	"log"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func projectIDFromDBPath(dbPath string) (string, bool) {
	base := filepath.Base(dbPath)
	if !strings.HasPrefix(base, "project-") || !strings.HasSuffix(base, ".db") {
		return "", false
	}
	id := strings.TrimSuffix(strings.TrimPrefix(base, "project-"), ".db")
	if id == "" {
		return "", false
	}
	return id, true
}

func cloneProject(p *models.Project) *models.Project {
	if p == nil {
		return nil
	}
	cp := *p
	if p.Config.IncludePaths != nil {
		cp.Config.IncludePaths = append([]string(nil), p.Config.IncludePaths...)
	}
	if p.Config.ExcludePatterns != nil {
		cp.Config.ExcludePatterns = append([]string(nil), p.Config.ExcludePatterns...)
	}
	if p.Config.FileExtensions != nil {
		cp.Config.FileExtensions = append([]string(nil), p.Config.FileExtensions...)
	}
	if p.Config.EmbeddingModelInfo != nil {
		cp.Config.EmbeddingModelInfo = p.Config.EmbeddingModelInfo.Clone()
	}
	if p.Stats != nil {
		st := *p.Stats
		if p.Stats.LastIndexedAt != nil {
			t := *p.Stats.LastIndexedAt
			st.LastIndexedAt = &t
		}
		if p.Stats.LastEmbeddingModel != nil {
			st.LastEmbeddingModel = p.Stats.LastEmbeddingModel.Clone()
		}
		if p.Stats.EmbeddingModels != nil {
			st.EmbeddingModels = make([]models.ProjectEmbeddingModelUsage, len(p.Stats.EmbeddingModels))
			for i, usage := range p.Stats.EmbeddingModels {
				st.EmbeddingModels[i] = usage
				if usage.ModelInfo != nil {
					st.EmbeddingModels[i].ModelInfo = usage.ModelInfo.Clone()
				}
			}
		}
		cp.Stats = &st
	}
	return &cp
}

func (s *ProjectService) ensureProjectMigrated(dbPath string) error {
	s.mu.Lock()
	if s.migratedDBPaths == nil {
		s.migratedDBPaths = make(map[string]bool)
	}
	alreadyMigrated := s.migratedDBPaths[dbPath]
	s.mu.Unlock()

	if alreadyMigrated {
		return nil
	}

	if err := store.RunVectorMigrations(dbPath); err != nil {
		return err
	}

	s.mu.Lock()
	s.migratedDBPaths[dbPath] = true
	s.mu.Unlock()
	return nil
}

func (s *ProjectService) markDBPathMigrated(dbPath string) {
	s.mu.Lock()
	if s.migratedDBPaths == nil {
		s.migratedDBPaths = make(map[string]bool)
	}
	s.migratedDBPaths[dbPath] = true
	s.mu.Unlock()
}

func (s *ProjectService) loadAndCacheProject(dbPath string) (*models.Project, error) {
	if err := s.ensureProjectMigrated(dbPath); err != nil {
		return nil, err
	}

	project, err := store.LoadProjectMetadata(dbPath)
	if err != nil {
		return nil, err
	}

	if len(project.Config.IncludePaths) == 0 {
		project.Config.IncludePaths = []string{"."}
	}
	if err := s.ensureEmbeddingModelSnapshot(&project.Config); err != nil {
		return nil, err
	}

	stats := &models.ProjectStats{}
	if project.ExpectedFiles > 0 {
		stats.IndexingProgress = float64(project.ProcessedFiles) / float64(project.ExpectedFiles)
	}
	if lastIndexedUnix, err := store.LoadProjectLastIndexedAt(dbPath); err == nil && lastIndexedUnix > 0 {
		t := time.Unix(lastIndexedUnix, 0)
		stats.LastIndexedAt = &t
		stats.LastIndexedAtUnix = lastIndexedUnix
	}
	project.Stats = stats

	s.putCachedProject(project)
	return cloneProject(project), nil
}

func (s *ProjectService) putCachedProject(project *models.Project) {
	if project == nil {
		return
	}
	s.mu.Lock()
	if s.projectCache == nil {
		s.projectCache = make(map[string]*models.Project)
	}
	if s.knownProjects == nil {
		s.knownProjects = make(map[string]string)
	}
	cached := cloneProject(project)
	if existing, ok := s.projectCache[project.ID]; ok && existing.Stats != nil {
		if cached.Stats == nil {
			cached.Stats = cloneProject(existing).Stats
		} else if cached.Stats.LastIndexedAtUnix == 0 && existing.Stats.LastIndexedAtUnix > 0 {
			cached.Stats.LastIndexedAtUnix = existing.Stats.LastIndexedAtUnix
			if existing.Stats.LastIndexedAt != nil {
				t := *existing.Stats.LastIndexedAt
				cached.Stats.LastIndexedAt = &t
			}
		}
	}
	s.projectCache[project.ID] = cached
	s.knownProjects[project.ID] = project.Name
	s.mu.Unlock()
}

func (s *ProjectService) removeCachedProject(projectID string) {
	dbPath := s.projectDBPath(projectID)
	s.mu.Lock()
	delete(s.projectCache, projectID)
	delete(s.knownProjects, projectID)
	delete(s.migratedDBPaths, dbPath)
	s.mu.Unlock()
}

func (s *ProjectService) hydrateProjectLiveState(p *models.Project) *models.Project {
	cp := cloneProject(p)
	if cp.Stats == nil {
		cp.Stats = &models.ProjectStats{}
	}

	progress, found := s.indexerManager.GetIndexingProgress(cp.ID)
	if found {
		cp.IsIndexing = progress.Status == models.IndexingStatusIndexing || progress.Status == models.IndexingStatusLinking
		cp.Stats.IsIndexing = cp.IsIndexing
		if progress.Status == models.IndexingStatusLinking && progress.LinkingTotal > 0 {
			cp.Stats.IndexingProgress = float64(progress.LinkingProcessed) / float64(progress.LinkingTotal)
		} else if progress.TotalFiles > 0 {
			cp.Stats.IndexingProgress = float64(progress.ProcessedFiles) / float64(progress.TotalFiles)
			cp.Stats.TotalFiles = int(progress.TotalFiles)
		}
	} else {
		cp.IsIndexing = false
		cp.Stats.IsIndexing = false
		if cp.ExpectedFiles > 0 {
			cp.Stats.IndexingProgress = float64(cp.ProcessedFiles) / float64(cp.ExpectedFiles)
		}
	}

	return cp
}

func (s *ProjectService) getCachedProject(projectID string) (*models.Project, bool) {
	s.mu.Lock()
	p, ok := s.projectCache[projectID]
	var cp *models.Project
	if ok {
		cp = cloneProject(p)
	}
	s.mu.Unlock()
	if !ok {
		return nil, false
	}
	return s.hydrateProjectLiveState(cp), true
}

func (s *ProjectService) getCachedProjects() []*models.Project {
	s.mu.Lock()
	snapshot := make([]*models.Project, 0, len(s.projectCache))
	for _, p := range s.projectCache {
		snapshot = append(snapshot, cloneProject(p))
	}
	s.mu.Unlock()

	projects := make([]*models.Project, 0, len(snapshot))
	for _, p := range snapshot {
		projects = append(projects, s.hydrateProjectLiveState(p))
	}
	sort.Slice(projects, func(i, j int) bool {
		return projects[i].CreatedAt > projects[j].CreatedAt
	})
	return projects
}

// reconcileProjectsRegistry synchronizes the in-memory project cache and open stores
// with the project databases currently present in indexesDir.
// Existing cached projects are NOT re-migrated or re-queried.
func (s *ProjectService) reconcileProjectsRegistry() (added, removed []string, err error) {
	s.registryMu.Lock()
	defer s.registryMu.Unlock()

	dbPaths, err := store.ListProjectDBPaths(s.indexesDir)
	if err != nil {
		return nil, nil, err
	}

	presentByID := make(map[string]string, len(dbPaths))
	for _, path := range dbPaths {
		if id, ok := projectIDFromDBPath(path); ok {
			presentByID[id] = path
		}
	}

	// Load only newly discovered project databases.
	for id, path := range presentByID {
		s.mu.Lock()
		_, cached := s.projectCache[id]
		s.mu.Unlock()
		if cached {
			continue
		}
		if _, loadErr := s.loadAndCacheProject(path); loadErr != nil {
			log.Printf("Failed to load project database %s: %v", path, loadErr)
		}
	}

	// Build current snapshot map and collect removed IDs.
	s.mu.Lock()
	if s.projectCache == nil {
		s.projectCache = make(map[string]*models.Project)
	}
	presentNames := make(map[string]string, len(presentByID))
	var removedIDs []string
	for id, project := range s.projectCache {
		if _, exists := presentByID[id]; exists {
			presentNames[id] = project.Name
			continue
		}
		removedIDs = append(removedIDs, id)
	}
	prevKnown := s.knownProjects
	added, removed = diffKnownProjects(prevKnown, presentNames)
	s.knownProjects = presentNames

	for _, id := range removedIDs {
		delete(s.projectCache, id)
		delete(s.migratedDBPaths, s.projectDBPath(id))
	}
	s.registryInitialized = true
	s.mu.Unlock()

	// Stop indexers and close cached stores for removed databases.
	for _, id := range removedIDs {
		log.Printf("Stopping watcher and closing removed project store %s", id)
		s.indexerManager.StopIndexer(id)
		s.mu.Lock()
		if vs, ok := s.vectorStores[id]; ok {
			if closeErr := vs.Close(); closeErr != nil {
				log.Printf("Error closing removed vector store %s: %v", id, closeErr)
			}
			delete(s.vectorStores, id)
		}
		s.mu.Unlock()
	}

	return added, removed, nil
}

func (s *ProjectService) emitProjectsChanged(added, removed []string) {
	if s.eventEmitter == nil {
		return
	}
	s.eventEmitter("projects:changed", map[string]interface{}{
		"added":   added,
		"removed": removed,
	})
}
