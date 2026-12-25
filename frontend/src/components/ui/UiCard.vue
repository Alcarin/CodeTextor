<script setup lang="ts">
import { computed } from 'vue';
import { cn } from '../../lib/cn';

const props = withDefaults(
  defineProps<{
    padding?: 'none' | 'sm' | 'md' | 'lg';
    interactive?: boolean;
    class?: string;
  }>(),
  {
    padding: 'md',
    interactive: false,
  }
);

const bodyPaddingMap = {
  none: '',
  sm: 'p-3',
  md: 'p-4',
  lg: 'p-6',
} as const;

const cardClasses = computed(() =>
  cn(
    'rounded-md border border-border-subtle bg-surface-panel shadow-sm',
    props.interactive &&
      'transition-colors hover:border-border-strong hover:bg-surface-elevated cursor-pointer',
    props.class
  )
);

const bodyClasses = computed(() => bodyPaddingMap[props.padding]);
</script>

<template>
  <div :class="cardClasses">
    <div
      v-if="$slots.header"
      class="flex items-center justify-between gap-3 border-b border-border-subtle px-4 py-3"
    >
      <slot name="header" />
    </div>
    <div :class="bodyClasses">
      <slot />
    </div>
    <div
      v-if="$slots.footer"
      class="flex items-center justify-end gap-2 border-t border-border-subtle px-4 py-3"
    >
      <slot name="footer" />
    </div>
  </div>
</template>
