package main

import (
	"CodeTextor/backend/pkg/config"
	"CodeTextor/backend/pkg/mcp"
	"CodeTextor/backend/pkg/models"
	"CodeTextor/backend/pkg/services"
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// App struct
type App struct {
	ctx            context.Context
	projectService services.ProjectServiceAPI
	mcpManager     *mcp.Manager
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// ServiceStartup is called by Wails v3 when the application starts.
// Source: https://v3.wails.io/migration/v2-to-v3/
func (a *App) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	a.ctx = ctx

	emit := func(event string, data interface{}) {
		if wailsApp := application.Get(); wailsApp != nil {
			wailsApp.Event.Emit(event, data)
		}
	}

	// Initialize project service
	projectService, err := services.NewProjectService(ctx, emit)
	if err != nil {
		return fmt.Errorf("failed to initialize project service: %w", err)
	}
	a.projectService = projectService

	mcpManager, err := mcp.NewManager(projectService, emit)
	if err != nil {
		return fmt.Errorf("failed to initialize MCP manager: %w", err)
	}
	a.mcpManager = mcpManager

	cfg := mcpManager.GetConfig()
	if cfg.AutoStart {
		if err := mcpManager.Start(a.ctx); err != nil {
			log.Printf("Failed to auto-start MCP server: %v", err)
		}
	}
	return nil
}

// ServiceShutdown is called by Wails v3 when the application is closing.
// Note: ServiceShutdown takes no arguments in Wails v3.
func (a *App) ServiceShutdown() error {
	if a.projectService != nil {
		if err := a.projectService.Close(); err != nil {
			log.Printf("Error closing project service: %v", err)
		}
	}
	if a.mcpManager != nil {
		if err := a.mcpManager.Close(); err != nil {
			log.Printf("Error closing MCP manager: %v", err)
		}
	}
	return nil
}

// GetAppVersion returns the current application version.
func (a *App) GetAppVersion() string {
	return config.Version
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

// ==================== Project Management API ====================

// CreateProject creates a new project with full configuration.
// Exposed to frontend as: window.go.main.App.CreateProject
func (a *App) CreateProject(req services.CreateProjectRequest) (*models.Project, error) {
	return a.projectService.CreateProject(req)
}

// GetProject retrieves a project by ID.
// Exposed to frontend as: window.go.main.App.GetProject
func (a *App) GetProject(projectID string) (*models.Project, error) {
	if a.projectService == nil {
		return nil, fmt.Errorf("application service is still initializing")
	}
	return a.projectService.GetProject(projectID)
}

// ListProjects returns all projects.
// Exposed to frontend as: window.go.main.App.ListProjects
func (a *App) ListProjects() ([]*models.Project, error) {
	if a.projectService == nil {
		return nil, fmt.Errorf("application service is still initializing")
	}
	return a.projectService.ListProjects()
}

// UpdateProject updates a project's basic information.
// Exposed to frontend as: window.go.main.App.UpdateProject
func (a *App) UpdateProject(projectID, name, description string) (*models.Project, error) {
	return a.projectService.UpdateProject(services.UpdateProjectRequest{
		ProjectID:   projectID,
		Name:        &name,
		Description: &description,
	})
}

// UpdateProjectConfig updates a project's configuration.
// Exposed to frontend as: window.go.main.App.UpdateProjectConfig
func (a *App) UpdateProjectConfig(projectID string, config models.ProjectConfig) (*models.Project, error) {
	return a.projectService.UpdateProjectConfig(projectID, config)
}

// DeleteProject deletes a project.
// Exposed to frontend as: window.go.main.App.DeleteProject
func (a *App) DeleteProject(projectID string) error {
	return a.projectService.DeleteProject(projectID)
}

// ProjectExists checks if a project exists.
// Exposed to frontend as: window.go.main.App.ProjectExists
func (a *App) ProjectExists(projectID string) (bool, error) {
	return a.projectService.ProjectExists(projectID)
}

// SetSelectedProject sets the currently selected project.
// Exposed to frontend as: window.go.main.App.SetSelectedProject
func (a *App) SetSelectedProject(projectID string) error {
	return a.projectService.SetSelectedProject(projectID)
}

// GetSelectedProject gets the currently selected project.
// Exposed to frontend as: window.go.main.App.GetSelectedProject
func (a *App) GetSelectedProject() (*models.Project, error) {
	if a.projectService == nil {
		return nil, fmt.Errorf("application service is still initializing")
	}
	return a.projectService.GetSelectedProject()
}

// ClearSelectedProject clears the currently selected project.
// Exposed to frontend as: window.go.main.App.ClearSelectedProject
func (a *App) ClearSelectedProject() error {
	return a.projectService.ClearSelectedProject()
}

// SetProjectIndexing enables or disables continuous indexing for a project.
// Exposed to frontend as: window.go.main.App.SetProjectIndexing
func (a *App) SetProjectIndexing(projectID string, enabled bool) error {
	return a.projectService.SetProjectIndexing(projectID, enabled)
}

// StartIndexing initiates the indexing process for a given project.
func (a *App) StartIndexing(projectID string) error {
	return a.projectService.StartIndexing(projectID)
}

// PauseIndexing pauses the active indexing process for a given project.
func (a *App) PauseIndexing(projectID string) error {
	return a.projectService.PauseIndexing(projectID)
}

// ResumeIndexing resumes a paused indexing process for a given project.
func (a *App) ResumeIndexing(projectID string) error {
	return a.projectService.ResumeIndexing(projectID)
}

// ResetProjectIndex removes indexed data for a project without restarting indexing.
func (a *App) ResetProjectIndex(projectID string) error {
	return a.projectService.ResetProjectIndex(projectID)
}

// ReindexProject clears prior index data and starts a fresh indexing run.
func (a *App) ReindexProject(projectID string) error {
	return a.projectService.ReindexProject(projectID)
}

// StopIndexing halts the indexing process for a given project.
func (a *App) StopIndexing(projectID string) error {
	return a.projectService.StopIndexing(projectID)
}

// GetIndexingProgress returns the current indexing progress for a given project.
func (a *App) GetIndexingProgress(projectID string) (models.IndexingProgress, error) {
	return a.projectService.GetIndexingProgress(projectID)
}

// SelectDirectory opens a dialog to select a directory.
func (a *App) SelectDirectory(prompt string, startPath string) (string, error) {
	wailsApp := application.Get()
	if wailsApp == nil {
		return "", fmt.Errorf("application runtime is not initialized")
	}
	dialog := wailsApp.Dialog.OpenFile().
		SetTitle(prompt).
		CanChooseDirectories(true).
		CanChooseFiles(false)
	if startPath != "" {
		dialog.SetDirectory(startPath)
	}
	selectedDir, err := dialog.PromptForSingleSelection()
	if err != nil {
		return "", err
	}
	return selectedDir, nil
}

// SelectFile opens a dialog to select a single file.
func (a *App) SelectFile(prompt string, startPath string, pattern string) (string, error) {
	wailsApp := application.Get()
	if wailsApp == nil {
		return "", fmt.Errorf("application runtime is not initialized")
	}
	dialog := wailsApp.Dialog.OpenFile().
		SetTitle(prompt).
		CanChooseFiles(true).
		CanChooseDirectories(false)

	if startPath != "" {
		if info, err := os.Stat(startPath); err == nil && info.IsDir() {
			dialog.SetDirectory(startPath)
		} else {
			dialog.SetDirectory(filepath.Dir(startPath))
		}
	}

	if pattern != "" {
		dialog.AddFilter("Allowed files", pattern)
	}

	selectedFile, err := dialog.PromptForSingleSelection()
	if err != nil {
		return "", err
	}
	return selectedFile, nil
}

// GetFilePreviews returns a preview of the files that will be indexed based on project config.
func (a *App) GetFilePreviews(projectID string, config models.ProjectConfig) ([]*models.FilePreview, error) {
	return a.projectService.GetFilePreviews(projectID, config)
}

// GetSupportedExtensions returns a list of all file extensions supported by the system's parsers.
func (a *App) GetSupportedExtensions() []string {
	return a.projectService.GetSupportedExtensions()
}

// GetIndexedFiles returns detailed metadata for all files indexed in a project.
func (a *App) GetIndexedFiles(projectID string) ([]*models.IndexedFile, error) {
	return a.projectService.GetIndexedFiles(projectID)
}

// GetFileOutline fetches the persisted outline tree for a file.
func (a *App) GetFileOutline(projectID, path string, depth int) ([]*models.OutlineNode, error) {
	return a.projectService.GetFileOutline(projectID, path, depth)
}

// GetOutlineTimestamps fetches update timestamps for all outlines in a project.
func (a *App) GetOutlineTimestamps(projectID string) (map[string]int64, error) {
	return a.projectService.GetOutlineTimestamps(projectID)
}

// GetFileChunks retrieves all semantic chunks for a given file from the database.
func (a *App) GetFileChunks(projectID, filePath string) ([]*models.Chunk, error) {
	return a.projectService.GetFileChunks(projectID, filePath)
}

// GetGitignorePatterns returns the glob patterns derived from a project's .gitignore file.
func (a *App) GetGitignorePatterns(projectID string) ([]string, error) {
	return a.projectService.GetGitIgnorePatterns(projectID)
}

// ReadFileContent reads the content of a file within a project.
func (a *App) ReadFileContent(projectID, relativePath string) (string, error) {
	return a.projectService.ReadFileContent(projectID, relativePath)
}

// GetProjectStats returns statistics for a specific project.
// Exposed to frontend as: window.go.main.App.GetProjectStats
func (a *App) GetProjectStats(projectID string) (*models.ProjectStats, error) {
	return a.projectService.GetProjectStats(projectID)
}

// GetProjectDetailedStats returns rich SQLite-backed analytics for a specific project.
func (a *App) GetProjectDetailedStats(projectID string) (*models.ProjectDetailedStats, error) {
	return a.projectService.GetProjectDetailedStats(projectID)
}

// GetDirectoryBreakdown returns aggregated metrics for direct children under a directory prefix.
func (a *App) GetDirectoryBreakdown(projectID, prefix string) ([]models.DirectoryStat, error) {
	return a.projectService.GetDirectoryBreakdown(projectID, prefix)
}

// GetTopSymbolsPage returns a paginated slice of most-called symbols filtered by scope.
func (a *App) GetTopSymbolsPage(projectID, scope string, offset, limit int) (*models.PagedTopSymbols, error) {
	return a.projectService.GetTopSymbolsPage(projectID, scope, offset, limit)
}

// GetTopFilesPage returns a paginated slice of real files ranked by "lines" or "symbols".
func (a *App) GetTopFilesPage(projectID, sortBy string, offset, limit int) (*models.PagedTopFiles, error) {
	return a.projectService.GetTopFilesPage(projectID, sortBy, offset, limit)
}

// ==================== MCP Server API ====================

// GetMCPConfig returns the persisted MCP server configuration.
func (a *App) GetMCPConfig() (models.MCPServerConfig, error) {
	if a.mcpManager == nil {
		return models.MCPServerConfig{}, fmt.Errorf("application service is still initializing")
	}
	return a.mcpManager.GetConfig(), nil
}

// UpdateMCPConfig saves a new MCP configuration.
func (a *App) UpdateMCPConfig(config models.MCPServerConfig) (models.MCPServerConfig, error) {
	if a.mcpManager == nil {
		return models.MCPServerConfig{}, fmt.Errorf("mcp manager not initialized")
	}
	return a.mcpManager.UpdateConfig(config)
}

// StartMCPServer launches the MCP server manually.
func (a *App) StartMCPServer() error {
	if a.mcpManager == nil {
		return fmt.Errorf("mcp manager not initialized")
	}
	return a.mcpManager.Start(a.ctx)
}

// StopMCPServer stops the running MCP server.
func (a *App) StopMCPServer() error {
	if a.mcpManager == nil {
		return fmt.Errorf("mcp manager not initialized")
	}
	return a.mcpManager.Stop(context.Background())
}

// GetMCPStatus returns live metrics from the MCP server.
func (a *App) GetMCPStatus() (models.MCPServerStatus, error) {
	if a.mcpManager == nil {
		return models.MCPServerStatus{}, fmt.Errorf("mcp manager not initialized")
	}
	return a.mcpManager.GetStatus(), nil
}

// GetMCPTools lists all registered MCP tools.
func (a *App) GetMCPTools() ([]models.MCPTool, error) {
	if a.mcpManager == nil {
		return nil, fmt.Errorf("mcp manager not initialized")
	}
	return a.mcpManager.GetTools(), nil
}

// ToggleMCPTool flips the enabled state of a tool.
func (a *App) ToggleMCPTool(name string) error {
	if a.mcpManager == nil {
		return fmt.Errorf("mcp manager not initialized")
	}
	return a.mcpManager.ToggleTool(name)
}

// InstallAntigravityPlugin creates or updates a workspace-scoped Antigravity plugin
// (.agents/plugins/codetextor-<slug>/) in the specified project root.
func (a *App) InstallAntigravityPlugin(projectID string) (*models.AntigravityPluginInstallResult, error) {
	if a.mcpManager == nil {
		return nil, fmt.Errorf("mcp manager not initialized")
	}
	if a.projectService == nil {
		return nil, fmt.Errorf("project service not initialized")
	}
	project, err := a.projectService.GetProject(projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to load project %s: %w", projectID, err)
	}
	return a.mcpManager.InstallAntigravityPlugin(project)
}

// InstallWorkspaceSkill writes a standalone, Git-safe CodeTextor SKILL.md into the
// project root for the given client ("claude" or "agents").
func (a *App) InstallWorkspaceSkill(projectID string, client string) (*models.AntigravityPluginInstallResult, error) {
	if a.mcpManager == nil {
		return nil, fmt.Errorf("mcp manager not initialized")
	}
	if a.projectService == nil {
		return nil, fmt.Errorf("project service not initialized")
	}
	project, err := a.projectService.GetProject(projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to load project %s: %w", projectID, err)
	}
	return a.mcpManager.InstallWorkspaceSkill(project, client)
}

// InstallProjectMCPConfig safely merges the project's CodeTextor HTTP MCP endpoint
// into the client's workspace config file without overwriting existing entries.
func (a *App) InstallProjectMCPConfig(projectID string, client string) (*models.AntigravityPluginInstallResult, error) {
	if a.mcpManager == nil {
		return nil, fmt.Errorf("mcp manager not initialized")
	}
	if a.projectService == nil {
		return nil, fmt.Errorf("project service not initialized")
	}
	project, err := a.projectService.GetProject(projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to load project %s: %w", projectID, err)
	}
	return a.mcpManager.InstallProjectMCPConfig(project, client)
}

// GetAntigravityPluginStatus returns installation and version status for the project's Antigravity plugin.
func (a *App) GetAntigravityPluginStatus(projectID string) (*models.PluginInstallStatus, error) {
	if a.mcpManager == nil {
		return nil, fmt.Errorf("mcp manager not initialized")
	}
	if a.projectService == nil {
		return nil, fmt.Errorf("project service not initialized")
	}
	project, err := a.projectService.GetProject(projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to load project %s: %w", projectID, err)
	}
	return a.mcpManager.GetAntigravityPluginStatus(project)
}

// GetWorkspaceSkillStatus returns installation and version status for a standalone SKILL.md.
func (a *App) GetWorkspaceSkillStatus(projectID string, client string) (*models.PluginInstallStatus, error) {
	if a.mcpManager == nil {
		return nil, fmt.Errorf("mcp manager not initialized")
	}
	if a.projectService == nil {
		return nil, fmt.Errorf("project service not initialized")
	}
	project, err := a.projectService.GetProject(projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to load project %s: %w", projectID, err)
	}
	return a.mcpManager.GetWorkspaceSkillStatus(project, client)
}

// GetAllProjectsStats returns cumulative statistics across all projects.
// Exposed to frontend as: window.go.main.App.GetAllProjectsStats
func (a *App) GetAllProjectsStats() (*models.ProjectStats, error) {
	return a.projectService.GetAllProjectsStats()
}

// GetEmbeddingCapabilities exposes runtime availability to the frontend.
func (a *App) GetEmbeddingCapabilities() (*models.EmbeddingCapabilities, error) {
	if a.projectService == nil {
		return nil, fmt.Errorf("application service is still initializing")
	}
	return a.projectService.GetEmbeddingCapabilities()
}

// GetONNXRuntimeSettings returns the persisted ONNX runtime configuration.
func (a *App) GetONNXRuntimeSettings() (*models.ONNXRuntimeSettings, error) {
	if a.projectService == nil {
		return nil, fmt.Errorf("application service is still initializing")
	}
	return a.projectService.GetONNXRuntimeSettings()
}

// UpdateONNXRuntimeSettings saves a new ONNX runtime path (applied on restart).
func (a *App) UpdateONNXRuntimeSettings(path string) (*models.ONNXRuntimeSettings, error) {
	return a.projectService.UpdateONNXRuntimeSettings(path)
}

// TestONNXRuntimePath performs a lightweight validation of a provided ONNX path.
func (a *App) TestONNXRuntimePath(path string) (*models.ONNXRuntimeTestResult, error) {
	return a.projectService.TestONNXRuntimePath(path)
}

// DownloadONNXRuntime downloads and installs the ONNX Runtime library.
func (a *App) DownloadONNXRuntime() error {
	if a.projectService == nil {
		return fmt.Errorf("application service is still initializing")
	}
	return a.projectService.DownloadONNXRuntime()
}

// GetLlamaCppRuntimeSettings returns the persisted llama.cpp runtime configuration.
func (a *App) GetLlamaCppRuntimeSettings() (*models.LlamaCppRuntimeSettings, error) {
	if a.projectService == nil {
		return nil, fmt.Errorf("application service is still initializing")
	}
	return a.projectService.GetLlamaCppRuntimeSettings()
}

// UpdateLlamaCppRuntimeSettings saves a new llama-server binary path (applied immediately).
func (a *App) UpdateLlamaCppRuntimeSettings(path string) (*models.LlamaCppRuntimeSettings, error) {
	if a.projectService == nil {
		return nil, fmt.Errorf("application service is still initializing")
	}
	return a.projectService.UpdateLlamaCppRuntimeSettings(path)
}

// TestLlamaCppRuntimePath validates a provided llama-server binary path.
func (a *App) TestLlamaCppRuntimePath(path string) (*models.LlamaCppRuntimeTestResult, error) {
	if a.projectService == nil {
		return nil, fmt.Errorf("application service is still initializing")
	}
	return a.projectService.TestLlamaCppRuntimePath(path)
}

// DownloadLlamaCppRuntime downloads and installs the llama.cpp (llama-server) runtime.
func (a *App) DownloadLlamaCppRuntime() error {
	if a.projectService == nil {
		return fmt.Errorf("application service is still initializing")
	}
	return a.projectService.DownloadLlamaCppRuntime()
}

// ListEmbeddingModels returns the embedding model catalog.
func (a *App) ListEmbeddingModels() ([]*models.EmbeddingModelInfo, error) {
	if a.projectService == nil {
		return nil, fmt.Errorf("application service is still initializing")
	}
	return a.projectService.ListEmbeddingModels()
}

// SaveEmbeddingModel creates or updates an embedding model entry.
func (a *App) SaveEmbeddingModel(model models.EmbeddingModelInfo) (*models.EmbeddingModelInfo, error) {
	return a.projectService.SaveEmbeddingModel(model)
}

// DownloadEmbeddingModel ensures a catalog entry exists locally.
func (a *App) DownloadEmbeddingModel(modelID string) (*models.EmbeddingModelInfo, error) {
	return a.projectService.DownloadEmbeddingModel(modelID)
}

// DeleteEmbeddingModelDownload removes local artifacts for a model and resets it to pending.
func (a *App) DeleteEmbeddingModelDownload(modelID string) (*models.EmbeddingModelInfo, error) {
	return a.projectService.DeleteEmbeddingModelDownload(modelID)
}

// Search executes semantic search for a project.
func (a *App) Search(projectID, query string, k int) (*models.SearchResponse, error) {
	return a.projectService.Search(projectID, query, k)
}
