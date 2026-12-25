<script setup lang="ts">
import { computed } from 'vue';
import { cn } from '../../lib/cn';

const props = withDefaults(
  defineProps<{
    modelValue?: string | number;
    type?: string;
    placeholder?: string;
    disabled?: boolean;
    invalid?: boolean;
    id?: string;
    name?: string;
    autocomplete?: string;
    min?: number | string;
    max?: number | string;
    step?: number | string;
    class?: string;
  }>(),
  {
    modelValue: '',
    type: 'text',
    disabled: false,
    invalid: false,
  }
);

const emit = defineEmits<{
  'update:modelValue': [value: string];
}>();

const classes = computed(() =>
  cn(
    'w-full h-9 rounded-sm border bg-surface-input px-3 text-sm text-text-primary placeholder:text-text-muted transition-colors',
    'focus:outline-none focus:border-accent focus:ring-2 focus:ring-accent-subtle',
    'disabled:cursor-not-allowed disabled:opacity-50',
    props.invalid ? 'border-danger focus:border-danger focus:ring-danger-subtle' : 'border-border-default',
    props.class
  )
);

function onInput(event: Event) {
  emit('update:modelValue', (event.target as HTMLInputElement).value);
}
</script>

<template>
  <input
    :id="id"
    :name="name"
    :type="type"
    :value="modelValue"
    :placeholder="placeholder"
    :disabled="disabled"
    :autocomplete="autocomplete"
    :min="min"
    :max="max"
    :step="step"
    :aria-invalid="invalid || undefined"
    :class="classes"
    @input="onInput"
  />
</template>
