/*
  File: project.go
  Purpose: Data models for CodeTextor projects with configuration settings.
  Author: CodeTextor project
  Notes: This file defines the core project structure with indexing configuration.
         This is a public package (not internal) so Wails can generate TypeScript bindings.
*/

package models

import (
	"strings"
	"time"
)

// Project represents a CodeTextor project with its configuration and metadata.
// Each project maintains its own isolated index database and settings.
type Project struct {
	// ID is the unique, immutable, URL-safe identifier for the project.
	// This is the slug - derived from the project name at creation time.
	// Example: "my-awesome-project" from name "My Awesome Project!"
	// It's used as the primary key in the database and for the database filename.
	ID string `json:"id"`

	// Name is the human-readable project name
	Name string `json:"name"`

	// Description provides additional context about the project
	Description string `json:"description"`

	// CreatedAt is the timestamp when the project was created
	CreatedAt int64 `json:"createdAt"`

	// UpdatedAt is the timestamp of the last modification
	UpdatedAt int64 `json:"updatedAt"`

	// Config contains all indexing and processing settings
	Config ProjectConfig `json:"config"`

	// IsIndexing indicates whether continuous indexing is enabled for this project
	// This state is persisted in the database
	IsIndexing bool `json:"isIndexing"`

	// ExpectedFiles is the total number of files scanned in the last indexing run
	ExpectedFiles int32 `json:"expectedFiles"`

	// ProcessedFiles is the number of files actually indexed in the last run
	ProcessedFiles int32 `json:"processedFiles"`

	// Stats contains current project statistics (not persisted in config DB)
	Stats *ProjectStats `json:"stats,omitempty"`
}

// ProjectConfig contains all configuration settings for project indexing.
// This defines what files to index and how to process them.
type ProjectConfig struct {
	// IncludePaths is a list of directories to include in indexing.
	// Can be from different file system locations (no single root path).
	IncludePaths []string `json:"includePaths"`

	// ExcludePatterns defines glob patterns for files/directories to exclude.
	// Examples: "node_modules", ".git", "*.min.js"
	ExcludePatterns []string `json:"excludePatterns"`

	// FileExtensions is managed automatically by the system based on available TOML parsers.
	// Manual overrides in the database are currently ignored to ensure 100% dynamic support.
	FileExtensions []string `json:"fileExtensions"`

	// RootPath is the absolute path that serves as the base for the project.
	// IncludePaths are resolved relative to this directory.
	RootPath string `json:"rootPath"`

	// AutoExcludeHidden determines whether to automatically exclude hidden files/directories.
	AutoExcludeHidden bool `json:"autoExcludeHidden"`

	// ContinuousIndexing enables file system watching for automatic re-indexing.
	ContinuousIndexing bool `json:"continuousIndexing"`

	// UseGitIgnore automatically includes patterns from .gitignore in the exclusion list.
	UseGitIgnore bool `json:"useGitIgnore"`

	// ChunkSizeMin is the minimum token count for a chunk (merge smaller ones).
	// Default: 60 tokens (auto-scaled to the selected embedding model)
	ChunkSizeMin int `json:"chunkSizeMin"`

	// ChunkSizeMax is the maximum token count for a chunk (split larger ones).
	// Default: 240 tokens (auto-adapted to the selected embedding model's MaxSequenceLength and PassagePrefix)
	ChunkSizeMax int `json:"chunkSizeMax"`

	// EmbeddingModel specifies which embedding model to use.
	// Default: "default" (uses the system's default model)
	EmbeddingModel string `json:"embeddingModel"`

	// EmbeddingBackend indicates which backend should be used (fastembed, onnx).
	EmbeddingBackend string `json:"embeddingBackend,omitempty"`

	// EmbeddingModelInfo stores the snapshot of the selected embedding model metadata.
	// This is persisted per-project so moving the project DB to another machine
	// provides enough information to (re)download or convert the model locally.
	EmbeddingModelInfo *EmbeddingModelInfo `json:"embeddingModelInfo,omitempty"`

	// MaxResponseBytes is the maximum byte size for MCP API responses.
	// Default: 100000 (100KB)
	MaxResponseBytes int `json:"maxResponseBytes"`
}

