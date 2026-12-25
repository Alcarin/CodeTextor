<script setup lang="ts">
import { cn } from '../../lib/cn';

withDefaults(
  defineProps<{
    label?: string;
    forId?: string;
    hint?: string;
    error?: string;
    required?: boolean;
    class?: string;
  }>(),
  {
    required: false,
  }
);
</script>

<template>
  <div :class="cn('flex flex-col gap-1.5', $props.class)">
    <label
      v-if="label"
      :for="forId"
      class="text-xs font-medium text-text-secondary"
    >
      {{ label }}
      <span v-if="required" class="text-danger-text" aria-hidden="true">*</span>
    </label>

    <slot />

    <p v-if="error" role="alert" class="text-xs text-danger-text">
      {{ error }}
    </p>
    <p v-else-if="hint" class="text-xs text-text-muted">
      {{ hint }}
    </p>
  </div>
</template>
