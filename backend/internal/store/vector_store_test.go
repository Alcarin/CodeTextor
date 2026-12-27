package store

import (
	"CodeTextor/backend/pkg/models"
	"fmt"
	"testing"
)

func TestRemoveDirectoryAndArtifactsDoesNotMatchWildcardSiblings(t *testing.T) {
	t.Setenv("CODETEXTOR_APP_DATA", t.TempDir())

	vs, err := NewVectorStore("proj-1", "proj-1")
	if err != nil {
		t.Fatalf("NewVectorStore failed: %v", err)
	}
	defer vs.Close()

	files := []*models.File{
		{ID: "my_pkg/a.go", Path: "my_pkg/a.go", Hash: "h1", LastModified: 1, SizeBytes: 10},
		{ID: "myXpkg/b.go", Path: "myXpkg/b.go", Hash: "h2", LastModified: 1, SizeBytes: 10},
		{ID: "my_pkg_extra/c.go", Path: "my_pkg_extra/c.go", Hash: "h3", LastModified: 1, SizeBytes: 10},
	}
	for _, f := range files {
		if _, err := vs.InsertFileTasksInTransaction(f, nil, nil, nil, nil); err != nil {
			t.Fatalf("InsertFileTasksInTransaction(%s) failed: %v", f.Path, err)
		}
	}

	removed, err := vs.RemoveDirectoryAndArtifacts("my_pkg")
	if err != nil {
		t.Fatalf("RemoveDirectoryAndArtifacts failed: %v", err)
	}
	if removed != 1 {
		t.Fatalf("removed = %d, want 1", removed)
	}

	remaining, err := vs.ListPhysicalFilePaths()
	if err != nil {
		t.Fatalf("ListPhysicalFilePaths failed: %v", err)
	}
	if len(remaining) != 2 {
		t.Fatalf("remaining files = %v, want 2 sibling files preserved", remaining)
	}
}

