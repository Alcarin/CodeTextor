import { describe, expect, it } from 'vitest';
import {
  cleanModelDisplayName,
  getEmbeddingEngineMeta,
  isFastEmbedModel,
  resolveEmbeddingEngine,
} from './embeddingEngine';

describe('embeddingEngine helpers', () => {
  it('resolves llamacpp and gguf models to llamacpp engine', () => {
    expect(resolveEmbeddingEngine('llamacpp')).toBe('llamacpp');
    expect(resolveEmbeddingEngine('LLAMACPP')).toBe('llamacpp');
    expect(resolveEmbeddingEngine(undefined, 'gguf')).toBe('llamacpp');
  });

  it('resolves onnx, fastembed, and default models to onnx engine', () => {
    expect(resolveEmbeddingEngine('onnx')).toBe('onnx');
    expect(resolveEmbeddingEngine('fastembed')).toBe('onnx');
    expect(resolveEmbeddingEngine(undefined, 'fastembed')).toBe('onnx');
    expect(resolveEmbeddingEngine(undefined, undefined)).toBe('onnx');
  });

  it('returns engine metadata for each engine', () => {
    expect(getEmbeddingEngineMeta('llamacpp')).toEqual({
      key: 'llamacpp',
      label: 'llama.cpp',
      shortLabel: 'llama.cpp',
      badgeVariant: 'accent',
    });
    expect(getEmbeddingEngineMeta('fastembed')).toEqual({
      key: 'onnx',
      label: 'ONNX Runtime',
      shortLabel: 'ONNX',
      badgeVariant: 'info',
    });
  });

  it('detects fastembed preset models', () => {
    expect(isFastEmbedModel('fastembed')).toBe(true);
    expect(isFastEmbedModel(undefined, 'FastEmbed')).toBe(true);
    expect(isFastEmbedModel('onnx', 'onnx')).toBe(false);
    expect(isFastEmbedModel('llamacpp', 'gguf')).toBe(false);
  });

  it('strips leading engine prefixes from model display names', () => {
    expect(cleanModelDisplayName('FastEmbed · BGE Small')).toBe('BGE Small');
    expect(cleanModelDisplayName('llama.cpp - Nomic Embed')).toBe('Nomic Embed');
    expect(cleanModelDisplayName('BGE Small EN v1.5')).toBe('BGE Small EN v1.5');
    expect(cleanModelDisplayName(undefined, 'fallback-id')).toBe('fallback-id');
  });
});
