<script setup lang="ts">
import { Blocks, Check, Copy, FolderTree } from '@lucide/vue';
import { useClipboard } from '@vueuse/core';
import { computed } from 'vue';
import { toast } from 'vue-sonner';
import { useNavigation } from '../composables/useNavigation';
import { formatTokenCount } from '../lib/formatters';
import type { Chunk } from '../types';
import CodeViewer from './CodeViewer.vue';
import { UiBadge, UiButton, UiEmptyState } from './ui';

const props = defineProps<{
  projectId: string;
  filePath: string;
  selectedChunk?: Chunk | null;
}>();

const { openFileInOutline } = useNavigation();
const { copy, copied } = useClipboard({ copiedDuring: 1500 });

const chunkLineCount = computed(() =>
  props.selectedChunk ? props.selectedChunk.lineEnd - props.selectedChunk.lineStart + 1 : null
);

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
          <UiButton
            v-if="filePath"
            variant="secondary"
            size="xs"
            :title="`Open ${filePath} in Outline`"
            data-testid="open-in-outline-btn"
            @click="
              openFileInOutline(filePath, {
                line: selectedChunk.lineStart,
                symbolName: selectedChunk.symbolName,
              })
            "
          >
            <FolderTree class="h-3.5 w-3.5" aria-hidden="true" />
            <span>Outline</span>
          </UiButton>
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

      <CodeViewer
        :content="selectedChunk.content"
        :start-line="selectedChunk.lineStart || 1"
        :language="selectedChunk.language"
        :file-path="filePath"
      />
    </template>
  </div>
</template>
