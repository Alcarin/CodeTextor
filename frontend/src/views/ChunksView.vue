<script setup lang="ts">
import { Blocks } from '@lucide/vue';
import { onMounted, onUnmounted, ref, watch } from 'vue';
import { EventsOn } from '../../wailsjs/runtime/runtime';
import { backend } from '../api/backend';
import ChunkContentViewer from '../components/ChunkContentViewer.vue';
import FileTreeNode from '../components/FileTreeNode.vue';
import { UiAlert, UiEmptyState, UiSpinner, UiSplitPane } from '../components/ui';
import { useCurrentProject } from '../composables/useCurrentProject';
import { findFileNode, useFileTreeExplorer } from '../composables/useFileTreeExplorer';
import { FILE_INDEXED_EVENT } from '../constants/events';
import type { Chunk, FileTreeNode as FileTreeNodeType } from '../types';

const { currentProject } = useCurrentProject();
const {
  isLoadingTree,
  treeError,
  fileTree,
  toggleNode,
  isExpanded,
  resetTree,
  refreshFileTree,
} = useFileTreeExplorer(currentProject);

const selectedFilePath = ref('');
const selectedChunk = ref<Chunk | null>(null);
const selectedChunkId = ref('');
let unsubscribeFileIndexed: (() => void) | null = null;

const handleChunkClick = (filePath: string, chunk: Chunk) => {
  selectedFilePath.value = filePath;
  selectedChunk.value = chunk;
  selectedChunkId.value = chunk.id;
};

const handleFetchChunks = async (node: FileTreeNodeType) => {
  if (!currentProject.value) {
    node.outlineStatus = 'error';
    node.outlineError = 'Select a project before loading chunks';
    return;
  }
  if (node.outlineStatus === 'ready') return;

  node.outlineStatus = 'loading';
  node.outlineError = '';
  try {
    node.chunks = await backend.getFileChunks(currentProject.value.id, node.path);
    node.outlineStatus = 'ready';
  } catch (error) {
    node.outlineStatus = 'error';
    node.outlineError = error instanceof Error ? error.message : 'Failed to load chunks';
  }
};

const refreshChunksForFile = async (filePath: string) => {
  if (!currentProject.value) return;
  const node = findFileNode(fileTree.value, filePath);
  if (!node || node.outlineStatus !== 'ready') return;

  try {
    const prev = selectedFilePath.value === filePath ? selectedChunk.value : null;
    const chunks = await backend.getFileChunks(currentProject.value.id, node.path);
    node.chunks = chunks;
    if (selectedFilePath.value === filePath) {
      const next =
        (prev &&
          (chunks.find((c) => c.id === prev.id) ??
            chunks.find((c) => c.lineStart === prev.lineStart))) ??
        chunks[0] ??
        null;
      selectedChunk.value = next;
      selectedChunkId.value = next?.id ?? '';
    }
  } catch (error) {
    console.error(`Failed to refresh chunks for ${filePath}:`, error);
  }
};

watch(
  () => currentProject.value?.id,
  async (projectId) => {
    resetTree();
    selectedFilePath.value = '';
    selectedChunk.value = null;
    selectedChunkId.value = '';
    if (projectId) await refreshFileTree();
  },
  { immediate: true }
);

onMounted(() => {
  unsubscribeFileIndexed = EventsOn(FILE_INDEXED_EVENT, (payload: any) => {
    if (!currentProject.value || payload?.projectId !== currentProject.value.id) return;
    if (typeof payload?.filePath === 'string') refreshChunksForFile(payload.filePath);
  });
});

onUnmounted(() => {
  unsubscribeFileIndexed?.();
});
</script>

<template>
  <div class="h-full w-full overflow-hidden">
    <UiSplitPane auto-save-id="codetextor-chunks-split" :default-left-size="28" :min-left-size="16">
      <template #left>
        <div class="flex h-full flex-col bg-surface-sidebar">
          <div class="border-b border-border-subtle px-3.5 py-2.5">
            <h2 class="text-xs font-semibold uppercase tracking-wider text-text-muted">
              Semantic Chunks
            </h2>
          </div>

          <div class="flex-1 overflow-y-auto p-2">
            <div v-if="isLoadingTree" class="flex items-center gap-2 p-3 text-xs text-text-secondary">
              <UiSpinner size="xs" label="Loading file tree" />
              <span>Loading file tree…</span>
            </div>

            <UiAlert v-else-if="treeError" variant="danger">{{ treeError }}</UiAlert>

            <UiEmptyState
              v-else-if="fileTree.length === 0"
              title="No files found"
              description="Index this project to inspect extracted chunks."
              compact
            >
              <template #icon>
                <Blocks class="h-4 w-4" aria-hidden="true" />
              </template>
            </UiEmptyState>

            <div v-else class="space-y-0.5">
              <FileTreeNode
                v-for="node in fileTree"
                :key="node.path"
                :node="node"
                :level="0"
                :fetch-outline="handleFetchChunks"
                :is-outline-node-expanded="isExpanded"
                :toggle-outline-node="toggleNode"
                :on-chunk-click="handleChunkClick"
                :selected-node-id="selectedChunkId"
                :chunks-mode="true"
              />
            </div>
          </div>
        </div>
      </template>

      <template #right>
        <div class="h-full overflow-hidden bg-surface-panel">
          <ChunkContentViewer
            v-if="currentProject"
            :project-id="currentProject.id"
            :file-path="selectedFilePath"
            :selected-chunk="selectedChunk"
          />
          <UiEmptyState v-else title="Select a project" compact />
        </div>
      </template>
    </UiSplitPane>
  </div>
</template>