// EmbeddingModelInfo describes an embedding model entry either from the global catalog
// or from the per-project snapshot (stored inside project_meta).
type EmbeddingModelInfo struct {
	ID                   string `json:"id"`
	DisplayName          string `json:"displayName"`
	Backend              string `json:"backend"`
	Description          string `json:"description,omitempty"`
	Dimension            int    `json:"dimension"`
	DiskSizeBytes        int64  `json:"diskSizeBytes,omitempty"`
	RAMRequirementBytes  int64  `json:"ramRequirementBytes,omitempty"`
	CPULatencyMs         int    `json:"cpuLatencyMs,omitempty"`
	IsMultilingual       bool   `json:"isMultilingual"`
	CodeQuality          string `json:"codeQuality,omitempty"`
	Notes                string `json:"notes,omitempty"`
	SourceType           string `json:"sourceType"` // e.g., "onnx", "huggingface"
	SourceURI            string `json:"sourceUri,omitempty"`
	LocalPath            string `json:"localPath,omitempty"`
	TokenizerURI         string `json:"tokenizerUri,omitempty"`
	TokenizerLocalPath   string `json:"tokenizerLocalPath,omitempty"`
	License              string `json:"license,omitempty"`
	DownloadStatus       string `json:"downloadStatus,omitempty"` // e.g., "pending", "ready"
	RequiresConversion   bool   `json:"requiresConversion,omitempty"`
	PreferredFilename    string `json:"preferredFilename,omitempty"`
	CreatedAt            int64  `json:"createdAt,omitempty"`
	UpdatedAt            int64  `json:"updatedAt,omitempty"`
	CodeFocus            string `json:"codeFocus,omitempty"` // e.g., "general", "code-specialized"
	EstimatedTokensPerS  int    `json:"estimatedTokensPerSecond,omitempty"`
	SupportsQuantization bool   `json:"supportsQuantization,omitempty"`
	MaxSequenceLength    int    `json:"maxSequenceLength,omitempty"`
	QueryPrefix          string `json:"queryPrefix,omitempty"`
	PassagePrefix        string `json:"passagePrefix,omitempty"`
	PoolingType          string `json:"poolingType,omitempty"` // Optional GGUF pooling override: "mean", "cls", "last"
}

// Clone returns a deep copy of the metadata to avoid sharing pointers.
func (m *EmbeddingModelInfo) Clone() *EmbeddingModelInfo {
	if m == nil {
		return nil
	}
	copy := *m
	return &copy
}

// FilePreview represents a file with its metadata for display in the frontend.
type FilePreview struct {
	AbsolutePath string   `json:"absolutePath"`
	RelativePath string   `json:"relativePath"`
	Extension    string   `json:"extension"`
	Size         string   `json:"size"` // Human-readable size (e.g., "10 KB")
	Hidden       bool     `json:"hidden"`
	LastModified int64    `json:"lastModified"` // Unix timestamp of last modification
	IsDir        bool     `json:"isDir"`
	Lines        int      `json:"lines,omitempty"`
	Symbols      int      `json:"symbols,omitempty"`
	Languages    []string `json:"languages,omitempty"`
	ItemCount    int      `json:"itemCount,omitempty"`
}

// IndexingStatus defines the possible states of the indexing process.
// By using a custom type, Wails will generate a TypeScript union type.
type IndexingStatus string

const (
	// IndexingStatusIdle indicates the indexer is not running.
	IndexingStatusIdle IndexingStatus = "idle"
	// IndexingStatusIndexing indicates the indexer is actively processing files.
	IndexingStatusIndexing IndexingStatus = "indexing"
	// IndexingStatusLinking indicates the indexer is resolving symbol usages after the initial scan.
	IndexingStatusLinking IndexingStatus = "linking"
	// IndexingStatusPaused indicates the indexer is temporarily paused by the user.
	IndexingStatusPaused IndexingStatus = "paused"
	// IndexingStatusCompleted indicates the indexer has finished a run.
	IndexingStatusCompleted IndexingStatus = "completed"
	// IndexingStatusError indicates the indexer stopped due to an error.
	IndexingStatusError IndexingStatus = "error"
)

// IndexingProgress represents the current state of an indexing operation.
type IndexingProgress struct {
	TotalFiles       int32          `json:"totalFiles"`
	ProcessedFiles   int32          `json:"processedFiles"`
	LinkingTotal     int32          `json:"linkingTotal,omitempty"`
	LinkingProcessed int32          `json:"linkingProcessed,omitempty"`
	CurrentFile      string         `json:"currentFile"`
	Status           IndexingStatus `json:"status"` // e.g., "idle", "indexing", "linking", "paused", "completed", "error"
	Error            string         `json:"error,omitempty"`
}

