/**
 * File: backend.ts
 * Purpose: TypeScript wrapper for Wails backend API calls
 * Author: CodeTextor project
 * Notes: Provides type-safe access to Go backend methods
 */

import * as App from '../../bindings/CodeTextor/app'
import * as models from '../../bindings/CodeTextor/backend/pkg/models/models'
import type * as services from '../../bindings/CodeTextor/backend/pkg/services/models'
import type {
  Chunk,
  ONNXRuntimeSettings,
  ONNXRuntimeTestResult,
  LlamaCppRuntimeSettings,
  LlamaCppRuntimeTestResult,
  OutlineNode,
  SearchResponse,
} from '../types'

type ProjectConfigInput = models.ProjectConfig

type MCPConfigInput = Omit<models.MCPServerConfig, 'protocol'> & {
  protocol: models.MCPServerProtocol | 'http' | 'stdio' | string
}

export type MCPServerConfigDTO = Omit<models.MCPServerConfig, 'protocol'> & {
  protocol: models.MCPServerProtocol | 'http' | 'stdio'
}

export type IndexingProgressDTO = Omit<models.IndexingProgress, 'status'> & {
  status: models.IndexingStatus | 'idle' | 'indexing' | 'linking' | 'paused' | 'completed' | 'error'
  linkingTotal?: number
  linkingProcessed?: number
}

const toBackendConfig = (config: ProjectConfigInput): models.ProjectConfig => config

const toMCPConfig = (config: MCPConfigInput): models.MCPServerConfig =>
  config as models.MCPServerConfig

const compactList = <T>(items: (T | null)[] | null | undefined): T[] =>
  (items ?? []).filter((item): item is T => item !== null)

/**
 * Helper to wrap backend calls with retry logic for initialization errors.
 * Also ensures errors are always proper Error objects.
 */
async function safeCall<T>(fn: () => Promise<T>, retries = 5, delay = 800): Promise<T> {
  try {
    return await fn();
  } catch (err: any) {
    const errorMsg = err instanceof Error ? err.message : String(err);
    if (errorMsg.includes('initializing') && retries > 0) {
      await new Promise(resolve => setTimeout(resolve, delay));
      return safeCall(fn, retries - 1, Math.min(delay * 1.5, 3000));
    }
    // Throw as a proper Error object so UI catch blocks handle it correctly
    throw err instanceof Error ? err : new Error(errorMsg);
  }
}

/**
 * Backend API wrapper providing type-safe access to Wails bindings.
 * All methods return promises that resolve with backend data or reject with errors.
 */
