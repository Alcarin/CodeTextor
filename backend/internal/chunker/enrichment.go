/*
  File: enrichment.go
  Purpose: Chunk enrichment and semantic chunking based on parsed symbols.
  Author: CodeTextor project
  Notes: Transforms raw Symbol data into enriched, context-aware code chunks for embedding.
*/

package chunker

import (
	"CodeTextor/backend/pkg/utils"
	"fmt"
	"strings"
)

// CodeChunk represents an enriched, semantically meaningful unit of code.
// It combines the raw symbol information with additional context metadata.
type ChunkSymbol struct {
	Name string     `json:"name"`
	Kind SymbolKind `json:"kind"`
}

type CodeChunk struct {
	// Unique identifier (Hash of semantic metadata)
	ID string `json:"id"`

	// Core content
	Content    string `json:"content"`     // Enriched content with metadata headers
	SourceCode string `json:"source_code"` // Raw source code without enrichment

	// Location information
	FilePath  string `json:"file_path"`  // Path to the source file
	StartLine uint32 `json:"start_line"` // Starting line number (1-indexed)
	EndLine   uint32 `json:"end_line"`   // Ending line number (1-indexed)
	StartByte uint32 `json:"start_byte"` // Starting byte offset
	EndByte   uint32 `json:"end_byte"`   // Ending byte offset

	// Semantic metadata
	Language   string     `json:"language"`             // Programming language
	SymbolName string     `json:"symbol_name"`          // Name of the symbol (function, class, etc.)
	SymbolKind SymbolKind `json:"symbol_kind"`          // Type of symbol
	Parent     string     `json:"parent,omitempty"`     // Parent symbol (e.g., class for a method)
	Signature  string     `json:"signature,omitempty"`  // Function signature or type definition
	Visibility string     `json:"visibility,omitempty"` // public, private, protected, etc.
	Symbols    []ChunkSymbol

	// Context enrichment
	PackageName string   `json:"package_name,omitempty"` // Package/module name
	Imports     []string `json:"imports,omitempty"`      // Relevant imports for this chunk
	DocString   string   `json:"doc_string,omitempty"`   // Documentation/comments

	// Chunk metadata
	TokenCount  int  `json:"token_count"`  // Estimated token count
	IsCollapsed bool `json:"is_collapsed"` // Whether the body was collapsed
}

// ChunkEnricher handles the enrichment and transformation of parsed symbols into code chunks.
type ChunkEnricher struct {
	config ChunkConfig
}

// NewChunkEnricher creates a new chunk enricher with the given configuration.
func NewChunkEnricher(config ChunkConfig) *ChunkEnricher {
	return &ChunkEnricher{
		config: config,
	}
}

// refreshChunkContent regenerates the enriched content and token count for a chunk.
func (e *ChunkEnricher) refreshChunkContent(chunk *CodeChunk) {
	e.updateSymbolSummary(chunk)
	chunk.Content = e.buildEnrichedContentFromChunk(chunk)
	chunk.TokenCount = estimateTokenCount(chunk.Content)
}

func (e *ChunkEnricher) updateSymbolSummary(chunk *CodeChunk) {
	if len(chunk.Symbols) == 0 {
		return
	}

	if len(chunk.Symbols) == 1 {
		chunk.SymbolName = chunk.Symbols[0].Name
		chunk.SymbolKind = chunk.Symbols[0].Kind
		return
	}

	names := make([]string, 0, len(chunk.Symbols))
	for _, sym := range chunk.Symbols {
		label := sanitizeSymbolLabel(sym.Name, 60)
		if label != "" {
			names = append(names, fmt.Sprintf("%s (%s)", label, sym.Kind))
		} else {
			names = append(names, string(sym.Kind))
		}
	}

	chunk.SymbolName = truncateString(strings.Join(names, ", "), 100)
	chunk.SymbolKind = SymbolKind("group")
}

func sanitizeSymbolLabel(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if strings.ContainsAny(s, "\r\n\t") {
		s = strings.Join(strings.Fields(s), " ")
	}
	return truncateString(s, maxLen)
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen < 3 {
		return s[:maxLen]
	}
	cut := maxLen - 3
	for cut > 0 && (s[cut]&0xC0) == 0x80 {
		cut--
	}
	return s[:cut] + "..."
}