// ProjectSummary provides a structural overview of the project for AI understanding.
type ProjectSummary struct {
	Languages      [][]any  `json:"languages"`
	Packages       []string `json:"packages"`
	EntryPoints    []string `json:"entryPoints"`
	MainComponents []string `json:"mainComponents"`
}

// ProjectStats contains current statistics about a project's index.
// These are computed from the index database, not stored in the config.
type ProjectStats struct {
	// TotalFiles is the number of indexed files
	TotalFiles int `json:"totalFiles"`

	// TotalChunks is the number of semantic chunks
	TotalChunks int `json:"totalChunks"`

	// TotalSymbols is the number of extracted symbols
	TotalSymbols int `json:"totalSymbols"`

	// DatabaseSize is the size of the index database in bytes
	DatabaseSize int64 `json:"databaseSize"`

	// LastIndexedAt is the timestamp of the last indexing operation
	LastIndexedAt *time.Time `json:"lastIndexedAt,omitempty"`

	// LastIndexedAtUnix is a unix timestamp helper for bindings
	LastIndexedAtUnix int64 `json:"lastIndexedAtUnix,omitempty"`

	// EmbeddingModels aggregates chunk counts per embedding model id.
	EmbeddingModels []ProjectEmbeddingModelUsage `json:"embeddingModels,omitempty"`

	// LastEmbeddingModel describes the embedding model that produced the current DB contents.
	LastEmbeddingModel *EmbeddingModelInfo `json:"lastEmbeddingModel,omitempty"`

	// IsIndexing indicates whether the project is currently being indexed
	IsIndexing bool `json:"isIndexing"`

	// IndexingProgress is the current indexing progress (0.0 to 1.0)
	IndexingProgress float64 `json:"indexingProgress"`

	// Summary provides a structural map of the project (languages, entry points, etc.)
	Summary *ProjectSummary `json:"summary,omitempty"`
}

// EmbeddingCapabilities describes available embedding backends on this machine.
type EmbeddingCapabilities struct {
	OnnxRuntimeAvailable     bool   `json:"onnxRuntimeAvailable"`
	LlamaCppRuntimeAvailable bool   `json:"llamaCppRuntimeAvailable"`
	ActiveExecutionProvider  string `json:"activeExecutionProvider,omitempty"`
}

// ProjectEmbeddingModelUsage summarizes how many chunks were built with a specific model.
type ProjectEmbeddingModelUsage struct {
	ModelID   string               `json:"modelId"`
	ChunkCount int                 `json:"chunkCount"`
	ModelInfo *EmbeddingModelInfo  `json:"modelInfo,omitempty"`
}

// OutlineNode represents the hierarchical structure of a file that was parsed by Tree-sitter.
type OutlineNode struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Kind      string         `json:"kind"`
	FilePath  string         `json:"filePath"`
	StartLine uint32         `json:"startLine"`
	EndLine   uint32         `json:"endLine"`
	Children  []*OutlineNode `json:"children,omitempty"`
}

// Chunk represents a piece of text from a file, along with its embedding.
// Extended with semantic chunking metadata for better code understanding.
type Chunk struct {
	ID         string    `json:"id"`
	ProjectID  string    `json:"projectId"`
	FilePath   string    `json:"filePath"`
	Content    string    `json:"content"` // Enriched content with metadata headers
	Embedding  []float32 `json:"embedding"`
	EmbeddingModelID string `json:"embeddingModelId,omitempty"`
	Similarity float64   `json:"similarity,omitempty"`
	LineStart  int       `json:"lineStart"`
	LineEnd    int       `json:"lineEnd"`
	CharStart  int       `json:"charStart"`
	CharEnd    int       `json:"charEnd"`
	CreatedAt  int64     `json:"createdAt"`
	UpdatedAt  int64     `json:"updatedAt"`

	// Semantic chunking metadata
	Language    string `json:"language,omitempty"`    // Programming language (e.g., "go", "python")
	SymbolName  string `json:"symbolName,omitempty"`  // Symbol name (e.g., function/class name)
	SymbolKind  string `json:"symbolKind,omitempty"`  // Symbol type (e.g., "function", "class", "method")
	Parent      string `json:"parent,omitempty"`      // Parent symbol (e.g., class name for methods)
	Signature   string `json:"signature,omitempty"`   // Function/method signature
	Visibility  string `json:"visibility,omitempty"`  // Access level (public, private, protected)
	PackageName string `json:"packageName,omitempty"` // Package/module name
	DocString   string `json:"docString,omitempty"`   // Documentation/comments
	TokenCount  int    `json:"tokenCount,omitempty"`  // Estimated token count
	IsCollapsed bool   `json:"isCollapsed,omitempty"` // Whether body was collapsed
	SourceCode  string `json:"sourceCode,omitempty"`  // Raw source code without enrichment
}

