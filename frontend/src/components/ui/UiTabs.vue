<script setup lang="ts">
import { TabsContent, TabsList, TabsRoot, TabsTrigger } from 'reka-ui';
import { cn } from '../../lib/cn';

export interface TabItem {
  value: string;
  label: string;
  badge?: string | number;
  disabled?: boolean;
}

defineProps<{
  modelValue?: string;
  defaultValue?: string;
  tabs: TabItem[];
  class?: string;
}>();

const emit = defineEmits<{
  'update:modelValue': [value: string];
}>();
</script>

<template>
  <TabsRoot
    :model-value="modelValue"
    :default-value="defaultValue ?? tabs[0]?.value"
    :class="cn('flex flex-col gap-3', $props.class)"
    @update:model-value="(val) => emit('update:modelValue', String(val))"
  >
    <TabsList
      class="inline-flex w-fit items-center gap-1 rounded-md border border-border-subtle bg-surface-sidebar p-1"
    >
      <TabsTrigger
        v-for="tab in tabs"
        :key="tab.value"
        :value="tab.value"
        :disabled="tab.disabled"
        class="inline-flex items-center gap-1.5 rounded-xs px-3 py-1.5 text-xs font-medium text-text-secondary transition-colors cursor-pointer hover:text-text-primary focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent data-[state=active]:bg-surface-elevated data-[state=active]:text-text-primary data-[state=active]:shadow-sm disabled:pointer-events-none disabled:opacity-50"
      >
        <span>{{ tab.label }}</span>
        <span
          v-if="tab.badge !== undefined"
          class="rounded-full bg-surface-subtle px-1.5 py-0.5 text-[10px] leading-none text-text-secondary"
        >
          {{ tab.badge }}
        </span>
      </TabsTrigger>
    </TabsList>

    <TabsContent
      v-for="tab in tabs"
      :key="tab.value"
      :value="tab.value"
      class="focus-visible:outline-none"
    >
      <slot :name="tab.value" />
    </TabsContent>
  </TabsRoot>
</template>
