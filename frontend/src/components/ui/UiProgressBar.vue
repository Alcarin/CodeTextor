<script setup lang="ts">
import { computed } from 'vue';
import { cn } from '../../lib/cn';

const barVariantClasses = {
  accent: 'bg-accent',
  success: 'bg-success',
  warning: 'bg-warning',
  danger: 'bg-danger',
} as const;

const props = withDefaults(
  defineProps<{
    value?: number;
    label?: string;
    showPercent?: boolean;
    variant?: keyof typeof barVariantClasses;
    indeterminate?: boolean;
    class?: string;
  }>(),
  {
    value: 0,
    showPercent: false,
    variant: 'accent',
    indeterminate: false,
  }
);

const clamped = computed(() => Math.min(100, Math.max(0, Math.round(props.value))));
</script>

<template>
  <div :class="cn('flex flex-col gap-1.5', $props.class)">
    <div v-if="label || showPercent" class="flex items-center justify-between text-xs">
      <span v-if="label" class="truncate text-text-secondary">{{ label }}</span>
      <span v-if="showPercent && !indeterminate" class="font-mono text-text-primary">
        {{ clamped }}%
      </span>
    </div>

    <div
      role="progressbar"
      :aria-label="label || 'Progress'"
      :aria-valuenow="indeterminate ? undefined : clamped"
      aria-valuemin="0"
      aria-valuemax="100"
      class="h-2 w-full overflow-hidden rounded-full bg-surface-subtle"
    >
      <div
        :class="
          cn(
            'h-full rounded-full transition-all duration-200',
            barVariantClasses[variant],
            indeterminate && 'w-1/3 animate-pulse'
          )
        "
        :style="indeterminate ? undefined : { width: `${clamped}%` }"
      />
    </div>
  </div>
</template>