// IndexedFile represents a file that has been indexed with its current semantic stats.
type IndexedFile struct {
	Path         string   `json:"path"`
	Symbols      int      `json:"symbols"`
	Languages    []string `json:"languages"`
	Lines        int      `json:"lines"`
	LastModified int64    `json:"lastModified"`
	Size         string   `json:"size"`
}

// File represents a file that has been indexed.
type File struct {
	ID           string `json:"id"`
	ProjectID    string `json:"projectId"`
	Path         string `json:"path"`
	Hash         string `json:"hash"`
	IsVirtual    bool   `json:"isVirtual"`
	LastModified int64  `json:"lastModified"`
	SizeBytes    int64  `json:"sizeBytes"`
	ChunkCount   int    `json:"chunkCount"`
	CreatedAt    int64  `json:"createdAt"`
	UpdatedAt    int64  `json:"updatedAt"`
}

// Symbol represents a code symbol extracted from a file.
type Symbol struct {
	ID        string `json:"id"`
	ProjectID string `json:"projectId"`
	FilePath  string `json:"filePath"`
	Name      string `json:"name"`
	Kind      string `json:"kind"` // e.g., "function", "class", "variable"
	Line      int    `json:"line"`
	Character int    `json:"character"`
	Parent     string   `json:"parent,omitempty"`
	Implements []string `json:"implements,omitempty"`
	Language   string   `json:"language,omitempty"`
	CreatedAt  int64    `json:"createdAt"`
	UpdatedAt  int64    `json:"updatedAt"`
}

// SymbolUsage represents a reference to a symbol in the code.
// The 'Raw' fields are internal and used by the Linker to resolve TargetNodeID.
type SymbolUsage struct {
	ID               int64  `json:"id"`
	FilePath         string `json:"filePath"`
	CallerNodeID     string `json:"callerNodeId"`
	CallerName       string `json:"callerName,omitempty"`
	CallerKind       string `json:"callerKind,omitempty"`
	TargetNodeID     string `json:"targetNodeId,omitempty"`
	RawTargetName    string `json:"-"`
	RawTargetContext string `json:"-"`
	Line             int    `json:"line"`
	Column           int    `json:"column"`
}

// DefaultLockfileExcludePatterns returns dependency lockfile patterns across all
// supported languages. Lockfiles are auto-generated hash/URL manifests that add
// heavy indexing overhead and dilute semantic search quality while manifest files
// (package.json, go.mod, Cargo.toml, etc.) remain indexed.
func DefaultLockfileExcludePatterns() []string {
	return []string{
		"*.lock",              // Yarn, Bun, Rust (Cargo.lock), Python (poetry/Pipfile/uv/pdm), PHP (composer.lock), Dart (pubspec.lock), C++ (conan.lock)
		"package-lock.json",   // npm (JS/TS/Vue)
		"npm-shrinkwrap.json", // npm (JS/TS)
		"pnpm-lock.yaml",      // pnpm (JS/TS)
		"bun.lockb",           // Bun binary lockfile (JS/TS)
		"go.sum",              // Go
		"packages.lock.json",  // C# / .NET NuGet
		"Package.resolved",    // Swift Package Manager
		"gradle.lockfile",     // Java / Kotlin Gradle
		"vcpkg-lock.json",     // C / C++ vcpkg
	}
}

// DefaultExcludePatterns returns the default indexing exclusion patterns for new projects.
func DefaultExcludePatterns() []string {
	base := []string{"node_modules", ".git", ".cache", "dist", "build"}
	return append(base, DefaultLockfileExcludePatterns()...)
}

