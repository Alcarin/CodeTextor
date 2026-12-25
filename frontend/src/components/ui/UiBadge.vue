<script setup lang="ts">
import { cva, type VariantProps } from 'class-variance-authority';
import { computed } from 'vue';
import { cn } from '../../lib/cn';

const badgeVariants = cva(
  'inline-flex items-center gap-1 rounded-xs font-medium border whitespace-nowrap',
  {
    variants: {
      variant: {
        neutral: 'bg-surface-subtle text-text-secondary border-border-default',
        accent: 'bg-accent-subtle text-accent-hover border-accent-border',
        success: 'bg-success-subtle text-success-text border-success/30',
        warning: 'bg-warning-subtle text-warning-text border-warning/30',
        danger: 'bg-danger-subtle text-danger-text border-danger/30',
        info: 'bg-info-subtle text-info-text border-info/30',
      },
      size: {
        sm: 'px-1.5 py-0.5 text-[11px] leading-tight',
        md: 'px-2 py-0.5 text-xs',
      },
    },
    defaultVariants: {
      variant: 'neutral',
      size: 'md',
    },
  }
);

type BadgeVariants = VariantProps<typeof badgeVariants>;

const props = withDefaults(
  defineProps<{
    variant?: BadgeVariants['variant'];
    size?: BadgeVariants['size'];
    class?: string;
  }>(),
  {
    variant: 'neutral',
    size: 'md',
  }
);

const classes = computed(() =>
  cn(badgeVariants({ variant: props.variant, size: props.size }), props.class)
);
</script>

<template>
  <span :class="classes">
    <slot />
  </span>
</template>
