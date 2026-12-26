<script setup lang="ts">
import { Blocks } from '@lucide/vue';
import { computed } from 'vue';
import { formatTokenCount } from '../lib/formatters';
import type { Chunk } from '../types';

defineOptions({ name: 'ChunkTreeNode' });

const props = defineProps<{
  chunk: Chunk;
  filePath: string;
  level: number;
  selectedNodeId?: string;
}>();

const emit = defineEmits<{
  click: [filePath: string, chunk: Chunk];
}>();

const isSelected = computed(() => props.selectedNodeId === props.chunk.id);
</script>

<template>
  <div
    :class="[
      'flex cursor-pointer items-center justify-between gap-2 rounded-xs pr-2 py-1 text-xs transition-colors',
      isSelected
        ? 'bg-accent-subtle text-text-primary'
        : 'text-text-secondary hover:bg-surface-elevated hover:text-text-primary',
    ]"
    :style="{ paddingLeft: `${level * 1.1 + 0.35}rem` }"
    @click="emit('click', filePath, chunk)"
  >
    <div class="flex min-w-0 flex-1 items-center gap-1.5">
      <Blocks class="h-3.5 w-3.5 shrink-0 text-accent-hover" aria-hidden="true" />
      <span class="truncate font-medium text-text-primary">
        {{ chunk.symbolName || 'unnamed' }}
      </span>
    </div>

    <div class="flex shrink-0 items-center gap-2 font-mono text-[11px] text-text-muted">
      <span v-if="chunk.symbolKind">{{ chunk.symbolKind }}</span>
      <span v-if="chunk.tokenCount" class="text-info-text">
        {{ formatTokenCount(chunk.tokenCount) }}
      </span>
      <span>L{{ chunk.lineStart }}-{{ chunk.lineEnd }}</span>
    </div>
  </div>
</template>