// NewProject creates a new Project instance with default configuration.
// Parameters:
//   - id: unique project identifier
//   - name: human-readable project name
//   - description: optional project description
//
// Returns a Project with sensible defaults for all configuration options.
func NewProject(id, name, description string) *Project {
	now := time.Now().Unix()
	return &Project{
		ID:          id,
		Name:        name,
		Description: description,
		CreatedAt:   now,
		UpdatedAt:   now,
		Config: ProjectConfig{
			IncludePaths:       []string{"."},
			ExcludePatterns:    DefaultExcludePatterns(),
			FileExtensions:     []string{},
			RootPath:           "",
			AutoExcludeHidden:  true,
			ContinuousIndexing: false,
			UseGitIgnore:       true,
			ChunkSizeMin:       110,
			ChunkSizeMax:       240,
			EmbeddingModel:     "fastembed/bge-small-en-v1.5",
			EmbeddingBackend:   "fastembed",
			MaxResponseBytes:   100000,
		},
		Stats: nil, // Stats are computed on demand
	}
}

// Validate checks if the project configuration is valid.
// Returns an error if any required field is missing or invalid.
func (p *Project) Validate() error {
	if p.ID == "" {
		return &ValidationError{Field: "id", Message: "project ID (slug) cannot be empty"}
	}
	if p.Name == "" {
		return &ValidationError{Field: "name", Message: "project name cannot be empty"}
	}
	if p.Config.ChunkSizeMin < 10 {
		return &ValidationError{Field: "chunkSizeMin", Message: "minimum chunk size must be at least 10 tokens"}
	}
	if p.Config.ChunkSizeMax < p.Config.ChunkSizeMin {
		return &ValidationError{Field: "chunkSizeMax", Message: "maximum chunk size must be greater than minimum"}
	}
	if p.Config.MaxResponseBytes < 1000 {
		return &ValidationError{Field: "maxResponseBytes", Message: "max response bytes must be at least 1000"}
	}
	if strings.TrimSpace(p.Config.RootPath) == "" {
		return &ValidationError{Field: "rootPath", Message: "project root path cannot be empty"}
	}
	return nil
}

// ValidationError represents a project validation error.
type ValidationError struct {
	Field   string
	Message string
}

// Error implements the error interface for ValidationError.
func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

// SymbolReference represents a location and content of a symbol usage.
type SymbolReference struct {
	Line    int    `json:"line"`
	Content string `json:"content"`
}

// FileSymbolReferences groups all symbol references within a single file.
type FileSymbolReferences struct {
	Path       string            `json:"path"`
	References []SymbolReference `json:"references"`
}

// TargetUsages groups references for a single resolved symbol target in tabular format [File, Line, Caller, Kind, Content].
type TargetUsages struct {
	TargetID   string  `json:"targetId"`
	TargetPath string  `json:"targetPath,omitempty"`
	TargetLine int     `json:"targetLine,omitempty"`
	Results    [][]any `json:"results"`
}

// SymbolReferencesResponse wraps one or more target usages.
type SymbolReferencesResponse struct {
	Targets []TargetUsages `json:"targets"`
}

// CallDetails represents a single call in the graph with context.
type CallDetails struct {
	Symbol   string        `json:"symbol"`
	Location string        `json:"location"` // Format: "path:line"
	Content  string        `json:"content,omitempty"`
	Calls    []CallDetails `json:"calls,omitempty"`
}

// CallGraphResponse represents a hierarchical call graph.
type CallGraphResponse struct {
	Root      CallDetails `json:"root"`
	Direction string      `json:"direction"`
}

// FindTodosResponse wraps the grouped list of discovered todos.
type FindTodosResponse struct {
	Categories map[string][]string `json:"categories"` // e.g., "FIXME" -> ["path|line|msg", ...]
	Stats      TodoStats           `json:"stats"`
}

// TodoStats provide a quick overview of technical debt counts.
type TodoStats struct {
	Total      int            `json:"total"`
	ByCategory map[string]int `json:"byCategory"`
}

// SymbolImplementation represents an explicit implementation of an interface/class.
type SymbolImplementation struct {
	SymbolName string `json:"symbolName"`
	Location   string `json:"location"` // Format: "path:line"
	Content    string `json:"content"`
}

// FindImplementationsResponse wraps the list of discovered implementations.
type FindImplementationsResponse struct {
	Implementations []SymbolImplementation `json:"implementations"`
	Warning         string                 `json:"warning,omitempty"`
}
