<script setup lang="ts">
import { SwitchRoot, SwitchThumb } from 'reka-ui';
import { computed } from 'vue';
import { cn } from '../../lib/cn';

const props = withDefaults(
  defineProps<{
    modelValue?: boolean;
    disabled?: boolean;
    id?: string;
    ariaLabel?: string;
    class?: string;
  }>(),
  {
    modelValue: false,
    disabled: false,
  }
);

const emit = defineEmits<{
  'update:modelValue': [value: boolean];
}>();

const rootClasses = computed(() =>
  cn(
    'peer inline-flex h-5 w-9 shrink-0 cursor-pointer items-center rounded-full border border-border-default bg-surface-subtle transition-colors',
    'data-[state=checked]:border-accent data-[state=checked]:bg-accent',
    'focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent',
    'disabled:cursor-not-allowed disabled:opacity-50',
    props.class
  )
);
</script>

<template>
  <SwitchRoot
    :id="id"
    :model-value="modelValue"
    :disabled="disabled"
    :aria-label="ariaLabel"
    :class="rootClasses"
    @update:model-value="(val) => emit('update:modelValue', Boolean(val))"
  >
    <SwitchThumb
      class="pointer-events-none block h-3.5 w-3.5 translate-x-0.5 rounded-full bg-text-inverse shadow-sm transition-transform data-[state=checked]:translate-x-[18px]"
    />
  </SwitchRoot>
</template>
