<script setup lang="ts">
import { ChevronDown, ChevronRight, FileCode2, Folder, FolderOpen } from '@lucide/vue';
import { computed } from 'vue';
import type { Chunk, FileTreeNode as FileTreeNodeType, OutlineNode } from '../types';
import ChunkTreeNode from './ChunkTreeNode.vue';
import OutlineTreeNode from './OutlineTreeNode.vue';

defineOptions({ name: 'FileTreeNode' });

const props = defineProps<{
  node: FileTreeNodeType;
  level: number;
  fetchOutline?: (node: FileTreeNodeType) => Promise<void>;
  isOutlineNodeExpanded?: (id: string) => boolean;
  toggleOutlineNode?: (id: string) => void;
  onNodeClick?: (filePath: string, node: OutlineNode) => void;
  onChunkClick?: (filePath: string, chunk: Chunk) => void;
  onFileClick?: (node: FileTreeNodeType) => void;
  selectedNodeId?: string;
  simpleMode?: boolean;
  chunksMode?: boolean;
}>();

const toggleNode = async () => {
  if (props.simpleMode && !props.node.isDirectory && props.onFileClick) {
    props.onFileClick(props.node);
    return;
  }

  props.node.expanded = !props.node.expanded;
  if (
    !props.node.isDirectory &&
    props.node.expanded &&
    props.node.outlineStatus !== 'ready' &&
    props.fetchOutline
  ) {
    await props.fetchOutline(props.node);
  }
};

const statusLabel = computed(() => {
  switch (props.node.outlineStatus) {
    case 'loading':
      return 'Loading...';
    case 'error':
      return props.node.outlineError || 'Error during loading';
    default:
      return '';
  }
});
</script>

<template>
  <div
    class="flex items-center gap-1.5 rounded-xs pr-2 py-0.5 text-xs transition-colors hover:bg-surface-elevated"
    :style="{ paddingLeft: `${level * 1.1 + 0.35}rem` }"
  >
    <button
      type="button"
      class="flex min-w-0 flex-1 items-center gap-1.5 py-0.5 text-left text-text-primary cursor-pointer"
      :aria-expanded="node.expanded"
      :aria-label="node.isDirectory ? 'Toggle folder' : 'Toggle file outline'"
      data-testid="file-tree-toggle"
      @click="toggleNode"
    >
      <component
        :is="node.expanded ? ChevronDown : ChevronRight"
        class="h-3.5 w-3.5 shrink-0 text-text-muted"
        aria-hidden="true"
      />
      <component
        :is="node.isDirectory ? (node.expanded ? FolderOpen : Folder) : FileCode2"
        :class="[
          'h-3.5 w-3.5 shrink-0',
          node.isDirectory ? 'text-warning-text' : 'text-accent-hover',
        ]"
        aria-hidden="true"
      />
      <span class="truncate">{{ node.name }}</span>
    </button>

    <span
      v-if="statusLabel"
      :class="[
        'shrink-0 text-[11px]',
        node.outlineStatus === 'error' ? 'text-danger-text' : 'text-text-muted',
      ]"
    >
      {{ statusLabel }}
    </span>
  </div>

  <div v-if="node.expanded">
    <FileTreeNode
      v-for="child in node.children"
      :key="child.path"
      :node="child"
      :level="level + 1"
      :fetch-outline="fetchOutline"
      :is-outline-node-expanded="isOutlineNodeExpanded"
      :toggle-outline-node="toggleOutlineNode"
      :on-node-click="onNodeClick"
      :on-chunk-click="onChunkClick"
      :on-file-click="onFileClick"
      :selected-node-id="selectedNodeId"
      :simple-mode="simpleMode"
      :chunks-mode="chunksMode"
    />

    <div v-if="!node.isDirectory && node.outlineStatus === 'ready' && chunksMode">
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
        :level="level + 1"
        :selected-node-id="selectedNodeId"
        @click="onChunkClick"
      />
    </div>

    <div v-if="!node.isDirectory && node.outlineStatus === 'ready' && !simpleMode && !chunksMode">
      <div
        v-if="!node.outlineNodes || node.outlineNodes.length === 0"
        class="py-1 pl-8 text-[11px] italic text-text-muted"
        data-testid="outline-empty"
      >
        No symbols available in this file.
      </div>
      <OutlineTreeNode
        v-for="outlineNode in node.outlineNodes || []"
        :key="outlineNode.id"
        :node="outlineNode"
        :file-path="node.path"
        :level="level + 1"
        :expanded="isOutlineNodeExpanded?.(outlineNode.id) ?? false"
        :is-expanded="isOutlineNodeExpanded"
        :selected-node-id="selectedNodeId"
        @toggle="toggleOutlineNode"
        @click="onNodeClick"
      />
    </div>
  </div>
</template>
