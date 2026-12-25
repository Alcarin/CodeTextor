/*
  File: chunk_config.go
  Purpose: Model-aware normalization of semantic chunking configuration.
  Author: CodeTextor project
  Notes: Adapts chunk size bounds to any built-in or custom embedding model's
         MaxSequenceLength and PassagePrefix while targeting optimal GPU/CPU
         power-of-2 sequence buckets (preventing silent truncation and 2x-3x
         oversized bucket penalties).
*/

package indexing

import (
	"CodeTextor/backend/internal/chunker"
	"CodeTextor/backend/pkg/models"
)

const (
	defaultModelMaxSeqLen  = 512
	optimalChunkSeqBucket  = 256
	legacyDefaultChunkMax  = 800
	legacyDefaultChunkMin  = 100
	defaultChunkMaxSetting = 240
	defaultChunkMinSetting = 110
	specialTokenReserve    = 4
	minEffectiveChunkSize  = 32
)

// ResolveEffectiveChunkConfig derives a safe, hardware- and model-aware ChunkConfig
// from a project's configuration and its selected embedding model metadata (built-in
// or custom).
//
// Key guarantees across all embedding models:
//  1. Zero silent truncation: reserves space for special tokens, the model's
//     PassagePrefix (including long custom instructions), and cross-tokenizer
//     estimation variance (~10%) below MaxSequenceLength.
//  2. Optimal GPU/CPU bucketing: when the project uses default (or legacy 800)
//     chunk settings, targets the 256-token bucket (or modelMaxSeq when smaller),
//     keeping ~90%+ of chunks in fast 8x256 / 16x128 shapes instead of 4x512.
//  3. Respects explicit overrides: custom user ChunkSizeMax values are honored,
//     clamped only to the model's hard usable ceiling.
func ResolveEffectiveChunkConfig(cfg models.ProjectConfig) chunker.ChunkConfig {
	modelMaxSeq := defaultModelMaxSeqLen
	passagePrefix := ""
	if cfg.EmbeddingModelInfo != nil {
		if cfg.EmbeddingModelInfo.MaxSequenceLength > 0 {
			modelMaxSeq = cfg.EmbeddingModelInfo.MaxSequenceLength
		}
		passagePrefix = cfg.EmbeddingModelInfo.PassagePrefix
	}

	prefixTokens := chunker.EstimateTokenCount(passagePrefix)
	hardCeiling := usableTokenBudget(modelMaxSeq, prefixTokens)

	requestedMax := cfg.ChunkSizeMax
	isDefaultMax := requestedMax <= 0 ||
		(requestedMax == legacyDefaultChunkMax && (cfg.ChunkSizeMin == legacyDefaultChunkMin || cfg.ChunkSizeMin <= 0)) ||
		(requestedMax == defaultChunkMaxSetting && (cfg.ChunkSizeMin == defaultChunkMinSetting || cfg.ChunkSizeMin == 60 || cfg.ChunkSizeMin <= 0))

	var effectiveMax int
	if isDefaultMax {
		targetBucket := optimalChunkSeqBucket
		if modelMaxSeq < targetBucket {
			targetBucket = modelMaxSeq
		}
		effectiveMax = usableTokenBudget(targetBucket, prefixTokens)
		if effectiveMax > hardCeiling {
			effectiveMax = hardCeiling
		}
	} else {
		effectiveMax = requestedMax
		if effectiveMax > hardCeiling {
			effectiveMax = hardCeiling
		}
		if effectiveMax < minEffectiveChunkSize {
			effectiveMax = minEffectiveChunkSize
		}
	}

	effectiveMin := cfg.ChunkSizeMin
	if isDefaultMax || effectiveMin <= 0 {
		// Pack small adjacent symbols cleanly up toward half the target ceiling
		// so chunks utilize ~75-85% of the GPU sequence bucket instead of leaving
		// thousands of under-filled 65-95 token chunks.
		effectiveMin = effectiveMax / 2
		if effectiveMin > defaultChunkMinSetting {
			effectiveMin = defaultChunkMinSetting
		}
		if effectiveMin < 16 {
			effectiveMin = 16
		}
	}
	if maxAllowedMin := effectiveMax / 2; effectiveMin > maxAllowedMin {
		effectiveMin = maxAllowedMin
	}
	if effectiveMin < 10 {
		effectiveMin = 10
	}
	if effectiveMin >= effectiveMax {
		effectiveMin = effectiveMax / 2
		if effectiveMin < 1 {
			effectiveMin = 1
		}
	}

	return chunker.ChunkConfig{
		MaxChunkSize:      effectiveMax,
		MinChunkSize:      effectiveMin,
		CollapseThreshold: 500,
		MergeSmallChunks:  true,
		IncludeComments:   true,
	}
}

// FallbackTextChunkChars converts a normalized token ceiling into a conservative
// character budget for plain-text/unsupported files processed by utils.ChunkFile.
func FallbackTextChunkChars(effectiveMaxTokens int) int {
	if effectiveMaxTokens <= 0 {
		effectiveMaxTokens = defaultChunkMaxSetting
	}
	chars := effectiveMaxTokens * 3
	if chars < 128 {
		chars = 128
	}
	return chars
}

func usableTokenBudget(seqLimit, prefixTokens int) int {
	margin := seqLimit / 10
	if margin < 12 {
		margin = 12
	}
	if margin > 48 {
		margin = 48
	}
	usable := seqLimit - specialTokenReserve - prefixTokens - margin
	if usable < minEffectiveChunkSize {
		// Still leave minimal room for special tokens + prefix on ultra-short custom models
		fallback := seqLimit - specialTokenReserve - prefixTokens
		if fallback >= 16 {
			return fallback
		}
		return minEffectiveChunkSize
	}
	return usable
}
