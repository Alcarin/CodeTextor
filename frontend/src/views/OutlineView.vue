<script setup lang="ts">
import { FolderTree } from '@lucide/vue';
import FileExplorerLayout from '../components/FileExplorerLayout.vue';
import FileTreeNode from '../components/FileTreeNode.vue';
import OutlineContentViewer from '../components/OutlineContentViewer.vue';
import OutlineTreeNode from '../components/OutlineTreeNode.vue';
import { UiEmptyState } from '../components/ui';
import { useOutlineView } from '../composables/useOutlineView';

const {
  currentProject,
  isLoadingTree,
  treeError,
  filterQuery,
  filteredFileTree,
  selectedFilePath,
  selectedFileVersion,
  selectedNode,
  selectedNodeId,
  toggleNode,
  isExpanded,
  handleNodeClick,
  handleFetchOutline,
} = useOutlineView();
</script>

<template>
  <FileExplorerLayout
    v-model:filter="filterQuery"
    title="File Outline"
    auto-save-id="codetextor-outline-split"
    :is-loading="isLoadingTree"
    :error="treeError"
    :is-empty="filteredFileTree.length === 0"
    :active-file-path="selectedFilePath"
    :active-item-id="selectedNodeId"
    empty-description="Index this project to browse its AST outline."
  >
    <template #empty-icon>
      <FolderTree class="h-4 w-4" aria-hidden="true" />
    </template>

    <template #tree>
      <FileTreeNode
        v-for="fileNode in filteredFileTree"
        :key="fileNode.path"
        :node="fileNode"
        :level="0"
        :selected-file-path="selectedFilePath"
        :on-expand-file="handleFetchOutline"
      >
        <template #file-children="{ node, level }">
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
            :level="level"
            :expanded="isExpanded(outlineNode.id)"
            :is-expanded="isExpanded"
            :selected-node-id="selectedNodeId"
            @toggle="toggleNode"
            @click="handleNodeClick"
          />
        </template>
      </FileTreeNode>
    </template>

    <template #content>
      <OutlineContentViewer
        v-if="currentProject"
        :project-id="currentProject.id"
        :file-path="selectedFilePath"
        :file-version="selectedFileVersion"
        :selected-node="selectedNode"
      />
      <UiEmptyState v-else title="Select a project" compact />
    </template>
  </FileExplorerLayout>
</template>