export const backend = {
  /**
   * Creates a new project with the given name, description, and optional slug.
   * @param name - Project name
   * @param description - Project description
   * @param slug - Optional slug (leave empty to auto-generate from name)
   * @returns Promise resolving to the created project
   */
  async createProject(
    name: string,
    description: string,
    slug: string = '',
    rootPath: string,
    config?: Partial<models.ProjectConfig>
  ): Promise<models.Project> {
    const request: services.CreateProjectRequest = {
      name,
      description,
      slug,
      rootPath,
      embeddingModel: config?.embeddingModel || '',
      continuousIndexing: config?.continuousIndexing ?? false,
      includePaths: config?.includePaths || [],
      excludePatterns: config?.excludePatterns || [],
      autoExcludeHidden: config?.autoExcludeHidden ?? true,
      useGitIgnore: config?.useGitIgnore ?? true
    }
    return safeCall(() => App.CreateProject(request) as Promise<models.Project>)
  },

  /**
   * Retrieves a project by its ID.
   * @param projectId - Unique project identifier
   * @returns Promise resolving to the project or null if not found
   */
  async getProject(projectId: string): Promise<models.Project> {
    return safeCall(() => App.GetProject(projectId) as Promise<models.Project>)
  },

  /**
   * Lists all projects ordered by creation time (newest first).
   * @returns Promise resolving to array of projects
   */
  async listProjects(): Promise<models.Project[]> {
    return safeCall(async () => compactList(await App.ListProjects()))
  },

  /**
   * Updates a project's name and description.
   * @param projectId - Project identifier
   * @param name - New project name
   * @param description - New project description
   * @returns Promise resolving to the updated project
   */
  async updateProject(
    projectId: string,
    name: string,
    description: string
  ): Promise<models.Project> {
    return App.UpdateProject(projectId, name, description) as Promise<models.Project>
  },

  /**
   * Updates a project's configuration settings.
   * @param projectId - Project identifier
   * @param config - New project configuration
   * @returns Promise resolving to the updated project
   */
  async updateProjectConfig(
    projectId: string,
    config: ProjectConfigInput
  ): Promise<models.Project> {
    return App.UpdateProjectConfig(projectId, toBackendConfig(config)) as Promise<models.Project>
  },

  /**
   * Deletes a project from the database.
   * Note: This does not delete the project's index database file.
   * @param projectId - Project identifier
   * @returns Promise that resolves when deletion is complete
   */
  async deleteProject(projectId: string): Promise<void> {
    return App.DeleteProject(projectId)
  },

  /**
   * Checks if a project with the given ID exists.
   * @param projectId - Project identifier
   * @returns Promise resolving to true if project exists, false otherwise
   */
  async projectExists(projectId: string): Promise<boolean> {
    return App.ProjectExists(projectId)
  },

  /**
   * Sets the currently selected project.
   * Only one project can be selected at a time.
   * @param projectId - Project identifier
   * @returns Promise that resolves when selection is updated
   */
  async setSelectedProject(projectId: string): Promise<void> {
    return App.SetSelectedProject(projectId)
  },

  /**
   * Gets the currently selected project.
   * Automatically selects the oldest project if none is selected.
   * @returns Promise resolving to the selected project or null if no projects exist
   */
  async getSelectedProject(): Promise<models.Project | null> {
    return safeCall(() => App.GetSelectedProject())
  },

  /**
   * Clears the currently selected project.
   * @returns Promise that resolves when selection is cleared
   */
  async clearSelectedProject(): Promise<void> {
    return App.ClearSelectedProject()
  },

  /**
   * Enables or disables continuous indexing for a project.
   * @param projectId - Project identifier
   * @param enabled - true to enable indexing, false to disable
   * @returns Promise that resolves when indexing state is updated
   */
  async setProjectIndexing(projectId: string, enabled: boolean): Promise<void> {
    return App.SetProjectIndexing(projectId, enabled)
  },

  /**
   * Retrieves a preview of files to be indexed based on project configuration.
   * @param projectId - Project identifier
   * @param config - Indexing configuration
   * @returns Promise resolving to an array of file previews
   */
  async getFilePreviews(
    projectId: string,
    config: ProjectConfigInput
  ): Promise<models.FilePreview[]> {
    return compactList(await App.GetFilePreviews(projectId, toBackendConfig(config)))
  },

  /**
   * Retrieves a list of all file extensions supported by the system's parsers.
   */
  async getSupportedExtensions(): Promise<string[]> {
    return (await App.GetSupportedExtensions()) ?? []
  },

  /**
   * Retrieves detailed metadata for all indexed files in a project.
   */
  async getIndexedFiles(projectId: string): Promise<models.IndexedFile[]> {
    return compactList(await App.GetIndexedFiles(projectId))
  },

  /**
   * Retrieves the outline tree for a specific file.
   */
  async getFileOutline(
    projectId: string,
    path: string,
    depth: number = 2
  ): Promise<OutlineNode[]> {
    return compactList(await App.GetFileOutline(projectId, path, depth)) as unknown as OutlineNode[]
  },

  /**
   * Retrieves update timestamps for all file outlines in a project.
   * Returns a map of relative file paths to Unix timestamps.
   */
  async getOutlineTimestamps(projectId: string): Promise<Record<string, number>> {
    return ((await App.GetOutlineTimestamps(projectId)) ?? {}) as Record<string, number>
  },

  /**
   * Retrieves all semantic chunks for a specific file.
   * @param projectId - Project identifier
   * @param filePath - File path relative to project root
   * @returns Promise resolving to an array of chunks
   */
  async getFileChunks(projectId: string, filePath: string): Promise<Chunk[]> {
    return compactList(await App.GetFileChunks(projectId, filePath)) as unknown as Chunk[]
  },

  /**
   * Reads the content of a file within a project.
   * @param projectId - Project identifier
   * @param relativePath - File path relative to project root
   * @returns Promise resolving to the file content as a string
   */
  async readFileContent(projectId: string, relativePath: string): Promise<string> {
    return App.ReadFileContent(projectId, relativePath)
  },

  /**
   * Reads glob patterns from the project's .gitignore (if present).
   */
  async getGitignorePatterns(projectId: string): Promise<string[]> {
    return (await App.GetGitignorePatterns(projectId)) ?? []
  },
  async getEmbeddingCapabilities(): Promise<models.EmbeddingCapabilities> {
    return safeCall(() => App.GetEmbeddingCapabilities() as Promise<models.EmbeddingCapabilities>)
  },
  async getONNXRuntimeSettings(): Promise<ONNXRuntimeSettings> {
    return safeCall(() => App.GetONNXRuntimeSettings()) as unknown as ONNXRuntimeSettings
  },
  async updateONNXRuntimeSettings(path: string): Promise<ONNXRuntimeSettings> {
    return App.UpdateONNXRuntimeSettings(path) as unknown as ONNXRuntimeSettings
  },
  async testONNXRuntimePath(path: string): Promise<ONNXRuntimeTestResult> {
    return App.TestONNXRuntimePath(path) as unknown as ONNXRuntimeTestResult
  },
  async DownloadONNXRuntime(): Promise<void> {
    return (App as any).DownloadONNXRuntime()
  },
  async getLlamaCppRuntimeSettings(): Promise<LlamaCppRuntimeSettings> {
    return safeCall(() => App.GetLlamaCppRuntimeSettings()) as unknown as LlamaCppRuntimeSettings
  },
  async updateLlamaCppRuntimeSettings(path: string): Promise<LlamaCppRuntimeSettings> {
    return App.UpdateLlamaCppRuntimeSettings(path) as unknown as LlamaCppRuntimeSettings
  },
  async testLlamaCppRuntimePath(path: string): Promise<LlamaCppRuntimeTestResult> {
    return App.TestLlamaCppRuntimePath(path) as unknown as LlamaCppRuntimeTestResult
  },
  async downloadLlamaCppRuntime(): Promise<void> {
    return App.DownloadLlamaCppRuntime()
  },
  async listEmbeddingModels(): Promise<models.EmbeddingModelInfo[]> {
    return safeCall(async () => compactList(await App.ListEmbeddingModels()))
  },
  async saveEmbeddingModel(model: models.EmbeddingModelInfo): Promise<models.EmbeddingModelInfo> {
    return App.SaveEmbeddingModel(model) as Promise<models.EmbeddingModelInfo>
  },
  async downloadEmbeddingModel(modelId: string): Promise<models.EmbeddingModelInfo> {
    return App.DownloadEmbeddingModel(modelId) as Promise<models.EmbeddingModelInfo>
  },
  async deleteEmbeddingModelDownload(modelId: string): Promise<models.EmbeddingModelInfo> {
    return App.DeleteEmbeddingModelDownload(modelId) as Promise<models.EmbeddingModelInfo>
  },

  async search(projectId: string, query: string, k: number): Promise<SearchResponse> {
    return (await App.Search(projectId, query, k)) as unknown as SearchResponse
  },

  /**
   * Opens a directory selection dialog.
   * @param title - Dialog title
   * @param defaultDirectory - Starting directory
   * @returns Promise resolving to the selected directory path
   */
  async selectDirectory(title: string, defaultDirectory: string): Promise<string> {
    return App.SelectDirectory(title, defaultDirectory)
  },

  /**
   * Opens a file selection dialog.
   * @param title - Dialog title
   * @param defaultPath - Starting directory or file path
   * @param pattern - Glob-style filter pattern (e.g. *.so;*.dll)
   * @returns Promise resolving to the selected file path
   */
  async selectFile(title: string, defaultPath: string, pattern: string = ''): Promise<string> {
    return App.SelectFile(title, defaultPath, pattern)
  },

  /**
   * Starts the indexing process for a project.
   * @param projectId - Project identifier
   * @returns Promise that resolves when indexing has started
   */
  async startIndexing(projectId: string): Promise<void> {
    return App.StartIndexing(projectId)
  },

  /**
   * Pauses the active indexing run for a project.
   * @param projectId - Project identifier
   */
  async pauseIndexing(projectId: string): Promise<void> {
    return App.PauseIndexing(projectId)
  },

  /**
   * Resumes a paused indexing run for a project.
   * @param projectId - Project identifier
   */
  async resumeIndexing(projectId: string): Promise<void> {
    return App.ResumeIndexing(projectId)
  },

  /**
   * Clears the existing index and runs a fresh indexing pass.
   * @param projectId - Project identifier
   */
  async reindexProject(projectId: string): Promise<void> {
    return App.ReindexProject(projectId)
  },

  /**
   * Deletes all indexed artifacts for a project without starting a new run.
   * @param projectId - Project identifier
   */
  async resetProjectIndex(projectId: string): Promise<void> {
    return App.ResetProjectIndex(projectId)
  },

  /**
   * Stops the indexing process for a project.
   * @param projectId - Project identifier
   * @returns Promise that resolves when indexing has stopped
   */
  async stopIndexing(projectId: string): Promise<void> {
    return App.StopIndexing(projectId)
  },

  /**
   * Gets the current indexing progress for a project.
   * @param projectId - Project identifier
   * @returns Promise resolving to the indexing progress
   */
  async getIndexingProgress(projectId: string): Promise<IndexingProgressDTO> {
    return App.GetIndexingProgress(projectId) as Promise<IndexingProgressDTO>
  },

  /**
   * Gets statistics for a specific project.
   * @param projectId - Project identifier
   * @returns Promise resolving to project statistics
   */
  async getProjectStats(projectId: string): Promise<models.ProjectStats> {
    return App.GetProjectStats(projectId) as Promise<models.ProjectStats>
  },

  /**
   * Gets rich SQLite-backed analytics for a specific project.
   * @param projectId - Project identifier
   * @returns Promise resolving to detailed project analytics
   */
  async getProjectDetailedStats(projectId: string): Promise<models.ProjectDetailedStats> {
    return App.GetProjectDetailedStats(projectId) as Promise<models.ProjectDetailedStats>
  },

  /**
   * Gets aggregated metrics for direct children under a directory prefix.
   */
  async getDirectoryBreakdown(projectId: string, prefix: string = ''): Promise<models.DirectoryStat[]> {
    return compactList(await App.GetDirectoryBreakdown(projectId, prefix))
  },

  /**
   * Gets a paginated slice of most-called symbols filtered by scope ("all", "internal", "external").
   */
  async getTopSymbolsPage(
    projectId: string,
    scope: string,
    offset: number,
    limit: number
  ): Promise<models.PagedTopSymbols> {
    return App.GetTopSymbolsPage(projectId, scope, offset, limit) as Promise<models.PagedTopSymbols>
  },

  /**
   * Gets a paginated slice of real files ranked by "lines" or "symbols".
   */
  async getTopFilesPage(
    projectId: string,
    sortBy: 'lines' | 'symbols',
    offset: number,
    limit: number
  ): Promise<models.PagedTopFiles> {
    return App.GetTopFilesPage(projectId, sortBy, offset, limit) as Promise<models.PagedTopFiles>
  },

  /**
   * Gets cumulative statistics across all projects.
   * @returns Promise resolving to aggregate project statistics
   */
  async getAllProjectsStats(): Promise<models.ProjectStats> {
    return App.GetAllProjectsStats() as Promise<models.ProjectStats>
  },

  async getMCPConfig(): Promise<MCPServerConfigDTO> {
    return safeCall(() => App.GetMCPConfig() as Promise<MCPServerConfigDTO>)
  },

  async updateMCPConfig(config: MCPConfigInput): Promise<MCPServerConfigDTO> {
    return App.UpdateMCPConfig(toMCPConfig(config)) as Promise<MCPServerConfigDTO>
  },

  async startMCPServer(): Promise<void> {
    return App.StartMCPServer()
  },

  async stopMCPServer(): Promise<void> {
    return App.StopMCPServer()
  },

  async getMCPStatus(): Promise<models.MCPServerStatus> {
    return App.GetMCPStatus()
  },

  async getMCPTools(): Promise<models.MCPTool[]> {
    return (await App.GetMCPTools()) ?? []
  },

  async toggleMCPTool(name: string): Promise<void> {
    return App.ToggleMCPTool(name)
  },

  async installAntigravityPlugin(projectId: string): Promise<models.AntigravityPluginInstallResult> {
    const res = await App.InstallAntigravityPlugin(projectId)
    if (!res) throw new Error('Empty response from InstallAntigravityPlugin')
    return res
  },

  async installWorkspaceSkill(projectId: string, client: 'claude' | 'agents'): Promise<models.AntigravityPluginInstallResult> {
    const res = await App.InstallWorkspaceSkill(projectId, client)
    if (!res) throw new Error('Empty response from InstallWorkspaceSkill')
    return res
  },

  async installProjectMCPConfig(
    projectId: string,
    client: 'claude' | 'gemini' | 'cursor' | 'vscode' | 'codex'
  ): Promise<models.AntigravityPluginInstallResult> {
    const res = await App.InstallProjectMCPConfig(projectId, client)
    if (!res) throw new Error('Empty response from InstallProjectMCPConfig')
    return res
  },

  async getAntigravityPluginStatus(projectId: string): Promise<models.PluginInstallStatus> {
    const res = await App.GetAntigravityPluginStatus(projectId)
    if (!res) throw new Error('Empty response from GetAntigravityPluginStatus')
    return res
  },

  async getWorkspaceSkillStatus(projectId: string, client: 'claude' | 'agents'): Promise<models.PluginInstallStatus> {
    const res = await App.GetWorkspaceSkillStatus(projectId, client)
    if (!res) throw new Error('Empty response from GetWorkspaceSkillStatus')
    return res
  },

  /**
   * Retrieves the current application version from the backend.
   * @returns Promise resolving to the version string
   */
  async getAppVersion(): Promise<string> {
    return App.GetAppVersion()
  },
}

// Export types for use in components
export { models }
export type Project = models.Project
export type ProjectConfig = models.ProjectConfig
export type ProjectStats = models.ProjectStats
