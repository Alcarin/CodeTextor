<script setup lang="ts">
import { X } from '@lucide/vue';
import {
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogOverlay,
  DialogPortal,
  DialogRoot,
  DialogTitle,
} from 'reka-ui';
import { computed } from 'vue';
import { cn } from '../../lib/cn';

const sizeClasses = {
  sm: 'max-w-md',
  md: 'max-w-lg',
  lg: 'max-w-2xl',
  xl: 'max-w-4xl',
} as const;

const props = withDefaults(
  defineProps<{
    open: boolean;
    title: string;
    eyebrow?: string;
    description?: string;
    size?: keyof typeof sizeClasses;
    closeOnOutsideClick?: boolean;
    preventClose?: boolean;
    class?: string;
  }>(),
  {
    size: 'md',
    closeOnOutsideClick: true,
    preventClose: false,
  }
);

const emit = defineEmits<{
  'update:open': [value: boolean];
  close: [];
}>();

const contentClasses = computed(() =>
  cn(
    'fixed left-1/2 top-1/2 z-[var(--z-modal)] flex max-h-[85vh] w-[calc(100%-2rem)] -translate-x-1/2 -translate-y-1/2 flex-col overflow-hidden rounded-lg border border-border-default bg-surface-panel shadow-lg focus:outline-none',
    sizeClasses[props.size],
    props.class
  )
);

function handleOpenChange(next: boolean) {
  if (!next && props.preventClose) return;
  emit('update:open', next);
  if (!next) emit('close');
}
</script>

<template>
  <DialogRoot :open="open" @update:open="handleOpenChange">
    <DialogPortal>
      <DialogOverlay
        class="fixed inset-0 z-[var(--z-modal)] bg-black/65 backdrop-blur-[2px]"
      />
      <DialogContent
        :class="contentClasses"
        @pointer-down-outside="(e) => (!closeOnOutsideClick || preventClose) && e.preventDefault()"
        @escape-key-down="(e) => preventClose && e.preventDefault()"
      >
        <div class="flex items-start justify-between gap-4 border-b border-border-subtle px-5 py-4">
          <div class="min-w-0">
            <p
              v-if="eyebrow"
              class="mb-0.5 text-[11px] font-semibold uppercase tracking-wider text-accent-hover"
            >
              {{ eyebrow }}
            </p>
            <DialogTitle class="text-base font-semibold text-text-primary">
              {{ title }}
            </DialogTitle>
            <DialogDescription v-if="description" class="mt-1 text-xs text-text-secondary">
              {{ description }}
            </DialogDescription>
            <DialogDescription v-else class="sr-only">
              {{ title }}
            </DialogDescription>
          </div>

          <DialogClose
            aria-label="Close dialog"
            :disabled="preventClose"
            class="inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-sm text-text-secondary transition-colors hover:bg-surface-elevated hover:text-text-primary focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent disabled:pointer-events-none disabled:opacity-40 cursor-pointer"
          >
            <X class="h-4 w-4" aria-hidden="true" />
          </DialogClose>
        </div>

        <div class="flex-1 overflow-y-auto px-5 py-4">
          <slot />
        </div>

        <div
          v-if="$slots.footer"
          class="flex items-center justify-end gap-2 border-t border-border-subtle bg-surface-sidebar/60 px-5 py-3"
        >
          <slot name="footer" />
        </div>
      </DialogContent>
    </DialogPortal>
  </DialogRoot>
</template>
