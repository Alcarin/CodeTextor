<script setup lang="ts">
import { AlertCircle, AlertTriangle, CheckCircle2, Info, X } from '@lucide/vue';
import { cva, type VariantProps } from 'class-variance-authority';
import { computed } from 'vue';
import { cn } from '../../lib/cn';

const alertVariants = cva(
  'flex items-start gap-2.5 rounded-md border px-3.5 py-2.5 text-sm',
  {
    variants: {
      variant: {
        info: 'border-info/30 bg-info-subtle text-info-text',
        success: 'border-success/30 bg-success-subtle text-success-text',
        warning: 'border-warning/30 bg-warning-subtle text-warning-text',
        danger: 'border-danger/30 bg-danger-subtle text-danger-text',
      },
    },
    defaultVariants: {
      variant: 'info',
    },
  }
);

type AlertVariants = VariantProps<typeof alertVariants>;

const iconMap = {
  info: Info,
  success: CheckCircle2,
  warning: AlertTriangle,
  danger: AlertCircle,
} as const;

const props = withDefaults(
  defineProps<{
    variant?: NonNullable<AlertVariants['variant']>;
    title?: string;
    dismissible?: boolean;
    class?: string;
  }>(),
  {
    variant: 'info',
    dismissible: false,
  }
);

const emit = defineEmits<{
  dismiss: [];
}>();

const IconComponent = computed(() => iconMap[props.variant]);
const classes = computed(() => cn(alertVariants({ variant: props.variant }), props.class));
</script>

<template>
  <div :role="variant === 'danger' ? 'alert' : 'status'" :class="classes">
    <component :is="IconComponent" class="mt-0.5 h-4 w-4 shrink-0" aria-hidden="true" />
    <div class="min-w-0 flex-1 space-y-0.5">
      <p v-if="title" class="font-medium leading-snug">{{ title }}</p>
      <div class="text-xs leading-relaxed opacity-90">
        <slot />
      </div>
    </div>
    <button
      v-if="dismissible"
      type="button"
      aria-label="Dismiss"
      class="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-xs opacity-75 transition-opacity hover:opacity-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent cursor-pointer"
      @click="emit('dismiss')"
    >
      <X class="h-3.5 w-3.5" aria-hidden="true" />
    </button>
  </div>
</template>
