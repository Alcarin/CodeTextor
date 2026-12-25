<script setup lang="ts">
import { Blocks, Check, Copy } from '@lucide/vue';
import { useClipboard } from '@vueuse/core';
import { computed } from 'vue';
import { toast } from 'vue-sonner';
import type { Chunk } from '../types';
import { UiBadge, UiButton, UiEmptyState } from './ui';

const props = defineProps<{
  projectId: string;
  filePath: string;
  selectedChunk?: Chunk | null;
}>();

const { copy, copied } = useClipboard({ copiedDuring: 1500 });

const chunkLineCount = computed(() =>
  props.selectedChunk ? props.selectedChunk.lineEnd - props.selectedChunk.lineStart + 1 : null
);

const formatTokenCount = (count?: number): string => {
  if (!count) return '';
  return count < 1000 ? `${count}t` : `${(count / 1000).toFixed(1)}kt`;
};

const chunkContentLines = computed(() => {
  if (!props.selectedChunk?.content) return [];
  return props.selectedChunk.content.split('\n').map((content, index) => ({
    lineNumber: index + 1,
    content,
  }));
});

const handleCopy = async () => {
  if (!props.selectedChunk?.content) return;
  await copy(props.selectedChunk.content);
  toast.success('Chunk copied to clipboard');
};
</script>

<template>
  <div class="flex h-full flex-col overflow-hidden">
    <UiEmptyState
      v-if="!selectedChunk"
      title="Select a chunk to view details"
      description="Expand a file on the left and click a chunk to inspect its embedded text."
      class="h-full"
    >
      <template #icon>
        <Blocks class="h-5 w-5" aria-hidden="true" />
      </template>
    </UiEmptyState>

    <template v-else>
      <header class="flex flex-wrap items-center justify-between gap-3 border-b border-border-subtle bg-surface-sidebar/60 px-4 py-3">
        <div class="min-w-0">
          <div class="truncate font-mono text-xs text-text-secondary">{{ filePath }}</div>
          <div class="truncate text-sm font-semibold text-text-primary">
            {{ selectedChunk.symbolName || 'Selected chunk' }}
          </div>
        </div>

        <div class="flex flex-wrap items-center gap-1.5">
          <UiBadge v-if="selectedChunk.language" variant="info" size="sm">
            {{ selectedChunk.language }}
          </UiBadge>
          <UiBadge variant="neutral" size="sm">
            L{{ selectedChunk.lineStart }}–{{ selectedChunk.lineEnd }}
          </UiBadge>
          <UiBadge v-if="chunkLineCount" variant="neutral" size="sm">
            {{ chunkLineCount }} lines
          </UiBadge>
          <UiBadge v-if="selectedChunk.tokenCount" variant="accent" size="sm">
            {{ formatTokenCount(selectedChunk.tokenCount) }}
          </UiBadge>
          <UiButton variant="secondary" size="xs" @click="handleCopy">
            <Check v-if="copied" class="h-3.5 w-3.5 text-success-text" aria-hidden="true" />
            <Copy v-else class="h-3.5 w-3.5" aria-hidden="true" />
            <span>{{ copied ? 'Copied' : 'Copy' }}</span>
          </UiButton>
        </div>
      </header>

      <div class="border-b border-border-subtle bg-surface-panel px-4 py-1.5 text-[11px] font-medium uppercase tracking-wider text-text-muted">
        Chunk content (text sent to embedder)
      </div>

      <div class="flex-1 overflow-auto bg-surface-input p-3">
        <pre class="m-0 font-mono text-xs leading-5"><code><div
          v-for="line in chunkContentLines"
          :key="line.lineNumber"
          class="flex px-2"
        ><span class="mr-4 inline-block w-10 shrink-0 select-none text-right text-text-muted">{{ line.lineNumber }}</span><span class="whitespace-pre text-text-primary">{{ line.content }}</span></div></code></pre>
      </div>
    </template>
  </div>
</template>