func (e *ChunkEnricher) buildEnrichedContentFromChunk(chunk *CodeChunk) string {
	var builder strings.Builder

	// File context
	builder.WriteString(fmt.Sprintf("# File: %s (%s)\n", chunk.FilePath, chunk.Language))

	// Symbol metadata (if available)
	if len(chunk.Symbols) > 0 {
		builder.WriteString("# Symbols: ")
		symbolEntries := make([]string, 0, len(chunk.Symbols))
		for _, sym := range chunk.Symbols {
			label := sanitizeSymbolLabel(sym.Name, 60)
			if label != "" {
				symbolEntries = append(symbolEntries, fmt.Sprintf("%s (%s)", label, sym.Kind))
			} else {
				symbolEntries = append(symbolEntries, string(sym.Kind))
			}
		}
		builder.WriteString(truncateString(strings.Join(symbolEntries, ", "), 160))
		builder.WriteString("\n")
	} else if chunk.SymbolName != "" {
		builder.WriteString(fmt.Sprintf("# Symbol: %s\n", sanitizeSymbolLabel(chunk.SymbolName, 100)))
	}

	builder.WriteString("\n")

	// Docstrings/comments (skip if already embedded in SourceCode via leading comment attachment)
	if e.config.IncludeComments && chunk.DocString != "" && !docAlreadyInSource(chunk.DocString, chunk.SourceCode) {
		docLines := strings.Split(chunk.DocString, "\n")
		for _, line := range docLines {
			builder.WriteString("// ")
			builder.WriteString(strings.TrimSpace(line))
			builder.WriteString("\n")
		}
		builder.WriteString("\n")
	}

	// Source content
	builder.WriteString(chunk.SourceCode)
	return builder.String()
}

// EnrichParseResult converts a ParseResult into enriched CodeChunks.
// It performs the following transformations:
//   - Extracts semantic metadata from symbols
//   - Adds file and language context
//   - Merges leading comments into chunks
//   - Adds package/import information
//   - Estimates token counts
//
// Parameters:
//   - result: The parsed file result containing symbols and metadata
//
// Returns a slice of enriched CodeChunks ready for embedding.
func (e *ChunkEnricher) EnrichParseResult(result *ParseResult) []CodeChunk {
	var chunks []CodeChunk

	// Extract package name from metadata if available
	packageName := result.Metadata["package"]

	skipSymbol := computeSkippableSymbols(result.Symbols, result.Language)

	// Track occurrences of the same span/name to keep IDs unique (same as outline builder)
	idCounters := make(map[string]int)

	// Process each symbol and convert to enriched chunk
	for idx, symbol := range result.Symbols {
		// Skip link-only symbols (handled within their parent sections)
		if symbol.Kind == SymbolMarkdownLink {
			continue
		}

		if skipSymbol[idx] {
			continue
		}

		// Skip local variables/constants (only keep top-level ones)
		if (symbol.Kind == SymbolVariable || symbol.Kind == SymbolConstant) && symbol.Parent != "" {
			continue
		}

		idKey := fmt.Sprintf("%s:%d:%d:%s", result.FilePath, symbol.StartLine, symbol.EndLine, symbol.Name)
		idCounters[idKey]++

		chunk := e.symbolToChunk(symbol, result)
		chunk.ID = utils.GenerateSymbolID(result.FilePath, symbol.StartLine, symbol.EndLine, symbol.Name, idCounters[idKey])
		chunk.PackageName = packageName
		chunk.Imports = result.Imports
		chunks = append(chunks, chunk)
	}

	return chunks
}

// symbolToChunk converts a single Symbol into an enriched CodeChunk.
// Parameters:
//   - symbol: The symbol to convert
//   - result: The parent ParseResult for additional context
//
// Returns an enriched CodeChunk with all metadata populated.
func (e *ChunkEnricher) symbolToChunk(symbol Symbol, result *ParseResult) CodeChunk {
	chunk := CodeChunk{
		SourceCode:  symbol.Source,
		FilePath:    result.FilePath,
		StartLine:   symbol.StartLine,
		EndLine:     symbol.EndLine,
		StartByte:   symbol.StartByte,
		EndByte:     symbol.EndByte,
		Language:    result.Language,
		SymbolName:  truncateString(symbol.Name, 100),
		SymbolKind:  symbol.Kind,
		Parent:      symbol.Parent,
		Signature:   symbol.Signature,
		Visibility:  symbol.Visibility,
		DocString:   symbol.DocString,
		IsCollapsed: false,
		Symbols: []ChunkSymbol{
			{Name: symbol.Name, Kind: symbol.Kind},
		},
	}
	e.refreshChunkContent(&chunk)
	return chunk
}

