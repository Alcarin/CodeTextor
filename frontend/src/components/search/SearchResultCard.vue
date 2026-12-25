<script setup lang="ts">
import { computed } from 'vue';
import type { Chunk } from '../../types';
import { UiBadge } from '../ui';

const props = defineProps<{
  chunk: Chunk;
  selected: boolean;
}>();

const emit = defineEmits<{
  select: [chunk: Chunk];
}>();

const similarityLabel = computed(() =>
  props.chunk.similarity ? `${(props.chunk.similarity * 100).toFixed(1)}%` : 'N/A'
);

const similarityVariant = computed<'success' | 'warning' | 'neutral'>(() => {
  const s = props.chunk.similarity ?? 0;
  if (s > 0.8) return 'success';
  if (s > 0.6) return 'warning';
  return 'neutral';
});
</script>

<template>
  <button
    type="button"
    :class="[
      'result-item flex w-full flex-col gap-1.5 rounded-md border p-3 text-left transition-colors cursor-pointer',
      selected
        ? 'border-accent-border bg-accent-subtle/60'
        : 'border-border-subtle bg-surface-panel hover:border-border-strong hover:bg-surface-elevated',
    ]"
    @click="emit('select', chunk)"
  >
    <div class="flex items-center justify-between gap-2">
      <span class="truncate text-sm font-semibold text-text-primary">
        {{ chunk.symbolName || 'unnamed' }}
      </span>
      <UiBadge :variant="similarityVariant" size="sm">{{ similarityLabel }}</UiBadge>
    </div>

    <div class="flex flex-wrap items-center gap-2 text-xs text-text-secondary">
      <UiBadge v-if="chunk.symbolKind" variant="neutral" size="sm">
        {{ chunk.symbolKind }}
      </UiBadge>
      <span class="truncate font-mono text-[11px] text-text-muted">
        {{ chunk.filePath }}:{{ chunk.lineStart }}
      </span>
    </div>
  </button>
</template>
