<script setup lang="ts">
import { ChevronDown, ChevronRight, FileCode2, Folder, FolderOpen } from '@lucide/vue';
import { computed } from 'vue';
import type { FileTreeNode as FileTreeNodeType } from '../types';

defineOptions({ name: 'FileTreeNode' });

const props = defineProps<{
  node: FileTreeNodeType;
  level: number;
  selectedFilePath?: string;
  onExpandFile?: (node: FileTreeNodeType) => Promise<void>;
}>();

defineSlots<{
  'file-children'(props: { node: FileTreeNodeType; level: number }): any;
}>();

const isActiveFile = computed(
  () => !props.node.isDirectory && Boolean(props.selectedFilePath) && props.selectedFilePath === props.node.path
);

const toggleNode = async () => {
  props.node.expanded = !props.node.expanded;
  if (
    !props.node.isDirectory &&
    props.node.expanded &&
    props.node.outlineStatus !== 'ready' &&
    props.onExpandFile
  ) {
    await props.onExpandFile(props.node);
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
    :data-file-path="!node.isDirectory ? node.path : undefined"
    :class="[
      'flex items-center gap-1.5 rounded-xs pr-2 py-0.5 text-xs transition-colors',
      isActiveFile
        ? 'bg-accent-subtle text-text-primary'
        : 'hover:bg-surface-elevated',
    ]"
    :style="{ paddingLeft: `${level * 1.1 + 0.35}rem` }"
  >
    <button
      type="button"
      class="flex min-w-0 flex-1 items-center gap-1.5 py-0.5 text-left text-text-primary cursor-pointer"
      :aria-expanded="node.expanded"
      :aria-current="isActiveFile ? 'true' : undefined"
      :aria-label="node.isDirectory ? `Toggle folder ${node.name}` : `Toggle file ${node.name}`"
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
      <span :class="['truncate', isActiveFile && 'font-medium']">{{ node.name }}</span>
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
      :selected-file-path="selectedFilePath"
      :on-expand-file="onExpandFile"
    >
      <template #file-children="slotProps">
        <slot name="file-children" v-bind="slotProps" />
      </template>
    </FileTreeNode>

    <slot
      v-if="!node.isDirectory && node.outlineStatus === 'ready'"
      name="file-children"
      :node="node"
      :level="level + 1"
    />
  </div>
</template>
