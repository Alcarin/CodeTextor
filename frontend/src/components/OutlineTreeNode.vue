<script setup lang="ts">
import {
  Box,
  Braces,
  ChevronDown,
  ChevronRight,
  Code2,
  FileCode,
  FunctionSquare,
  Hash,
  Lock,
  Palette,
  Shapes,
  Tag,
  Variable,
} from '@lucide/vue';
import { computed, type Component } from 'vue';
import type { OutlineNode } from '../types';

defineOptions({ name: 'OutlineTreeNode' });

const props = defineProps<{
  node: OutlineNode;
  filePath?: string;
  level: number;
  expanded: boolean;
  isExpanded?: (nodeId: string) => boolean;
  selectedNodeId?: string;
}>();

const emit = defineEmits<{
  toggle: [nodeId: string];
  click: [filePath: string, node: OutlineNode];
}>();

const isSelected = computed(() => props.selectedNodeId === props.node.id);
const hasChildren = computed(() => Boolean(props.node.children?.length));

const kindIconMap: Record<string, Component> = {
  class: Box,
  function: FunctionSquare,
  method: Braces,
  interface: Shapes,
  variable: Variable,
  const: Lock,
  type: Tag,
  element: Code2,
  script: FileCode,
  style: Palette,
  heading: Hash,
};

const iconComponent = computed(() => kindIconMap[props.node.kind?.toLowerCase()] || FileCode);

const handleToggle = (event: Event) => {
  event.stopPropagation();
  emit('toggle', props.node.id);
};

const handleClick = () => {
  if (props.filePath) {
    emit('click', props.filePath, props.node);
  }
};
</script>

<template>
  <div class="tree-node">
    <div
      :data-outline-node-id="node.id"
      role="treeitem"
      tabindex="0"
      :aria-selected="isSelected"
      :aria-expanded="hasChildren ? expanded : undefined"
      :class="[
        'flex cursor-pointer items-center justify-between gap-2 rounded-xs pr-2 py-1 text-xs transition-colors focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-accent',
        isSelected
          ? 'bg-accent-subtle text-text-primary'
          : 'text-text-secondary hover:bg-surface-elevated hover:text-text-primary',
      ]"
      @click="handleClick"
      @keydown.enter.prevent="handleClick"
      @keydown.space.prevent="handleClick"
    >
      <div
        class="flex min-w-0 flex-1 items-center gap-1.5"
        :style="{ paddingLeft: `${level * 1.1 + 0.35}rem` }"
      >
        <button
          v-if="hasChildren"
          type="button"
          class="node-toggle inline-flex h-4 w-4 shrink-0 items-center justify-center text-text-muted hover:text-text-primary focus-visible:outline-2 focus-visible:outline-accent cursor-pointer"
          aria-label="Toggle symbol children"
          :aria-expanded="expanded"
          @click="handleToggle"
        >
          <component :is="expanded ? ChevronDown : ChevronRight" class="h-3 w-3" aria-hidden="true" />
        </button>
        <span v-else class="inline-block h-4 w-4 shrink-0" />

        <component
          :is="iconComponent"
          class="node-icon h-3.5 w-3.5 shrink-0 text-info-text"
          aria-hidden="true"
        />
        <span class="truncate font-medium text-text-primary">{{ node.name }}</span>
      </div>

      <div class="flex shrink-0 items-center gap-2 font-mono text-[11px] text-text-muted">
        <span>{{ node.kind }}</span>
        <span>L{{ node.startLine }}-{{ node.endLine }}</span>
      </div>
    </div>

    <div v-if="expanded && hasChildren" class="node-children">
      <OutlineTreeNode
        v-for="child in node.children"
        :key="child.id"
        :node="child"
        :file-path="filePath"
        :level="level + 1"
        :expanded="isExpanded ? isExpanded(child.id) : false"
        :is-expanded="isExpanded"
        :selected-node-id="selectedNodeId"
        @toggle="$emit('toggle', $event)"
        @click="(fp: string, n: OutlineNode) => $emit('click', fp, n)"
      />
    </div>
  </div>
</template>
