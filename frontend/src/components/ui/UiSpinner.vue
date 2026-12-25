<script setup lang="ts">
import { Loader2 } from '@lucide/vue';
import { cva, type VariantProps } from 'class-variance-authority';
import { computed } from 'vue';
import { cn } from '../../lib/cn';

const spinnerVariants = cva('animate-spin text-current shrink-0', {
  variants: {
    size: {
      xs: 'h-3 w-3',
      sm: 'h-4 w-4',
      md: 'h-5 w-5',
      lg: 'h-7 w-7',
    },
  },
  defaultVariants: {
    size: 'md',
  },
});

type SpinnerVariants = VariantProps<typeof spinnerVariants>;

const props = withDefaults(
  defineProps<{
    size?: SpinnerVariants['size'];
    label?: string;
    class?: string;
  }>(),
  {
    size: 'md',
    label: 'Loading',
  }
);

const classes = computed(() => cn(spinnerVariants({ size: props.size }), props.class));
</script>

<template>
  <span role="status" :aria-label="label" class="inline-flex items-center justify-center">
    <Loader2 :class="classes" aria-hidden="true" />
  </span>
</template>
