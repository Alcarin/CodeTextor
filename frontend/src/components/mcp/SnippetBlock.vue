<script setup lang="ts">
import { Check, Copy } from '@lucide/vue';
import { UiButton } from '../ui';

defineProps<{
  title: string;
  code: string;
  copied: boolean;
}>();

const emit = defineEmits<{
  copy: [];
}>();
</script>

<template>
  <div class="space-y-1.5 rounded-sm border border-border-subtle bg-surface-sidebar/60 p-3">
    <div class="flex items-center justify-between">
      <span class="text-xs font-medium text-text-secondary">{{ title }}</span>
      <UiButton variant="ghost" size="xs" @click="emit('copy')">
        <Check v-if="copied" class="h-3.5 w-3.5 text-success-text" />
        <Copy v-else class="h-3.5 w-3.5" />
      </UiButton>
    </div>
    <pre class="overflow-x-auto rounded-xs bg-surface-input p-2.5 font-mono text-[11px] text-text-primary"><code>{{ code }}</code></pre>
  </div>
</template>
