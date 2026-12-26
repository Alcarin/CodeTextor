<script setup lang="ts">
import { Blocks, FileCode2 } from '@lucide/vue';
import { computed, ref, watch } from 'vue';
import { backend } from '../api/backend';
import { useNavigation } from '../composables/useNavigation';
import type { OutlineNode } from '../types';
import CodeViewer from './CodeViewer.vue';
import { UiAlert, UiBadge, UiButton, UiEmptyState, UiSpinner } from './ui';

const props = defineProps<{
  projectId: string;
  filePath: string;
  selectedNode?: OutlineNode | null;
  fileVersion?: number;
}>();

const { openFileInChunks } = useNavigation();

const fileContent = ref('');
const isLoading = ref(false);
const error = ref('');

const highlightRange = computed(() =>
  props.selectedNode
    ? { start: props.selectedNode.startLine, end: props.selectedNode.endLine }
    : null
);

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
        <div class="flex flex-wrap items-center gap-2">
          <template v-if="selectedNode">
            <UiBadge variant="accent" size="sm">{{ selectedNode.name }}</UiBadge>
            <UiBadge variant="neutral" size="sm">
              Lines {{ selectedNode.startLine }}–{{ selectedNode.endLine }}
            </UiBadge>
          </template>
          <UiButton
            variant="secondary"
            size="xs"
            :title="`Open ${filePath} in Chunks`"
            data-testid="open-in-chunks-btn"
            @click="
              openFileInChunks(
                filePath,
                selectedNode
                  ? { line: selectedNode.startLine, symbolName: selectedNode.name }
                  : undefined
              )
            "
          >
            <Blocks class="h-3.5 w-3.5" aria-hidden="true" />
            <span>Chunks</span>
          </UiButton>
        </div>
      </header>

      <CodeViewer
        :content="fileContent"
        :file-path="filePath"
        :highlight-range="highlightRange"
      />
    </template>
  </div>
</template>
