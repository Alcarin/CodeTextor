package main

import (
	"context"
	"testing"

	"CodeTextor/backend/pkg/models"
	"CodeTextor/backend/pkg/services"
	"CodeTextor/backend/pkg/utils"

	"github.com/stretchr/testify/assert"
)

// MockProjectServiceAPI for testing App methods
type MockProjectServiceAPI struct {
	CreateProjectFunc            func(req services.CreateProjectRequest) (*models.Project, error)
	GetProjectFunc               func(projectID string) (*models.Project, error)
	ListProjectsFunc             func() ([]*models.Project, error)
	UpdateProjectFunc            func(req services.UpdateProjectRequest) (*models.Project, error)
	UpdateProjectConfigFunc      func(projectID string, config models.ProjectConfig) (*models.Project, error)
	DeleteProjectFunc            func(projectID string) error
	ProjectExistsFunc            func(projectID string) (bool, error)
	SetSelectedProjectFunc       func(projectID string) error
	GetSelectedProjectFunc       func() (*models.Project, error)
	ClearSelectedProjectFunc     func() error
	SetProjectIndexingFunc       func(projectID string, enabled bool) error
	GetFilePreviewsFunc          func(projectID string, config models.ProjectConfig) ([]*models.FilePreview, error)
	GetProjectStructureFunc      func(projectID string, subPath string, depth int) ([]*models.FilePreview, error)
	GetFileOutlineFunc           func(projectID, path string, depth int) ([]*models.OutlineNode, error)
	GetFileChunksFunc            func(projectID, path string) ([]*models.Chunk, error)
	GetChunkByIDFunc             func(projectID, chunkID string) (*models.Chunk, error)
	GetChunksByIDFuzzyFunc       func(projectID, chunkID string) ([]*models.Chunk, error)
	GetOutlineTimestampsFunc     func(projectID string) (map[string]int64, error)
	ReadFileContentFunc          func(projectID, relativePath string) (string, error)
	StartIndexingFunc            func(projectID string) error
	PauseIndexingFunc            func(projectID string) error
	ResumeIndexingFunc           func(projectID string) error
	ResetProjectIndexFunc        func(projectID string) error
	ReindexProjectFunc           func(projectID string) error
	StopIndexingFunc             func(projectID string) error
	GetIndexingProgressFunc      func(projectID string) (models.IndexingProgress, error)
	GetGitIgnorePatternsFunc     func(projectID string) ([]string, error)
	GetProjectStatsFunc          func(projectID string) (*models.ProjectStats, error)
	GetAllProjectsStatsFunc      func() (*models.ProjectStats, error)
	ListEmbeddingModelsFunc      func() ([]*models.EmbeddingModelInfo, error)
	SaveEmbeddingModelFunc       func(model models.EmbeddingModelInfo) (*models.EmbeddingModelInfo, error)
	DownloadEmbeddingModelFunc       func(modelID string) (*models.EmbeddingModelInfo, error)
	DeleteEmbeddingModelDownloadFunc func(modelID string) (*models.EmbeddingModelInfo, error)
	GetEmbeddingCapabilitiesFunc func() (*models.EmbeddingCapabilities, error)
	GetONNXRuntimeSettingsFunc   func() (*models.ONNXRuntimeSettings, error)
	UpdateONNXRuntimeSettingsFunc func(path string) (*models.ONNXRuntimeSettings, error)
	TestONNXRuntimePathFunc           func(path string) (*models.ONNXRuntimeTestResult, error)
	DownloadONNXRuntimeFunc           func() error
	GetLlamaCppRuntimeSettingsFunc    func() (*models.LlamaCppRuntimeSettings, error)
	UpdateLlamaCppRuntimeSettingsFunc func(path string) (*models.LlamaCppRuntimeSettings, error)
	TestLlamaCppRuntimePathFunc       func(path string) (*models.LlamaCppRuntimeTestResult, error)
	DownloadLlamaCppRuntimeFunc       func() error
	SearchFunc                   func(projectID string, query string, k int) (*models.SearchResponse, error)
	GrepSearchFunc               func(projectID string, query string, isRegex bool, subPath string, limit int) (*models.GrepSearchResponse, error)
	GetRecentChangesFunc         func(projectID string, limit int) (*models.RecentChangesResponse, error)
	GetProjectSummaryFunc        func(projectID string) (*models.ProjectSummary, error)
	FindReferencesFunc           func(projectID, nodeID, symbolName, path string) (*models.SymbolReferencesResponse, error)
	GetCallGraphFunc             func(projectID, nodeID, symbolName, path string, direction string, depth int) (*models.CallGraphResponse, error)
	FindImplementationsFunc      func(projectID, nodeID string) (*models.FindImplementationsResponse, error)
	FindTodosFunc                func(projectID string) (*models.FindTodosResponse, error)
	GetPackageGraphFunc          func(projectID string, depth int) (models.PackageGraphResponse, error)
	GetSupportedExtensionsFunc   func() []string
	GetIndexedFilesFunc          func(projectID string) ([]*models.IndexedFile, error)
	CloseFunc                    func() error
}

