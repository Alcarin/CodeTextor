<script setup lang="ts">
import { FileCode2 } from '@lucide/vue';
import { computed, nextTick, ref, watch } from 'vue';
import { backend } from '../api/backend';
import type { OutlineNode } from '../types';
import { UiAlert, UiBadge, UiEmptyState, UiSpinner } from './ui';

const props = defineProps<{
  projectId: string;
  filePath: string;
  selectedNode?: OutlineNode | null;
  fileVersion?: number;
}>();

const fileContent = ref('');
const isLoading = ref(false);
const error = ref('');
const highlightedLines = ref<{ start: number; end: number } | null>(null);
const codeContainerRef = ref<HTMLElement | null>(null);

const loadFileContent = async () => {
  if (!props.projectId || !props.filePath) {
    fileContent.value = '';
    return;
  }
  isLoading.value = true;
  error.value = '';
  try {
    fileContent.value = await backend.readFileContent(props.projectId, props.filePath);
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Error loading file';
    fileContent.value = '';
  } finally {
    isLoading.value = false;
  }
};

watch(() => props.filePath, loadFileContent, { immediate: true });

watch(
  () => props.fileVersion,
  (next, prev) => {
    if (next !== undefined && next !== prev) loadFileContent();
  }
);

watch(
  () => props.selectedNode,
  (node) => {
    highlightedLines.value = node ? { start: node.startLine, end: node.endLine } : null;
    if (node) {
      nextTick(() => {
        const el = codeContainerRef.value?.querySelector('.line-highlighted');
        if (el instanceof HTMLElement) el.scrollIntoView({ block: 'center' });
      });
    }
  }
);

const displayLines = computed(() => {
  if (!fileContent.value) return [];
  return fileContent.value.split('\n').map((content, index) => {
    const lineNumber = index + 1;
    const isHighlighted = highlightedLines.value
      ? lineNumber >= highlightedLines.value.start && lineNumber <= highlightedLines.value.end
      : false;
    return { lineNumber, content, isHighlighted };
  });
});
</script>

<template>
  <div class="flex h-full flex-col overflow-hidden">
    <UiEmptyState
      v-if="!filePath"
      title="Select a file from the outline"
      description="Expand a file on the left and click any symbol to inspect its source."
      class="h-full"
    >
      <template #icon>
        <FileCode2 class="h-5 w-5" aria-hidden="true" />
      </template>
    </UiEmptyState>

    <div v-else-if="isLoading" class="flex h-full items-center justify-center gap-2 text-xs text-text-secondary">
      <UiSpinner size="sm" label="Loading file" />
      <span>Loading file…</span>
    </div>

    <div v-else-if="error" class="p-4">
      <UiAlert variant="danger" title="Unable to load file">{{ error }}</UiAlert>
    </div>

    <template v-else>
      <header class="flex flex-wrap items-center justify-between gap-2 border-b border-border-subtle bg-surface-sidebar/60 px-4 py-2.5">
        <span class="truncate font-mono text-xs text-text-primary">{{ filePath }}</span>
        <div v-if="selectedNode" class="flex items-center gap-2">
          <UiBadge variant="accent" size="sm">{{ selectedNode.name }}</UiBadge>
          <UiBadge variant="neutral" size="sm">
            Lines {{ selectedNode.startLine }}–{{ selectedNode.endLine }}
          </UiBadge>
        </div>
      </header>

      <div ref="codeContainerRef" class="flex-1 overflow-auto bg-surface-input p-3">
        <pre class="m-0 font-mono text-xs leading-5"><code><div
          v-for="line in displayLines"
          :key="line.lineNumber"
          :class="[
            'flex px-2',
            line.isHighlighted && 'line-highlighted border-l-2 border-accent bg-accent-subtle',
          ]"
        ><span class="mr-4 inline-block w-10 shrink-0 select-none text-right text-text-muted">{{ line.lineNumber }}</span><span class="whitespace-pre text-text-primary">{{ line.content }}</span></div></code></pre>
      </div>
    </template>
  </div>
</template>
