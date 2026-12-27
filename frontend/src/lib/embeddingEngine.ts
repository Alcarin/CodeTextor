export type EmbeddingEngineKey = 'llamacpp' | 'onnx';

export interface EmbeddingEngineMeta {
  key: EmbeddingEngineKey;
  label: string;
  shortLabel: string;
  badgeVariant: 'accent' | 'info';
}

const ENGINE_META: Record<EmbeddingEngineKey, EmbeddingEngineMeta> = {
  llamacpp: {
    key: 'llamacpp',
    label: 'llama.cpp',
    shortLabel: 'llama.cpp',
    badgeVariant: 'accent',
  },
  onnx: {
    key: 'onnx',
    label: 'ONNX Runtime',
    shortLabel: 'ONNX',
    badgeVariant: 'info',
  },
};

export function resolveEmbeddingEngine(
  backend?: string,
  sourceType?: string
): EmbeddingEngineKey {
  const b = (backend || '').toLowerCase();
  const s = (sourceType || '').toLowerCase();
  if (b === 'llamacpp' || s === 'gguf') return 'llamacpp';
  return 'onnx';
}

export function getEmbeddingEngineMeta(
  backend?: string,
  sourceType?: string
): EmbeddingEngineMeta {
  return ENGINE_META[resolveEmbeddingEngine(backend, sourceType)];
}

export function isFastEmbedModel(
  backend?: string,
  sourceType?: string
): boolean {
  return (
    (backend || '').toLowerCase() === 'fastembed' ||
    (sourceType || '').toLowerCase() === 'fastembed'
  );
}

export function cleanModelDisplayName(
  displayName?: string,
  fallback?: string
): string {
  const raw = displayName || fallback || '';
  return raw
    .replace(/^llama\.cpp\s*[-–·]\s*/i, '')
    .replace(/^FastEmbed\s*[-–·]\s*/i, '');
}
