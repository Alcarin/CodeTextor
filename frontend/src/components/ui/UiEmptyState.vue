<script setup lang="ts">
import { Inbox } from '@lucide/vue';
import { cn } from '../../lib/cn';

withDefaults(
  defineProps<{
    title: string;
    description?: string;
    compact?: boolean;
    class?: string;
  }>(),
  {
    compact: false,
  }
);
</script>

<template>
  <div
    role="status"
    :class="
      cn(
        'flex flex-col items-center justify-center text-center',
        compact ? 'gap-2 px-4 py-6' : 'gap-3 px-6 py-12',
        $props.class
      )
    "
  >
    <div
      class="flex h-11 w-11 items-center justify-center rounded-full border border-border-subtle bg-surface-elevated text-text-secondary"
    >
      <slot name="icon">
        <Inbox class="h-5 w-5" aria-hidden="true" />
      </slot>
    </div>

    <div class="max-w-sm space-y-1">
      <h3 class="text-sm font-semibold text-text-primary">{{ title }}</h3>
      <p v-if="description" class="text-xs leading-relaxed text-text-secondary">
        {{ description }}
      </p>
    </div>

    <div v-if="$slots.action" class="mt-1 flex items-center gap-2">
      <slot name="action" />
    </div>
  </div>
</template>
