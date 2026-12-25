package indexing

import (
	"CodeTextor/backend/pkg/models"
	"testing"
)

func TestResolveEffectiveChunkConfig_ModelsAndCustomConfigs(t *testing.T) {
	tests := []struct {
		name           string
		cfg            models.ProjectConfig
		wantMinLower   int
		wantMinUpper   int
		wantMaxLower   int
		wantMaxUpper   int
		mustStayUnder  int // hard ceiling (modelMaxSeq - special - prefix)
	}{
		{
			name: "legacy default 100/800 with E5 512 and passage prefix",
			cfg: models.ProjectConfig{
				ChunkSizeMin: 100,
				ChunkSizeMax: 800,
				EmbeddingModelInfo: &models.EmbeddingModelInfo{
					ID:                "intfloat/multilingual-e5-base",
					MaxSequenceLength: 512,
					PassagePrefix:     "passage: ",
				},
			},
			wantMinLower:  95,
			wantMinUpper:  115,
			wantMaxLower:  215,
			wantMaxUpper:  235,
			mustStayUnder: 256,
		},
		{
			name: "new default 60/240 with Nomic 512 and search_document prefix",
			cfg: models.ProjectConfig{
				ChunkSizeMin: 60,
				ChunkSizeMax: 240,
				EmbeddingModelInfo: &models.EmbeddingModelInfo{
					ID:                "nomic-ai/nomic-embed-text-v1.5",
					MaxSequenceLength: 512,
					PassagePrefix:     "search_document: ",
				},
			},
			wantMinLower:  95,
			wantMinUpper:  115,
			wantMaxLower:  210,
			wantMaxUpper:  232,
			mustStayUnder: 256,
		},
		{
			name: "custom short-context model (128 tokens) never truncates",
			cfg: models.ProjectConfig{
				ChunkSizeMin: 60,
				ChunkSizeMax: 240,
				EmbeddingModelInfo: &models.EmbeddingModelInfo{
					ID:                "custom/mini-128",
					MaxSequenceLength: 128,
					PassagePrefix:     "passage: ",
				},
			},
			wantMinLower:  40,
			wantMinUpper:  60,
			wantMaxLower:  95,
			wantMaxUpper:  115,
			mustStayUnder: 122,
		},
		{
			name: "custom 256-token model with long instruction prefix",
			cfg: models.ProjectConfig{
				ChunkSizeMin: 60,
				ChunkSizeMax: 240,
				EmbeddingModelInfo: &models.EmbeddingModelInfo{
					ID:                "custom/instruct-256",
					MaxSequenceLength: 256,
					PassagePrefix:     "Instruct: Represent this source code snippet for semantic code retrieval\nPassage: ",
				},
			},
			wantMinLower:  90,
			wantMinUpper:  115,
			wantMaxLower:  195,
			wantMaxUpper:  218,
			mustStayUnder: 235,
		},
		{
			name: "custom long-context model (2048) with default settings targets fast 256 bucket",
			cfg: models.ProjectConfig{
				ChunkSizeMin: 60,
				ChunkSizeMax: 240,
				EmbeddingModelInfo: &models.EmbeddingModelInfo{
					ID:                "custom/jina-code-2k",
					MaxSequenceLength: 2048,
				},
			},
			wantMinLower:  95,
			wantMinUpper:  115,
			wantMaxLower:  215,
			wantMaxUpper:  235,
			mustStayUnder: 256,
		},
		{
			name: "custom long-context model (2048) honors explicit custom ChunkSizeMax=600",
			cfg: models.ProjectConfig{
				ChunkSizeMin: 80,
				ChunkSizeMax: 600,
				EmbeddingModelInfo: &models.EmbeddingModelInfo{
					ID:                "custom/jina-code-2k",
					MaxSequenceLength: 2048,
				},
			},
			wantMinLower:  80,
			wantMinUpper:  80,
			wantMaxLower:  600,
			wantMaxUpper:  600,
			mustStayUnder: 2000,
		},
		{
			name: "explicit custom ChunkSizeMax=900 on 512-token model is clamped below 512",
			cfg: models.ProjectConfig{
				ChunkSizeMin: 100,
				ChunkSizeMax: 900,
				EmbeddingModelInfo: &models.EmbeddingModelInfo{
					ID:                "baai/bge-base-en-v1.5",
					MaxSequenceLength: 512,
				},
			},
			wantMinLower:  100,
			wantMinUpper:  100,
			wantMaxLower:  440,
			wantMaxUpper:  470,
			mustStayUnder: 508,
		},
		{
			name: "custom model with MaxSequenceLength=0 falls back safely to 512",
			cfg: models.ProjectConfig{
				ChunkSizeMin: 0,
				ChunkSizeMax: 0,
				EmbeddingModelInfo: &models.EmbeddingModelInfo{
					ID:                "custom/unknown-seq",
					MaxSequenceLength: 0,
				},
			},
			wantMinLower:  95,
			wantMinUpper:  115,
			wantMaxLower:  215,
			wantMaxUpper:  235,
			mustStayUnder: 256,
		},
		{
			name: "nil EmbeddingModelInfo falls back safely",
			cfg: models.ProjectConfig{
				ChunkSizeMin: 100,
				ChunkSizeMax: 800,
			},
			wantMinLower:  95,
			wantMinUpper:  115,
			wantMaxLower:  215,
			wantMaxUpper:  235,
			mustStayUnder: 256,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ResolveEffectiveChunkConfig(tt.cfg)

			if got.MinChunkSize < tt.wantMinLower || got.MinChunkSize > tt.wantMinUpper {
				t.Errorf("MinChunkSize=%d outside expected [%d, %d]", got.MinChunkSize, tt.wantMinLower, tt.wantMinUpper)
			}
			if got.MaxChunkSize < tt.wantMaxLower || got.MaxChunkSize > tt.wantMaxUpper {
				t.Errorf("MaxChunkSize=%d outside expected [%d, %d]", got.MaxChunkSize, tt.wantMaxLower, tt.wantMaxUpper)
			}
			if got.MaxChunkSize >= tt.mustStayUnder {
				t.Errorf("MaxChunkSize=%d must stay strictly under %d", got.MaxChunkSize, tt.mustStayUnder)
			}
			if got.MinChunkSize >= got.MaxChunkSize {
				t.Errorf("MinChunkSize=%d must be < MaxChunkSize=%d", got.MinChunkSize, got.MaxChunkSize)
			}
		})
	}
}

func TestFallbackTextChunkChars(t *testing.T) {
	if got := FallbackTextChunkChars(224); got != 672 {
		t.Errorf("expected 672 chars for 224 tokens, got %d", got)
	}
	if got := FallbackTextChunkChars(20); got != 128 {
		t.Errorf("expected floor of 128 chars, got %d", got)
	}
}
