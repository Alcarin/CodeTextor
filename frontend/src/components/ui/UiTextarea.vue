<script setup lang="ts">
import { computed } from 'vue';
import { cn } from '../../lib/cn';

const props = withDefaults(
  defineProps<{
    modelValue?: string;
    rows?: number;
    placeholder?: string;
    disabled?: boolean;
    invalid?: boolean;
    id?: string;
    name?: string;
    class?: string;
  }>(),
  {
    modelValue: '',
    rows: 3,
    disabled: false,
    invalid: false,
  }
);

const emit = defineEmits<{
  'update:modelValue': [value: string];
}>();

const classes = computed(() =>
  cn(
    'w-full rounded-sm border bg-surface-input px-3 py-2 text-sm text-text-primary placeholder:text-text-muted transition-colors resize-y',
    'focus:outline-none focus:border-accent focus:ring-2 focus:ring-accent-subtle',
    'disabled:cursor-not-allowed disabled:opacity-50',
    props.invalid ? 'border-danger focus:border-danger focus:ring-danger-subtle' : 'border-border-default',
    props.class
  )
);

function onInput(event: Event) {
  emit('update:modelValue', (event.target as HTMLTextAreaElement).value);
}
</script>

<template>
  <textarea
    :id="id"
    :name="name"
    :rows="rows"
    :value="modelValue"
    :placeholder="placeholder"
    :disabled="disabled"
    :aria-invalid="invalid || undefined"
    :class="classes"
    @input="onInput"
  />
</template>
