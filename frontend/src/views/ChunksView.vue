<script setup lang="ts">
import { Blocks } from '@lucide/vue';
import ChunkContentViewer from '../components/ChunkContentViewer.vue';
import ChunkTreeNode from '../components/ChunkTreeNode.vue';
import FileExplorerLayout from '../components/FileExplorerLayout.vue';
import FileTreeNode from '../components/FileTreeNode.vue';
import { UiEmptyState } from '../components/ui';
import { useChunksView } from '../composables/useChunksView';

const {
  currentProject,
  isLoadingTree,
  treeError,
  filterQuery,
  filteredFileTree,
  selectedFilePath,
  selectedChunk,
  selectedChunkId,
  handleChunkClick,
  handleFetchChunks,
} = useChunksView();
</script>

<template>
  <FileExplorerLayout
    v-model:filter="filterQuery"
    title="Semantic Chunks"
    auto-save-id="codetextor-chunks-split"
    :is-loading="isLoadingTree"
    :error="treeError"
    :is-empty="filteredFileTree.length === 0"
    :active-file-path="selectedFilePath"
    empty-description="Index this project to inspect extracted chunks."
  >
    <template #empty-icon>
      <Blocks class="h-4 w-4" aria-hidden="true" />
    </template>

    <template #tree>
      <FileTreeNode
        v-for="fileNode in filteredFileTree"
        :key="fileNode.path"
        :node="fileNode"
        :level="0"
        :selected-file-path="selectedFilePath"
        :on-expand-file="handleFetchChunks"
      >
        <template #file-children="{ node, level }">
          <div
            v-if="!node.chunks || node.chunks.length === 0"
            class="py-1 pl-8 text-[11px] italic text-text-muted"
            data-testid="chunks-empty"
          >
            No chunks available for this file.
          </div>
          <ChunkTreeNode
            v-for="chunk in node.chunks || []"
            :key="chunk.id"
            :chunk="chunk"
            :file-path="node.path"
            :level="level"
            :selected-node-id="selectedChunkId"
            @click="handleChunkClick"
          />
        </template>
      </FileTreeNode>
    </template>

    <template #content>
      <ChunkContentViewer
        v-if="currentProject"
        :project-id="currentProject.id"
        :file-path="selectedFilePath"
        :selected-chunk="selectedChunk"
      />
      <UiEmptyState v-else title="Select a project" compact />
    </template>
  </FileExplorerLayout>
</template>