// buildEnrichedContent constructs the chunk content with contextual metadata.
// The enriched content includes:
//   - File path header
//   - Language identifier
//   - Symbol type and name
//   - Parent context (if applicable)
//   - Documentation/comments
//   - The actual source code
//
// This enrichment helps the embedding model understand the context and purpose
// of the code chunk, improving retrieval quality.
//
// Parameters:
//   - symbol: The symbol to enrich
//   - result: The parse result for additional context
//
// Returns the enriched content as a string.
func (e *ChunkEnricher) buildEnrichedContent(symbol Symbol, result *ParseResult) string {
	chunk := CodeChunk{
		FilePath:   result.FilePath,
		Language:   result.Language,
		SymbolName: symbol.Name,
		SymbolKind: symbol.Kind,
		Parent:     symbol.Parent,
		Signature:  symbol.Signature,
		Visibility: symbol.Visibility,
		DocString:  symbol.DocString,
		SourceCode: symbol.Source,
	}
	return e.buildEnrichedContentFromChunk(&chunk)
}

// MergeSmallChunks combines adjacent small chunks to meet the minimum chunk size.
// This is useful when parsing produces many tiny symbols that would be inefficient
// to embed separately.
//
// Parameters:
//   - chunks: The input chunks to potentially merge
//
// Returns a slice of chunks where small adjacent chunks have been combined.
func (e *ChunkEnricher) MergeSmallChunks(chunks []CodeChunk) []CodeChunk {
	if !e.config.MergeSmallChunks || len(chunks) == 0 {
		return chunks
	}

	var merged []CodeChunk
	var current *CodeChunk
	currentWasMerged := false
	maxSize := e.effectiveMaxChunkSize()
	verySmallThreshold := 50
	if e.config.MinChunkSize > 0 && e.config.MinChunkSize < verySmallThreshold {
		verySmallThreshold = e.config.MinChunkSize
	}
	if maxThird := maxSize / 3; maxThird > 0 && maxThird < verySmallThreshold {
		verySmallThreshold = maxThird
	}
	if verySmallThreshold < 10 {
		verySmallThreshold = 10
	}

	for i := 0; i < len(chunks); i++ {
		chunk := chunks[i]

		// If this is the first chunk or we can't merge, start a new group
		if current == nil {
			current = &chunk
			currentWasMerged = false
			continue
		}

		// Check if we should merge this chunk with the current one
		// Merge if:
		// 1. Both chunks are below MinChunkSize, OR
		// 2. Current chunk is very small, hasn't already been merged, and the merge won't exceed maxSize, OR
		// 3. Incoming chunk is very small and merging won't exceed maxSize
		wouldExceedMax := (current.TokenCount + chunk.TokenCount) > maxSize
		currentTiny := current.TokenCount < verySmallThreshold
		incomingTiny := chunk.TokenCount < verySmallThreshold
		bothBelowMin := current.TokenCount < e.config.MinChunkSize && chunk.TokenCount < e.config.MinChunkSize

		if current.TokenCount >= maxSize {
			merged = append(merged, *current)
			current = &chunk
			currentWasMerged = false
			continue
		}

		shouldMerge := current.FilePath == chunk.FilePath &&
			current.Language == chunk.Language &&
			chunkSemanticGroup(*current) == chunkSemanticGroup(chunk) &&
			!wouldExceedMax &&
			(bothBelowMin ||
				(!currentWasMerged && currentTiny) ||
				incomingTiny)

		if shouldMerge {
			// Merge the chunks
			currentWasMerged = true
			*current = e.mergeTwoChunks(*current, chunk)
			continue
		}

		// If the incoming chunk is tiny but couldn't merge with the previous chunk (e.g. the merge
		// would exceed maxSize), try to merge it with the next chunk to avoid isolated tiny chunks.
		if chunk.TokenCount < verySmallThreshold && i+1 < len(chunks) {
			nextChunk := chunks[i+1]
			forwardWouldExceedMax := (chunk.TokenCount + nextChunk.TokenCount) > maxSize
			forwardShouldMerge := chunk.FilePath == nextChunk.FilePath &&
				chunk.Language == nextChunk.Language &&
				chunkSemanticGroup(chunk) == chunkSemanticGroup(nextChunk) &&
				!forwardWouldExceedMax

			if forwardShouldMerge {
				merged = append(merged, *current)
				mergedForward := e.mergeTwoChunks(chunk, nextChunk)
				current = &mergedForward
				currentWasMerged = true
				i++ // Skip the chunk we just consumed via forward merge
				continue
			}
		}

		if current.TokenCount >= maxSize {
			merged = append(merged, *current)
			current = nil
			continue
		}

		// Save the current chunk and start a new one
		merged = append(merged, *current)
		current = &chunk
		currentWasMerged = false
	}
	// Don't forget the last chunk
	if current != nil {
		merged = append(merged, *current)
	}

	return merged
}