func TestClassifyTodoCategory(t *testing.T) {
	keywords := []string{"FIXME", "TODO", "HACK", "XXX", "NOTE"}
	cases := []struct {
		input string
		want  string
	}{
		{"TODO: add tests", "TODO"},
		{"  * FIXME: broken lock", "FIXME"},
		{"- **NOTE:** check docs", "NOTE"},
		{"// HACK(dev): temporary", "HACK"},
		{"Some docstring mentioning TODO: refactor", "TODO"},
		{"plain comment without marker", "OTHER"},
	}
	for _, tc := range cases {
		if got := classifyTodoCategory(tc.input, keywords); got != tc.want {
			t.Errorf("classifyTodoCategory(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestVectorCacheTopKZeroDoesNotPanic(t *testing.T) {
	var c vectorCache
	c.valid = true
	c.dim = 2
	c.ids = []string{"a"}
	c.vectors = []float32{1, 0}

	if got := c.topK([]float32{1, 0}, 0); got != nil {
		t.Fatalf("topK(0) = %v, want nil", got)
	}
	if got := c.topK([]float32{1, 0}, -5); got != nil {
		t.Fatalf("topK(-5) = %v, want nil", got)
	}
}

func TestInsertFileTasksOutlineAndSemanticStatsFunctional(t *testing.T) {
	t.Setenv("CODETEXTOR_APP_DATA", t.TempDir())

	vs, err := NewVectorStore("proj-func", "proj-func")
	if err != nil {
		t.Fatalf("NewVectorStore failed: %v", err)
	}
	defer vs.Close()

	file := &models.File{
		ID:           "pkg/service.go",
		Path:         "pkg/service.go",
		Hash:         "hash-1",
		LastModified: 100,
		SizeBytes:    250,
		ChunkCount:   1,
	}
	chunks := []*models.Chunk{
		{
			ID:               "chunk-1",
			FilePath:         "pkg/service.go",
			Content:          "func Run() {}",
			SourceCode:       "func Run() {}",
			Embedding:        []float32{1, 0, 0},
			EmbeddingModelID: "test-model",
			LineStart:        1,
			LineEnd:          42,
			Language:         "go",
			SymbolName:       "Run",
			SymbolKind:       "function",
		},
	}
	symbols := []*models.Symbol{
		{ID: "sym-1", Name: "Run", Kind: "function", Line: 1, Language: "go"},
		{ID: "todo-1", Name: "TODO: optimize loop", Kind: "todo", Line: 5, Language: "go"},
	}
	outline := []*models.OutlineNode{
		{
			ID: "n-root", Name: "Service", Kind: "struct", StartLine: 1, EndLine: 42,
			Children: []*models.OutlineNode{
				{ID: "n-child", Name: "Run", Kind: "method", StartLine: 10, EndLine: 25},
			},
		},
	}

	created, err := vs.InsertFileTasksInTransaction(file, chunks, symbols, outline, nil)
	if err != nil || !created {
		t.Fatalf("InsertFileTasksInTransaction = (%v, %v), want (true, nil)", created, err)
	}

	// Verify nested outline nodes persisted via prepared statement
	nodes, err := vs.GetOutlineNodes([]string{"n-root", "n-child"})
	if err != nil {
		t.Fatalf("GetOutlineNodes failed: %v", err)
	}
	if len(nodes) != 2 {
		t.Fatalf("GetOutlineNodes len = %d, want 2", len(nodes))
	}

	// Verify semantic stats (lines, symbols, languages)
	stats, err := vs.GetFileSemanticStats([]string{"pkg/service.go"})
	if err != nil {
		t.Fatalf("GetFileSemanticStats failed: %v", err)
	}
	st, ok := stats["pkg/service.go"]
	if !ok || st.Lines != 42 || st.Symbols != 2 || len(st.Languages) != 1 || st.Languages[0] != "go" {
		t.Fatalf("unexpected semantic stats: %+v", st)
	}

	// Verify GetTodos categorizes the inserted todo
	todos, err := vs.GetTodos()
	if err != nil {
		t.Fatalf("GetTodos failed: %v", err)
	}
	if len(todos["TODO"]) != 1 || todos["TODO"][0] != "todo-1" {
		t.Fatalf("unexpected todos: %+v", todos)
	}

	// Verify vector search + cache invalidation on new insert
	res, err := vs.SearchSimilarChunks([]float32{1, 0, 0}, "test-model", 5)
	if err != nil || len(res) != 1 || res[0].ID != "chunk-1" {
		t.Fatalf("initial SearchSimilarChunks = (%+v, %v), want chunk-1", res, err)
	}

	file2 := &models.File{ID: "pkg/other.go", Path: "pkg/other.go", Hash: "hash-2", LastModified: 101, SizeBytes: 100}
	chunks2 := []*models.Chunk{
		{
			ID: "chunk-2", FilePath: "pkg/other.go", Content: "func Other() {}",
			Embedding: []float32{0, 1, 0}, EmbeddingModelID: "test-model", LineStart: 1, LineEnd: 10, Language: "go",
		},
	}
	if _, err := vs.InsertFileTasksInTransaction(file2, chunks2, nil, nil, nil); err != nil {
		t.Fatalf("second insert failed: %v", err)
	}
	res2, err := vs.SearchSimilarChunks([]float32{0, 1, 0}, "test-model", 1)
	if err != nil || len(res2) != 1 || res2[0].ID != "chunk-2" {
		t.Fatalf("post-insert SearchSimilarChunks = (%+v, %v), want chunk-2", res2, err)
	}
}

func TestGetOutlineNodesAndSemanticStatsBatchingOver500(t *testing.T) {
	t.Setenv("CODETEXTOR_APP_DATA", t.TempDir())

	vs, err := NewVectorStore("proj-batch", "proj-batch")
	if err != nil {
		t.Fatalf("NewVectorStore failed: %v", err)
	}
	defer vs.Close()

	var nodeIDs []string
	var paths []string
	var outline []*models.OutlineNode
	for i := 0; i < 550; i++ {
		id := fmt.Sprintf("node-%d", i)
		nodeIDs = append(nodeIDs, id)
		outline = append(outline, &models.OutlineNode{ID: id, Name: id, Kind: "function", StartLine: uint32(i + 1), EndLine: uint32(i + 2)})
		paths = append(paths, fmt.Sprintf("dir/file-%d.go", i))
	}

	file := &models.File{ID: "dir/file-0.go", Path: "dir/file-0.go", Hash: "h", LastModified: 1, SizeBytes: 10}
	if _, err := vs.InsertFileTasksInTransaction(file, nil, []*models.Symbol{{ID: "s0", Name: "f", Kind: "function", Line: 1, Language: "go"}}, outline, nil); err != nil {
		t.Fatalf("insert failed: %v", err)
	}

	gotNodes, err := vs.GetOutlineNodes(nodeIDs)
	if err != nil {
		t.Fatalf("GetOutlineNodes(>500) failed: %v", err)
	}
	if len(gotNodes) != 550 {
		t.Fatalf("got %d outline nodes, want 550", len(gotNodes))
	}

	gotStats, err := vs.GetFileSemanticStats(paths)
	if err != nil {
		t.Fatalf("GetFileSemanticStats(>500) failed: %v", err)
	}
	if gotStats["dir/file-0.go"].Symbols != 1 {
		t.Fatalf("expected dir/file-0.go to have 1 symbol, got %+v", gotStats["dir/file-0.go"])
	}
}
