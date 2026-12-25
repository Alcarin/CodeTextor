<script setup lang="ts">
import { FolderTree } from '@lucide/vue';
import FileTreeNode from '../components/FileTreeNode.vue';
import OutlineContentViewer from '../components/OutlineContentViewer.vue';
import { UiAlert, UiEmptyState, UiSpinner, UiSplitPane } from '../components/ui';
import { useOutlineView } from '../composables/useOutlineView';

const {
  currentProject,
  isLoadingTree,
  treeError,
  fileTree,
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
  <div class="h-full w-full overflow-hidden">
    <UiSplitPane auto-save-id="codetextor-outline-split" :default-left-size="28" :min-left-size="16">
      <template #left>
        <div class="flex h-full flex-col bg-surface-sidebar">
          <div class="border-b border-border-subtle px-3.5 py-2.5">
            <h2 class="text-xs font-semibold uppercase tracking-wider text-text-muted">
              File Outline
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
              description="Index this project to browse its AST outline."
              compact
            >
              <template #icon>
                <FolderTree class="h-4 w-4" aria-hidden="true" />
              </template>
            </UiEmptyState>

            <div v-else class="space-y-0.5">
              <FileTreeNode
                v-for="node in fileTree"
                :key="node.path"
                :node="node"
                :level="0"
                :fetch-outline="handleFetchOutline"
                :is-outline-node-expanded="isExpanded"
                :toggle-outline-node="toggleNode"
                :on-node-click="handleNodeClick"
                :selected-node-id="selectedNodeId"
              />
            </div>
          </div>
        </div>
      </template>

      <template #right>
        <div class="h-full overflow-hidden bg-surface-panel">
          <OutlineContentViewer
            v-if="currentProject"
            :project-id="currentProject.id"
            :file-path="selectedFilePath"
            :file-version="selectedFileVersion"
            :selected-node="selectedNode"
          />
          <UiEmptyState v-else title="Select a project" compact />
        </div>
      </template>
    </UiSplitPane>
  </div>
</template>