// mergeTwoChunks combines two chunks into a single chunk.
// Used internally by MergeSmallChunks.
//
// Parameters:
//   - first: The first chunk
//   - second: The second chunk
//
// Returns a new chunk that combines both inputs.
func (e *ChunkEnricher) mergeTwoChunks(first, second CodeChunk) CodeChunk {
	merged := first
	// Maintain the ID of the first chunk for the merged one
	// (or we could generate a new composite ID, but sticking to one is simpler)
	merged.ID = first.ID
	merged.Symbols = append(append([]ChunkSymbol{}, merged.Symbols...), second.Symbols...)

	// Update range to span both chunks - ensure we always have min/max lines
	if second.StartLine < merged.StartLine {
		merged.StartLine = second.StartLine
	}
	if second.EndLine > merged.EndLine {
		merged.EndLine = second.EndLine
	}

	// Update byte range similarly
	if second.StartByte < merged.StartByte || merged.StartByte == 0 {
		merged.StartByte = second.StartByte
	}
	if second.EndByte > merged.EndByte {
		merged.EndByte = second.EndByte
	}

	// Combine source code with spacing, optionally stripping comments from text chunks when comments disabled
	firstSource := merged.SourceCode
	secondSource := second.SourceCode
	if !e.config.IncludeComments && merged.SymbolKind == "text" {
		firstSource = stripCommentLines(firstSource)
	}
	if !e.config.IncludeComments && second.SymbolKind == "text" {
		secondSource = stripCommentLines(secondSource)
	}

	switch {
	case strings.TrimSpace(firstSource) == "":
		merged.SourceCode = secondSource
	case strings.TrimSpace(secondSource) == "":
		merged.SourceCode = firstSource
	default:
		merged.SourceCode = strings.TrimRight(firstSource, "\n") + "\n\n" + strings.TrimLeft(secondSource, "\n")
	}

	// Combine docstrings if both present
	if first.DocString != "" && second.DocString != "" {
		merged.DocString = first.DocString + "\n" + second.DocString
	} else if second.DocString != "" {
		merged.DocString = second.DocString
	}

	e.refreshChunkContent(&merged)
	return merged
}

func stripCommentLines(source string) string {
	lines := strings.Split(source, "\n")
	filtered := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "//") ||
			strings.HasPrefix(trimmed, "#") ||
			strings.HasPrefix(trimmed, "/*") ||
			strings.HasPrefix(trimmed, "<!--") {
			continue
		}
		filtered = append(filtered, line)
	}
	return strings.Join(filtered, "\n")
}

func chunkSemanticGroup(chunk CodeChunk) string {
	if hasTemplateSymbol(chunk.Symbols) || isTemplateKind(chunk.SymbolKind) {
		return "template"
	}
	if hasStyleSymbol(chunk.Symbols) || isStyleKind(chunk.SymbolKind) {
		return "style"
	}
	return "code"
}

func hasTemplateSymbol(symbols []ChunkSymbol) bool {
	for _, sym := range symbols {
		if isTemplateKind(sym.Kind) {
			return true
		}
	}
	return false
}

