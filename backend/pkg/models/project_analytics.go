package models

// StatCount represents a labeled count metric for charts and breakdowns.
type StatCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// LanguageStat summarizes files, symbols, and chunks for a programming language.
type LanguageStat struct {
	Language string `json:"language"`
	Files    int    `json:"files"`
	Symbols  int    `json:"symbols"`
	Chunks   int    `json:"chunks"`
}

// FileTypeStat summarizes indexed files grouped by file extension.
type FileTypeStat struct {
	Extension string `json:"extension"`
	Files     int    `json:"files"`
	SizeBytes int64  `json:"sizeBytes"`
}

// DirectoryStat summarizes indexed files, symbols, chunks, and size for a directory or file entry.
type DirectoryStat struct {
	Name      string `json:"name"`
	Path      string `json:"path,omitempty"`
	IsDir     bool   `json:"isDir"`
	Files     int    `json:"files"`
	Symbols   int    `json:"symbols"`
	Chunks    int    `json:"chunks"`
	SizeBytes int64  `json:"sizeBytes"`
}

// TopSymbolStat describes a heavily referenced/called symbol from symbol_usages.
type TopSymbolStat struct {
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	FilePath   string `json:"filePath"`
	Line       int    `json:"line"`
	Callers    int    `json:"callers"`
	Resolved   bool   `json:"resolved"`
	IsExternal bool   `json:"isExternal"`
}

// TopFileStat describes a file ranked by symbol density or size.
type TopFileStat struct {
	Path      string `json:"path"`
	Symbols   int    `json:"symbols"`
	Chunks    int    `json:"chunks"`
	Lines     int    `json:"lines"`
	SizeBytes int64  `json:"sizeBytes"`
	UpdatedAt int64  `json:"updatedAt"`
}

// FileScatterPoint represents a single file in the lines-vs-symbols scatter plot.
type FileScatterPoint struct {
	Path      string `json:"path"`
	Lines     int    `json:"lines"`
	Symbols   int    `json:"symbols"`
	Chunks    int    `json:"chunks"`
	SizeBytes int64  `json:"sizeBytes"`
}

// ModuleDependency represents directed call traffic between two top-level directories.
type ModuleDependency struct {
	Source string `json:"source"`
	Target string `json:"target"`
	Count  int    `json:"count"`
}

// FanOutSymbolStat describes a symbol that invokes the most distinct targets.
type FanOutSymbolStat struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	FilePath string `json:"filePath"`
	Line     int    `json:"line"`
	Calls    int    `json:"calls"`
}

// UnreferencedSymbolStat describes a function/method candidate with zero recorded callers.
type UnreferencedSymbolStat struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	FilePath string `json:"filePath"`
	Line     int    `json:"line"`
}

// PagedTopSymbols holds a paginated slice of most-called symbols.
type PagedTopSymbols struct {
	Items []TopSymbolStat `json:"items"`
	Total int             `json:"total"`
}

// PagedTopFiles holds a paginated slice of ranked files.
type PagedTopFiles struct {
	Items []TopFileStat `json:"items"`
	Total int           `json:"total"`
}

// PagedUnreferencedSymbols holds a paginated slice of unreferenced function/method candidates.
type PagedUnreferencedSymbols struct {
	Items []UnreferencedSymbolStat `json:"items"`
	Total int                      `json:"total"`
}

// ProjectDetailedStats provides rich SQLite-backed analytics for the Stats dashboard.
type ProjectDetailedStats struct {
	RealFiles           int                      `json:"realFiles"`
	VirtualFiles        int                      `json:"virtualFiles"`
	TotalSourceBytes    int64                    `json:"totalSourceBytes"`
	TotalTokens         int64                    `json:"totalTokens"`
	TotalOutlineNodes   int                      `json:"totalOutlineNodes"`
	TotalReferences     int                      `json:"totalReferences"`
	ResolvedReferences  int                      `json:"resolvedReferences"`
	TotalImplements     int                      `json:"totalImplements"`
	DocumentedChunks    int                      `json:"documentedChunks"`
	TotalChunks         int                      `json:"totalChunks"`
	Languages           []LanguageStat           `json:"languages"`
	FileTypes           []FileTypeStat           `json:"fileTypes"`
	SymbolKinds         []StatCount              `json:"symbolKinds"`
	Visibility          []StatCount              `json:"visibility"`
	Directories         []DirectoryStat          `json:"directories"`
	TopCalledSymbols    []TopSymbolStat          `json:"topCalledSymbols"`
	TopCalledInternal   []TopSymbolStat          `json:"topCalledInternal"`
	TopCalledExternal   []TopSymbolStat          `json:"topCalledExternal"`
	TopFilesBySymbols   []TopFileStat            `json:"topFilesBySymbols"`
	TopFilesByLines     []TopFileStat            `json:"topFilesByLines"`
	RecentFiles         []TopFileStat            `json:"recentFiles"`
	FileScatter         []FileScatterPoint       `json:"fileScatter"`
	FileLineBuckets     []StatCount              `json:"fileLineBuckets"`
	ChunkTokenBuckets   []StatCount              `json:"chunkTokenBuckets"`
	TopFanOutSymbols    []FanOutSymbolStat       `json:"topFanOutSymbols"`
	UnreferencedSymbols []UnreferencedSymbolStat `json:"unreferencedSymbols"`
	UnreferencedCount   int                      `json:"unreferencedCount"`
	ModuleDependencies  []ModuleDependency       `json:"moduleDependencies"`
	ComputedAtUnix      int64                    `json:"computedAtUnix"`
}
