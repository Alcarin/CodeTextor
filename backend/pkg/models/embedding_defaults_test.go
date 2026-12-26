package models

import (
	"strings"
	"testing"
)

func TestDefaultEmbeddingModelsCatalogIntegrity(t *testing.T) {
	catalog := DefaultEmbeddingModels()
	if len(catalog) == 0 {
		t.Fatal("expected non-empty default embedding catalog")
	}

	seen := make(map[string]struct{}, len(catalog))
	llamaCount := 0

	for _, m := range catalog {
		if m == nil {
			t.Fatal("catalog contains nil model entry")
		}
		if strings.TrimSpace(m.ID) == "" {
			t.Fatalf("model with empty ID: %+v", m)
		}
		if _, dup := seen[m.ID]; dup {
			t.Fatalf("duplicate model ID in catalog: %s", m.ID)
		}
		seen[m.ID] = struct{}{}

		if m.Dimension <= 0 {
			t.Fatalf("model %s has invalid dimension %d", m.ID, m.Dimension)
		}
		if m.DiskSizeBytes <= 0 {
			t.Fatalf("model %s has invalid DiskSizeBytes %d", m.ID, m.DiskSizeBytes)
		}

		if m.Backend == "llamacpp" {
			llamaCount++
			if m.SourceType != "gguf" {
				t.Errorf("llamacpp model %s expected sourceType=gguf, got %q", m.ID, m.SourceType)
			}
			if !strings.HasPrefix(m.SourceURI, "https://huggingface.co/") {
				t.Errorf("llamacpp model %s has unexpected SourceURI %q", m.ID, m.SourceURI)
			}
			if !strings.HasSuffix(strings.ToLower(m.PreferredFilename), ".gguf") {
				t.Errorf("llamacpp model %s PreferredFilename should end with .gguf, got %q", m.ID, m.PreferredFilename)
			}
			switch strings.ToLower(m.PoolingType) {
			case "mean", "cls", "last":
			default:
				t.Errorf("llamacpp model %s has unsupported PoolingType %q", m.ID, m.PoolingType)
			}
			if m.MaxSequenceLength <= 0 {
				t.Errorf("llamacpp model %s has invalid MaxSequenceLength %d", m.ID, m.MaxSequenceLength)
			}
		}
	}

	if llamaCount < 10 {
		t.Fatalf("expected at least 10 llamacpp models for variety, got %d", llamaCount)
	}
}