func hasStyleSymbol(symbols []ChunkSymbol) bool {
	for _, sym := range symbols {
		if isStyleKind(sym.Kind) {
			return true
		}
	}
	return false
}

func isTemplateKind(kind SymbolKind) bool {
	return kind == SymbolElement
}

func isStyleKind(kind SymbolKind) bool {
	switch kind {
	case SymbolStyle, SymbolCSSRule, SymbolCSSMedia, SymbolCSSKeyframes:
		return true
	default:
		return false
	}
}

func (e *ChunkEnricher) effectiveMaxChunkSize() int {
	size := e.config.MaxChunkSize
	if size <= 0 {
		size = DefaultChunkConfig().MaxChunkSize
	}
	if size < 20 {
		size = 20
	}
	return size
}

func (e *ChunkEnricher) preferredChunkSize() int {
	return e.effectiveMaxChunkSize()
}

func computeSkippableSymbols(symbols []Symbol, fileLanguage string) []bool {
	skip := make([]bool, len(symbols))

	// Helper: returns true if symbol s will be skipped anyway as a local var/const or markdown link.
	isDroppedLeaf := func(s Symbol) bool {
		if s.Kind == SymbolMarkdownLink {
			return true
		}
		if (s.Kind == SymbolVariable || s.Kind == SymbolConstant) && s.Parent != "" {
			return true
		}
		return false
	}

	// Pass 1: Skip container symbols whose body is already broken down into child symbols
	// (prevents 2x-4x chunk duplication on nested JSON objects, TS/Java/Python classes, HTML/Vue blocks).
	for i := range symbols {
		if isDroppedLeaf(symbols[i]) {
			continue
		}
		switch symbols[i].Kind {
		case SymbolElement, SymbolScript, SymbolStyle, SymbolCSSRule, SymbolCSSMedia, SymbolCSSKeyframes,
			SymbolKind("property"), SymbolKind("object"), SymbolKind("array"),
			SymbolClass, SymbolInterface, SymbolNamespace, SymbolModule:
			for j := range symbols {
				if i == j || isDroppedLeaf(symbols[j]) {
					continue
				}
				if symbolContains(symbols[i], symbols[j]) {
					skip[i] = true
					break
				}
			}
		case SymbolMarkdownHeading:
			for j := range symbols {
				if i == j || isDroppedLeaf(symbols[j]) {
					continue
				}
				if symbols[j].Parent == symbols[i].Name &&
					symbols[j].StartLine >= symbols[i].StartLine {
					skip[i] = true
					break
				}
			}
		}
	}

	// Pass 2: Skip nested/embedded symbols inside an executable code unit
	// (e.g., SQL table/query symbols extracted from string literals inside Go/TS/Python methods,
	// or inner helper symbols already covered verbatim by the enclosing function's chunk).
	for i := range symbols {
		if skip[i] || isDroppedLeaf(symbols[i]) {
			continue
		}
		if symbols[i].Kind != SymbolFunction && symbols[i].Kind != SymbolMethod {
			continue
		}
		for j := range symbols {
			if i == j || skip[j] {
				continue
			}
			if symbolContains(symbols[i], symbols[j]) {
				skip[j] = true
				continue
			}
			// Embedded sub-language symbols (e.g., SQL parsed across multiple string ranges)
			// can span past a single method's end byte; skip if their start falls inside this method.
			if fileLanguage != "" && symbols[j].Language != "" && symbols[j].Language != fileLanguage &&
				symbolStartsInside(symbols[i], symbols[j]) {
				skip[j] = true
			}
		}
	}

	return skip
}

func symbolStartsInside(parent, child Symbol) bool {
	if parent.StartByte != 0 || parent.EndByte != 0 {
		return child.StartByte >= parent.StartByte && child.StartByte < parent.EndByte
	}
	return child.StartLine >= parent.StartLine && child.StartLine <= parent.EndLine
}

func docAlreadyInSource(docString, sourceCode string) bool {
	if docString == "" || sourceCode == "" {
		return false
	}
	for _, rawLine := range strings.Split(docString, "\n") {
		cleaned := strings.TrimSpace(rawLine)
		cleaned = strings.TrimLeft(cleaned, "/*#<!- \t")
		cleaned = strings.TrimSpace(cleaned)
		if len(cleaned) < 4 {
			continue
		}
		return strings.Contains(sourceCode, cleaned)
	}
	return false
}

