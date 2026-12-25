package store

import (
	"CodeTextor/backend/pkg/models"
	"testing"
)

func TestConfigStorePersistsModelPrefixes(t *testing.T) {
	t.Setenv("CODETEXTOR_APP_DATA", t.TempDir())

	cs, err := NewConfigStore()
	if err != nil {
		t.Fatalf("NewConfigStore failed: %v", err)
	}
	defer cs.Close()

	custom := &models.EmbeddingModelInfo{
		ID:                "custom/my-e5-model",
		DisplayName:       "My Custom E5",
		Backend:           "onnx",
		Dimension:         768,
		SourceType:        "custom",
		MaxSequenceLength: 512,
		QueryPrefix:       "query: ",
		PassagePrefix:     "passage: ",
	}

	if err := cs.UpsertEmbeddingModel(custom); err != nil {
		t.Fatalf("UpsertEmbeddingModel failed: %v", err)
	}

	loaded, err := cs.GetEmbeddingModel(custom.ID)
	if err != nil {
		t.Fatalf("GetEmbeddingModel failed: %v", err)
	}
	if loaded.QueryPrefix != "query: " || loaded.PassagePrefix != "passage: " {
		t.Fatalf("unexpected prefixes: query=%q passage=%q", loaded.QueryPrefix, loaded.PassagePrefix)
	}
}