func (m *MockProjectServiceAPI) CreateProject(req services.CreateProjectRequest) (*models.Project, error) {
	if m.CreateProjectFunc != nil {
		return m.CreateProjectFunc(req)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) GetProject(projectID string) (*models.Project, error) {
	if m.GetProjectFunc != nil {
		return m.GetProjectFunc(projectID)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) ListProjects() ([]*models.Project, error) {
	if m.ListProjectsFunc != nil {
		return m.ListProjectsFunc()
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) UpdateProject(req services.UpdateProjectRequest) (*models.Project, error) {
	if m.UpdateProjectFunc != nil {
		return m.UpdateProjectFunc(req)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) UpdateProjectConfig(projectID string, config models.ProjectConfig) (*models.Project, error) {
	if m.UpdateProjectConfigFunc != nil {
		return m.UpdateProjectConfigFunc(projectID, config)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) DeleteProject(projectID string) error {
	if m.DeleteProjectFunc != nil {
		return m.DeleteProjectFunc(projectID)
	}
	return nil
}
func (m *MockProjectServiceAPI) ProjectExists(projectID string) (bool, error) {
	if m.ProjectExistsFunc != nil {
		return m.ProjectExistsFunc(projectID)
	}
	return false, nil
}
func (m *MockProjectServiceAPI) SetSelectedProject(projectID string) error {
	if m.SetSelectedProjectFunc != nil {
		return m.SetSelectedProjectFunc(projectID)
	}
	return nil
}
func (m *MockProjectServiceAPI) GetSelectedProject() (*models.Project, error) {
	if m.GetSelectedProjectFunc != nil {
		return m.GetSelectedProjectFunc()
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) ClearSelectedProject() error {
	if m.ClearSelectedProjectFunc != nil {
		return m.ClearSelectedProjectFunc()
	}
	return nil
}
func (m *MockProjectServiceAPI) SetProjectIndexing(projectID string, enabled bool) error {
	if m.SetProjectIndexingFunc != nil {
		return m.SetProjectIndexingFunc(projectID, enabled)
	}
	return nil
}
func (m *MockProjectServiceAPI) GetFilePreviews(projectID string, config models.ProjectConfig) ([]*models.FilePreview, error) {
	if m.GetFilePreviewsFunc != nil {
		return m.GetFilePreviewsFunc(projectID, config)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) GetProjectStructure(projectID string, subPath string, depth int) ([]*models.FilePreview, error) {
	if m.GetProjectStructureFunc != nil {
		return m.GetProjectStructureFunc(projectID, subPath, depth)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) GetFileOutline(projectID, path string, depth int) ([]*models.OutlineNode, error) {
	if m.GetFileOutlineFunc != nil {
		return m.GetFileOutlineFunc(projectID, path, depth)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) GetFileChunks(projectID, path string) ([]*models.Chunk, error) {
	if m.GetFileChunksFunc != nil {
		return m.GetFileChunksFunc(projectID, path)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) GetChunkByID(projectID, chunkID string) (*models.Chunk, error) {
	if m.GetChunkByIDFunc != nil {
		return m.GetChunkByIDFunc(projectID, chunkID)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) GetChunksByIDFuzzy(projectID, chunkID string) ([]*models.Chunk, error) {
	if m.GetChunksByIDFuzzyFunc != nil {
		return m.GetChunksByIDFuzzyFunc(projectID, chunkID)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) GetOutlineTimestamps(projectID string) (map[string]int64, error) {
	if m.GetOutlineTimestampsFunc != nil {
		return m.GetOutlineTimestampsFunc(projectID)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) ReadFileContent(projectID, relativePath string) (string, error) {
	if m.ReadFileContentFunc != nil {
		return m.ReadFileContentFunc(projectID, relativePath)
	}
	return "", nil
}
func (m *MockProjectServiceAPI) StartIndexing(projectID string) error {
	if m.StartIndexingFunc != nil {
		return m.StartIndexingFunc(projectID)
	}
	return nil
}

func (m *MockProjectServiceAPI) PauseIndexing(projectID string) error {
	if m.PauseIndexingFunc != nil {
		return m.PauseIndexingFunc(projectID)
	}
	return nil
}

func (m *MockProjectServiceAPI) ResumeIndexing(projectID string) error {
	if m.ResumeIndexingFunc != nil {
		return m.ResumeIndexingFunc(projectID)
	}
	return nil
}
func (m *MockProjectServiceAPI) ResetProjectIndex(projectID string) error {
	if m.ResetProjectIndexFunc != nil {
		return m.ResetProjectIndexFunc(projectID)
	}
	return nil
}
func (m *MockProjectServiceAPI) ReindexProject(projectID string) error {
	if m.ReindexProjectFunc != nil {
		return m.ReindexProjectFunc(projectID)
	}
	return nil
}
func (m *MockProjectServiceAPI) StopIndexing(projectID string) error {
	if m.StopIndexingFunc != nil {
		return m.StopIndexingFunc(projectID)
	}
	return nil
}
func (m *MockProjectServiceAPI) GetIndexingProgress(projectID string) (models.IndexingProgress, error) {
	if m.GetIndexingProgressFunc != nil {
		return m.GetIndexingProgressFunc(projectID)
	}
	return models.IndexingProgress{}, nil
}
func (m *MockProjectServiceAPI) GetGitIgnorePatterns(projectID string) ([]string, error) {
	if m.GetGitIgnorePatternsFunc != nil {
		return m.GetGitIgnorePatternsFunc(projectID)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) GetProjectStats(projectID string) (*models.ProjectStats, error) {
	if m.GetProjectStatsFunc != nil {
		return m.GetProjectStatsFunc(projectID)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) GetAllProjectsStats() (*models.ProjectStats, error) {
	if m.GetAllProjectsStatsFunc != nil {
		return m.GetAllProjectsStatsFunc()
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) ListEmbeddingModels() ([]*models.EmbeddingModelInfo, error) {
	if m.ListEmbeddingModelsFunc != nil {
		return m.ListEmbeddingModelsFunc()
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) SaveEmbeddingModel(model models.EmbeddingModelInfo) (*models.EmbeddingModelInfo, error) {
	if m.SaveEmbeddingModelFunc != nil {
		return m.SaveEmbeddingModelFunc(model)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) DownloadEmbeddingModel(modelID string) (*models.EmbeddingModelInfo, error) {
	if m.DownloadEmbeddingModelFunc != nil {
		return m.DownloadEmbeddingModelFunc(modelID)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) DeleteEmbeddingModelDownload(modelID string) (*models.EmbeddingModelInfo, error) {
	if m.DeleteEmbeddingModelDownloadFunc != nil {
		return m.DeleteEmbeddingModelDownloadFunc(modelID)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) GetEmbeddingCapabilities() (*models.EmbeddingCapabilities, error) {
	if m.GetEmbeddingCapabilitiesFunc != nil {
		return m.GetEmbeddingCapabilitiesFunc()
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) GetONNXRuntimeSettings() (*models.ONNXRuntimeSettings, error) {
	if m.GetONNXRuntimeSettingsFunc != nil {
		return m.GetONNXRuntimeSettingsFunc()
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) UpdateONNXRuntimeSettings(path string) (*models.ONNXRuntimeSettings, error) {
	if m.UpdateONNXRuntimeSettingsFunc != nil {
		return m.UpdateONNXRuntimeSettingsFunc(path)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) TestONNXRuntimePath(path string) (*models.ONNXRuntimeTestResult, error) {
	if m.TestONNXRuntimePathFunc != nil {
		return m.TestONNXRuntimePathFunc(path)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) DownloadONNXRuntime() error {
	if m.DownloadONNXRuntimeFunc != nil {
		return m.DownloadONNXRuntimeFunc()
	}
	return nil
}
func (m *MockProjectServiceAPI) GetLlamaCppRuntimeSettings() (*models.LlamaCppRuntimeSettings, error) {
	if m.GetLlamaCppRuntimeSettingsFunc != nil {
		return m.GetLlamaCppRuntimeSettingsFunc()
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) UpdateLlamaCppRuntimeSettings(path string) (*models.LlamaCppRuntimeSettings, error) {
	if m.UpdateLlamaCppRuntimeSettingsFunc != nil {
		return m.UpdateLlamaCppRuntimeSettingsFunc(path)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) TestLlamaCppRuntimePath(path string) (*models.LlamaCppRuntimeTestResult, error) {
	if m.TestLlamaCppRuntimePathFunc != nil {
		return m.TestLlamaCppRuntimePathFunc(path)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) DownloadLlamaCppRuntime() error {
	if m.DownloadLlamaCppRuntimeFunc != nil {
		return m.DownloadLlamaCppRuntimeFunc()
	}
	return nil
}
func (m *MockProjectServiceAPI) Search(projectID string, query string, k int) (*models.SearchResponse, error) {
	if m.SearchFunc != nil {
		return m.SearchFunc(projectID, query, k)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) GrepSearch(projectID string, query string, isRegex bool, subPath string, limit int) (*models.GrepSearchResponse, error) {
	if m.GrepSearchFunc != nil {
		return m.GrepSearchFunc(projectID, query, isRegex, subPath, limit)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) GetRecentChanges(projectID string, limit int) (*models.RecentChangesResponse, error) {
	if m.GetRecentChangesFunc != nil {
		return m.GetRecentChangesFunc(projectID, limit)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) GetProjectSummary(projectID string) (*models.ProjectSummary, error) {
	if m.GetProjectSummaryFunc != nil {
		return m.GetProjectSummaryFunc(projectID)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) FindReferences(projectID, nodeID, symbolName, path string) (*models.SymbolReferencesResponse, error) {
	if m.FindReferencesFunc != nil {
		return m.FindReferencesFunc(projectID, nodeID, symbolName, path)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) GetCallGraph(projectID, nodeID, symbolName, path string, direction string, depth int) (*models.CallGraphResponse, error) {
	if m.GetCallGraphFunc != nil {
		return m.GetCallGraphFunc(projectID, nodeID, symbolName, path, direction, depth)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) FindTodos(projectID string) (*models.FindTodosResponse, error) {
	if m.FindTodosFunc != nil {
		return m.FindTodosFunc(projectID)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) GetPackageGraph(projectID string, depth int) (models.PackageGraphResponse, error) {
	if m.GetPackageGraphFunc != nil {
		return m.GetPackageGraphFunc(projectID, depth)
	}
	return models.PackageGraphResponse{}, nil
}
func (m *MockProjectServiceAPI) FindImplementations(projectID, nodeID string) (*models.FindImplementationsResponse, error) {
	if m.FindImplementationsFunc != nil {
		return m.FindImplementationsFunc(projectID, nodeID)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) GetSupportedExtensions() []string {
	if m.GetSupportedExtensionsFunc != nil {
		return m.GetSupportedExtensionsFunc()
	}
	return nil
}
func (m *MockProjectServiceAPI) GetIndexedFiles(projectID string) ([]*models.IndexedFile, error) {
	if m.GetIndexedFilesFunc != nil {
		return m.GetIndexedFilesFunc(projectID)
	}
	return nil, nil
}
func (m *MockProjectServiceAPI) GetDirectoryBreakdown(projectID, prefix string) ([]models.DirectoryStat, error) {
	return nil, nil
}
func (m *MockProjectServiceAPI) GetProjectDetailedStats(projectID string) (*models.ProjectDetailedStats, error) {
	return nil, nil
}
func (m *MockProjectServiceAPI) GetTopSymbolsPage(projectID, scope string, offset, limit int) (*models.PagedTopSymbols, error) {
	return nil, nil
}
func (m *MockProjectServiceAPI) GetTopFilesPage(projectID, sortBy string, offset, limit int) (*models.PagedTopFiles, error) {
	return nil, nil
}
func (m *MockProjectServiceAPI) GetUnreferencedSymbolsPage(projectID, prefix, kind string, offset, limit int) (*models.PagedUnreferencedSymbols, error) {
	return nil, nil
}
func (m *MockProjectServiceAPI) Close() error {
	if m.CloseFunc != nil {
		return m.CloseFunc()
	}
	return nil
}

func TestApp_UpdateProjectConfig(t *testing.T) {
	assert := assert.New(t)

	mockProject := models.NewProject("test-id", "Test Project", "A project for testing")
	mockProject.Config.AutoExcludeHidden = false
	mockProject.Config.IncludePaths = []string{"/path/to/src"}

	mockService := &MockProjectServiceAPI{
		UpdateProjectConfigFunc: func(projectID string, config models.ProjectConfig) (*models.Project, error) {
			assert.Equal("test-id", projectID)
			assert.Equal(false, config.AutoExcludeHidden)
			assert.Contains(config.IncludePaths, "/path/to/src")
			return mockProject, nil
		},
	}

	app := &App{
		ctx:            context.Background(),
		projectService: mockService,
	}

	newConfig := models.ProjectConfig{
		AutoExcludeHidden: false,
		IncludePaths:      []string{"/path/to/src"},
	}

	updatedProject, err := app.UpdateProjectConfig("test-id", newConfig)
	assert.NoError(err)
	assert.NotNil(updatedProject)
	assert.Equal(mockProject.ID, updatedProject.ID)
}

func TestApp_StartIndexing(t *testing.T) {
	assert := assert.New(t)

	mockService := &MockProjectServiceAPI{
		StartIndexingFunc: func(projectID string) error {
			assert.Equal("project-123", projectID)
			return nil
		},
	}

	app := &App{
		ctx:            context.Background(),
		projectService: mockService,
	}

	err := app.StartIndexing("project-123")
	assert.NoError(err)
}

func TestApp_StopIndexing(t *testing.T) {
	assert := assert.New(t)

	mockService := &MockProjectServiceAPI{
		StopIndexingFunc: func(projectID string) error {
			assert.Equal("project-123", projectID)
			return nil
		},
	}

	app := &App{
		ctx:            context.Background(),
		projectService: mockService,
	}

	err := app.StopIndexing("project-123")
	assert.NoError(err)
}

func TestApp_GetIndexingProgress(t *testing.T) {
	assert := assert.New(t)

	expectedProgress := models.IndexingProgress{
		TotalFiles:     100,
		ProcessedFiles: 50,
		CurrentFile:    "src/main.go",
		Status:         models.IndexingStatusIndexing,
	}

	mockService := &MockProjectServiceAPI{
		GetIndexingProgressFunc: func(projectID string) (models.IndexingProgress, error) {
			assert.Equal("project-123", projectID)
			return expectedProgress, nil
		},
	}

	app := &App{
		ctx:            context.Background(),
		projectService: mockService,
	}

	progress, err := app.GetIndexingProgress("project-123")
	assert.NoError(err)
	assert.Equal(expectedProgress.TotalFiles, progress.TotalFiles)
	assert.Equal(expectedProgress.ProcessedFiles, progress.ProcessedFiles)
	assert.Equal(expectedProgress.CurrentFile, progress.CurrentFile)
	assert.Equal(expectedProgress.Status, progress.Status)
}

func Test_FormatBytes(t *testing.T) {
	tests := []struct {
		name     string
		bytes    int64
		expected string
	}{
		{"zero bytes", 0, "0 B"},
		{"bytes", 500, "500 B"},
		{"kilobytes", 1024, "1.0 KB"},
		{"kilobytes_fraction", 1536, "1.5 KB"},
		{"megabytes", 1024 * 1024, "1.0 MB"},
		{"gigabytes", 1024 * 1024 * 1024, "1.0 GB"},
		{"terabytes", 1024 * 1024 * 1024 * 1024, "1.0 TB"},
		{"petabytes", 1024 * 1024 * 1024 * 1024 * 1024, "1.0 PB"},
		{"exabytes", 1024 * 1024 * 1024 * 1024 * 1024 * 1024, "1.0 EB"},
		{"large value", 1234567890123456789, "1.1 EB"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, utils.FormatBytes(tt.bytes))
		})
	}
}

func TestApp_GetFilePreviews(t *testing.T) {
	assert := assert.New(t)

	// Setup expected file previews
	expectedPreviews := []*models.FilePreview{
		{
			AbsolutePath: "/test/project/src/main.go",
			RelativePath: "main.go",
			Extension:    ".go",
			Size:         "1.2 KB",
			Hidden:       false,
		},
		{
			AbsolutePath: "/test/project/src/helper.go",
			RelativePath: "helper.go",
			Extension:    ".go",
			Size:         "856 B",
			Hidden:       false,
		},
		{
			AbsolutePath: "/test/project/docs/guide.md",
			RelativePath: "guide.md",
			Extension:    ".md",
			Size:         "2.4 KB",
			Hidden:       false,
		},
	}

	mockConfig := models.ProjectConfig{
		IncludePaths:      []string{"/test/project/src", "/test/project/docs"},
		ExcludePatterns:   []string{"**/node_modules"},
		AutoExcludeHidden: true,
		FileExtensions:    []string{".go", ".md"},
	}

	mockService := &MockProjectServiceAPI{
		GetFilePreviewsFunc: func(projectID string, config models.ProjectConfig) ([]*models.FilePreview, error) {
			assert.Equal("test-id", projectID)
			assert.Equal(mockConfig.IncludePaths, config.IncludePaths)
			assert.Equal(mockConfig.ExcludePatterns, config.ExcludePatterns)
			assert.Equal(mockConfig.AutoExcludeHidden, config.AutoExcludeHidden)
			return expectedPreviews, nil
		},
	}

	app := &App{
		ctx:            context.Background(),
		projectService: mockService,
	}

	// Call GetFilePreviews
	previews, err := app.GetFilePreviews("test-id", mockConfig)
	assert.NoError(err)
	assert.NotNil(previews)
	assert.Len(previews, 3)

	// Verify returned previews match expected
	for i, preview := range previews {
		assert.Equal(expectedPreviews[i].AbsolutePath, preview.AbsolutePath)
		assert.Equal(expectedPreviews[i].RelativePath, preview.RelativePath)
		assert.Equal(expectedPreviews[i].Extension, preview.Extension)
		assert.Equal(expectedPreviews[i].Size, preview.Size)
		assert.Equal(expectedPreviews[i].Hidden, preview.Hidden)
	}
}