func symbolContains(parent, child Symbol) bool {
	if parent.StartByte != 0 || parent.EndByte != 0 {
		if parent.StartByte > child.StartByte || parent.EndByte < child.EndByte {
			return false
		}
		if parent.StartByte == child.StartByte && parent.EndByte == child.EndByte {
			return false
		}
		return true
	}

	if parent.StartLine > child.StartLine || parent.EndLine < child.EndLine {
		return false
	}
	if parent.StartLine == child.StartLine && parent.EndLine == child.EndLine {
		return false
	}
	return true
}

// SplitLargeChunks splits chunks that exceed the maximum token limit.
// This ensures that no chunk is too large for the embedding model.
// Note: We compare against Content (enriched) token count, since that's what
// gets embedded, but we split based on SourceCode to maintain proper boundaries.
//
// Parameters:
//   - chunks: The input chunks to potentially split
//
// Returns a slice of chunks where large chunks have been split.
func (e *ChunkEnricher) SplitLargeChunks(chunks []CodeChunk) []CodeChunk {
	var result []CodeChunk
	target := e.preferredChunkSize()

	for _, chunk := range chunks {
		// Check if the enriched content exceeds the limit
		if chunk.TokenCount > target {
			// Split this chunk based on source code
			splitChunks := e.splitChunk(chunk, target)
			result = append(result, splitChunks...)
		} else {
			// Keep as-is
			result = append(result, chunk)
		}
	}

	return result
}

// splitChunk splits a single large chunk into multiple smaller chunks.
// It tries to split at natural boundaries (newlines) when possible.
// Strategy: We estimate the overhead of enrichment headers (~200 chars = 50 tokens)
// and split the source code to ensure the final enriched content stays under the limit.
//
// Parameters:
//   - chunk: The chunk to split
//
// Returns a slice of smaller chunks.
func (e *ChunkEnricher) splitChunk(chunk CodeChunk, targetTokens int) []CodeChunk {
	lines := strings.Split(chunk.SourceCode, "\n")
	var result []CodeChunk
	var currentLines []string
	if targetTokens <= 0 {
		targetTokens = e.effectiveMaxChunkSize()
	}

	firstHeaderOverhead := e.estimateHeaderOverhead(chunk, true)
	contHeaderOverhead := e.estimateHeaderOverhead(chunk, false)

	maxSourceTokensFor := func(isFirstPart bool) int {
		overhead := contHeaderOverhead
		if isFirstPart {
			overhead = firstHeaderOverhead
		}
		budget := targetTokens - overhead
		if budget < 10 {
			budget = 10
		}
		return budget
	}

	var currentTokens int
	startLine := chunk.StartLine
	currentByteOffset := chunk.StartByte
	chunkStartByte := chunk.StartByte
	emittedParts := 0

	emitPart := func(partLines []string, sLine, eLine, sByte, eByte uint32, counter int) {
		includeDoc := emittedParts == 0
		emittedParts++
		newChunk := e.createSplitChunk(chunk, partLines, sLine, eLine, sByte, eByte, counter, includeDoc)
		result = e.appendBalancedChunk(result, newChunk, targetTokens)
	}

	for i, line := range lines {
		lineTokens := estimateTokenCount(line)
		lineByteLen := uint32(len(line))
		maxSourceTokens := maxSourceTokensFor(emittedParts == 0)

		if lineTokens > maxSourceTokens {
			if len(currentLines) > 0 {
				endLine := startLine + uint32(len(currentLines)) - 1
				emitPart(currentLines, startLine, endLine, chunkStartByte, currentByteOffset, 1)
				currentLines = []string{}
				currentTokens = 0
				maxSourceTokens = maxSourceTokensFor(emittedParts == 0)
			}

			subLines := splitLongLineByTokens(line, maxSourceTokens)
			linePartByteOffset := currentByteOffset
			currentLineNum := chunk.StartLine + uint32(i)
			for subIdx, subLine := range subLines {
				subLineByteLen := uint32(len(subLine))
				emitPart([]string{subLine}, currentLineNum, currentLineNum, linePartByteOffset, linePartByteOffset+subLineByteLen, subIdx+1)
				linePartByteOffset += subLineByteLen
			}
			currentByteOffset += lineByteLen + 1
			startLine = chunk.StartLine + uint32(i) + 1
			chunkStartByte = currentByteOffset
			continue
		}

		if currentTokens+lineTokens > maxSourceTokens && len(currentLines) > 0 {
			endLine := startLine + uint32(len(currentLines)) - 1
			emitPart(currentLines, startLine, endLine, chunkStartByte, currentByteOffset, 1)
			currentLines = []string{}
			currentTokens = 0
			startLine = chunk.StartLine + uint32(i)
			chunkStartByte = currentByteOffset
		}

		currentLines = append(currentLines, line)
		currentTokens += lineTokens
		currentByteOffset += lineByteLen + 1
	}

	if len(currentLines) > 0 {
		endLine := startLine + uint32(len(currentLines)) - 1
		finalByte := currentByteOffset
		if finalByte > chunk.EndByte {
			finalByte = chunk.EndByte
		}
		emitPart(currentLines, startLine, endLine, chunkStartByte, finalByte, 1)
	}

	return result
}

