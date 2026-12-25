<script setup lang="ts">
import { Check, ChevronDown } from '@lucide/vue';
import {
  SelectContent,
  SelectItem,
  SelectItemIndicator,
  SelectItemText,
  SelectPortal,
  SelectRoot,
  SelectTrigger,
  SelectValue,
  SelectViewport,
} from 'reka-ui';
import { computed } from 'vue';
import { cn } from '../../lib/cn';

export interface SelectOption {
  value: string;
  label: string;
  disabled?: boolean;
}

const props = withDefaults(
  defineProps<{
    modelValue?: string;
    options: SelectOption[];
    placeholder?: string;
    disabled?: boolean;
    invalid?: boolean;
    id?: string;
    ariaLabel?: string;
    class?: string;
  }>(),
  {
    modelValue: '',
    placeholder: 'Select an option…',
    disabled: false,
    invalid: false,
  }
);

const emit = defineEmits<{
  'update:modelValue': [value: string];
}>();

const triggerClasses = computed(() =>
  cn(
    'inline-flex h-9 w-full items-center justify-between gap-2 rounded-sm border bg-surface-input px-3 text-sm text-text-primary transition-colors cursor-pointer',
    'focus:outline-none focus:border-accent focus:ring-2 focus:ring-accent-subtle',
    'disabled:cursor-not-allowed disabled:opacity-50',
    props.invalid ? 'border-danger' : 'border-border-default hover:border-border-strong',
    props.class
  )
);
</script>

<template>
  <SelectRoot
    :model-value="modelValue"
    :disabled="disabled"
    @update:model-value="(val) => emit('update:modelValue', String(val ?? ''))"
  >
    <SelectTrigger
      :id="id"
      :aria-label="ariaLabel"
      :aria-invalid="invalid || undefined"
      :class="triggerClasses"
    >
      <SelectValue :placeholder="placeholder" class="truncate" />
      <ChevronDown class="h-4 w-4 shrink-0 text-text-secondary" aria-hidden="true" />
    </SelectTrigger>

    <SelectPortal>
      <SelectContent
        position="popper"
        :side-offset="4"
        class="z-[var(--z-dropdown)] max-h-64 min-w-[var(--reka-select-trigger-width)] overflow-hidden rounded-md border border-border-default bg-surface-elevated shadow-md"
      >
        <SelectViewport class="p-1">
          <SelectItem
            v-for="opt in options"
            :key="opt.value"
            :value="opt.value"
            :disabled="opt.disabled"
            class="relative flex cursor-pointer select-none items-center rounded-xs py-1.5 pl-7 pr-2.5 text-sm text-text-primary outline-none data-[highlighted]:bg-accent-subtle data-[highlighted]:text-text-primary data-[disabled]:pointer-events-none data-[disabled]:opacity-50"
          >
            <SelectItemIndicator class="absolute left-2 inline-flex items-center justify-center">
              <Check class="h-3.5 w-3.5 text-accent-hover" aria-hidden="true" />
            </SelectItemIndicator>
            <SelectItemText>{{ opt.label }}</SelectItemText>
          </SelectItem>
        </SelectViewport>
      </SelectContent>
    </SelectPortal>
  </SelectRoot>
</template>
