<script setup lang="ts">
import { SplitterGroup, SplitterPanel, SplitterResizeHandle } from 'reka-ui';
import { cn } from '../../lib/cn';

withDefaults(
  defineProps<{
    direction?: 'horizontal' | 'vertical';
    autoSaveId?: string;
    defaultLeftSize?: number;
    minLeftSize?: number;
    maxLeftSize?: number;
    class?: string;
  }>(),
  {
    direction: 'horizontal',
    defaultLeftSize: 28,
    minLeftSize: 15,
    maxLeftSize: 55,
  }
);
</script>

<template>
  <SplitterGroup
    :direction="direction"
    :auto-save-id="autoSaveId"
    :class="cn('flex h-full w-full min-h-0 overflow-hidden', $props.class)"
  >
    <SplitterPanel
      :default-size="defaultLeftSize"
      :min-size="minLeftSize"
      :max-size="maxLeftSize"
      class="flex min-h-0 min-w-0 flex-col overflow-hidden"
    >
      <slot name="left" />
    </SplitterPanel>

    <SplitterResizeHandle
      aria-label="Resize panels"
      class="group relative flex shrink-0 items-center justify-center bg-border-subtle transition-colors hover:bg-accent focus-visible:bg-accent focus-visible:outline-none data-[state=drag]:bg-accent"
      :class="direction === 'horizontal' ? 'w-1 cursor-col-resize' : 'h-1 cursor-row-resize'"
    />

    <SplitterPanel class="flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden">
      <slot name="right" />
    </SplitterPanel>
  </SplitterGroup>
</template>