func (e *ChunkEnricher) estimateHeaderOverhead(original CodeChunk, includeDocString bool) int {
	headerOnly := original
	headerOnly.SourceCode = ""
	if !includeDocString {
		headerOnly.DocString = ""
	}
	// +4 tokens reserve for the "[start-end]" range suffix added to SymbolName
	return estimateTokenCount(e.buildEnrichedContentFromChunk(&headerOnly)) + 4
}

func splitLongLineByTokens(line string, maxTokens int) []string {
	if maxTokens < 10 {
		maxTokens = 10
	}
	if estimateTokenCount(line) <= maxTokens {
		return []string{line}
	}

	runes := []rune(line)
	var parts []string
	start := 0
	for start < len(runes) {
		// Start with an optimistic span (~2 runes/token) and adjust to fit maxTokens.
		span := maxTokens * 2
		if span < 8 {
			span = 8
		}
		end := start + span
		if end > len(runes) {
			end = len(runes)
		}

		// Shrink if dense punctuation/subwords still exceed maxTokens.
		for end > start+1 && estimateTokenCount(string(runes[start:end])) > maxTokens {
			step := (end - start) / 4
			if step < 1 {
				step = 1
			}
			end -= step
		}

		// Grow modestly if prose/long tokens leave generous room in the budget.
		for end < len(runes) {
			next := end + span/2
			if next > len(runes) {
				next = len(runes)
			}
			if estimateTokenCount(string(runes[start:next])) > maxTokens {
				break
			}
			end = next
		}

		parts = append(parts, string(runes[start:end]))
		start = end
	}
	return parts
}

func (e *ChunkEnricher) createSplitChunk(original CodeChunk, lines []string, startLine, endLine, startByte, endByte uint32, counter int, includeDocString bool) CodeChunk {
	split := original
	split.StartLine = startLine
	split.EndLine = endLine
	split.StartByte = startByte
	split.EndByte = endByte
	if !includeDocString {
		split.DocString = ""
	}
	split.SourceCode = strings.Join(lines, "\n")
	split.SymbolName = truncateString(fmt.Sprintf("%s[%d-%d]", original.SymbolName, startLine, endLine), 100)
	split.Content = e.buildEnrichedContentFromChunk(&split)
	split.TokenCount = estimateTokenCount(split.Content)

	// Ensure unique ID for fragments of the same line range
	split.ID = utils.GenerateSymbolID(original.FilePath, startLine, endLine, original.SymbolName, counter)

	return split
}

func (e *ChunkEnricher) appendBalancedChunk(result []CodeChunk, chunk CodeChunk, target int) []CodeChunk {
	maxSize := e.effectiveMaxChunkSize()
	if chunk.TokenCount > maxSize && target > 20 {
		nextTarget := target / 2
		if nextTarget < 20 {
			nextTarget = 20
		}
		if nextTarget < target {
			subChunks := e.splitChunk(chunk, nextTarget)
			if len(subChunks) > 1 {
				return append(result, subChunks...)
			}
		}
	}
	return append(result, chunk)
}

// estimateTokenCount estimates token count using the code-aware estimator.
func estimateTokenCount(text string) int {
	return EstimateTokenCount(text)
}
