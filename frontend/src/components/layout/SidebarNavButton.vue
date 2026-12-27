<script setup lang="ts">
import type { Component } from 'vue';

defineProps<{
  icon: Component;
  label: string;
  active?: boolean;
  collapsed?: boolean;
  mobile?: boolean;
  ariaLabel?: string;
}>();

defineEmits<{
  click: [];
}>();
</script>

<template>
  <button
    type="button"
    :aria-label="ariaLabel ?? (collapsed ? label : undefined)"
    :aria-current="active ? 'page' : undefined"
    :title="collapsed ? label : undefined"
    :class="[
      'flex items-center rounded-sm font-medium transition-colors cursor-pointer',
      collapsed
        ? 'h-8 w-8 justify-center'
        : mobile
          ? 'w-full gap-2.5 px-2.5 py-2 text-left text-sm'
          : 'w-full gap-2 px-2.5 py-1.5 text-left text-xs',
      active
        ? 'bg-accent-subtle text-accent-hover'
        : 'text-text-secondary hover:bg-surface-elevated hover:text-text-primary',
    ]"
    @click="$emit('click')"
  >
    <component
      :is="icon"
      :class="[mobile ? 'h-4 w-4' : 'h-3.5 w-3.5', 'shrink-0']"
      aria-hidden="true"
    />
    <span v-if="!collapsed" class="truncate">{{ label }}</span>
  </button>
</template>
