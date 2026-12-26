<script setup lang="ts">
import { Wrench } from '@lucide/vue';
import { onMounted, onUnmounted, ref } from 'vue';
import { toast } from 'vue-sonner';
import { backend } from '../../api/backend';
import { onBackendEvent } from '../../api/events';
import type { MCPTool } from '../../types';
import { UiBadge, UiCard, UiEmptyState, UiSpinner } from '../ui';

const tools = ref<MCPTool[]>([]);
const isToolsLoading = ref(false);
let toolsUnsubscribe: (() => void) | null = null;

const loadTools = async () => {
  isToolsLoading.value = true;
  try {
    tools.value = await backend.getMCPTools();
  } catch (error: any) {
    toast.error(`Failed to load tools: ${error?.message || 'Unknown error'}`);
  } finally {
    isToolsLoading.value = false;
  }
};

onMounted(async () => {
  await loadTools();
  toolsUnsubscribe = onBackendEvent('mcp:tools', (payload: MCPTool[]) => {
    tools.value = payload ?? [];
  });
});

onUnmounted(() => {
  toolsUnsubscribe?.();
});
</script>

<template>
  <UiCard>
    <template #header>
      <div class="space-y-0.5">
        <h4 class="text-sm font-semibold text-text-primary">Available Tools</h4>
        <p class="text-xs text-text-secondary">
          Tools are always enabled; IDE clients can call them for context and navigation.
        </p>
      </div>
      <UiBadge variant="neutral" size="sm">{{ tools.length }}</UiBadge>
    </template>

    <div v-if="isToolsLoading" class="flex items-center gap-2 py-6 text-xs text-text-secondary">
      <UiSpinner size="sm" label="Loading tools" />
      <span>Loading tools…</span>
    </div>

    <UiEmptyState v-else-if="!tools.length" title="No tools registered yet" compact>
      <template #icon>
        <Wrench class="h-4 w-4" aria-hidden="true" />
      </template>
    </UiEmptyState>

    <div v-else class="grid grid-cols-1 gap-2.5 md:grid-cols-2">
      <div
        v-for="tool in tools"
        :key="tool.name"
        class="rounded-sm border border-border-subtle bg-surface-sidebar/60 p-3"
      >
        <div class="font-mono text-xs font-semibold text-accent-hover">{{ tool.name }}</div>
        <p class="mt-1 text-xs leading-relaxed text-text-secondary">{{ tool.description }}</p>
      </div>
    </div>
  </UiCard>
</template>
