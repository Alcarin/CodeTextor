<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue';
import { toast } from 'vue-sonner';
import { backend } from '../../api/backend';
import { onBackendEvent } from '../../api/events';
import type { MCPServerStatus } from '../../types';
import { UiAlert, UiBadge, UiCard, UiSpinner, UiSwitch } from '../ui';

const status = ref<MCPServerStatus>({
  isRunning: false,
  uptime: 0,
  activeConnections: 0,
  totalRequests: 0,
  averageResponseTime: 0,
});
const isStatusLoading = ref(false);
const isTogglingServer = ref(false);
let statusUnsubscribe: (() => void) | null = null;

const updateStatus = async () => {
  isStatusLoading.value = true;
  try {
    const next = await backend.getMCPStatus();
    status.value = { ...status.value, ...next, lastError: next.lastError };
  } catch (error: any) {
    toast.error(`Failed to refresh status: ${error?.message || 'Unknown error'}`);
  } finally {
    isStatusLoading.value = false;
  }
};

const toggleServer = async (shouldRun: boolean) => {
  if (isTogglingServer.value) return;
  isTogglingServer.value = true;
  try {
    if (shouldRun) {
      await backend.startMCPServer();
      await updateStatus();
      toast.success('MCP server started');
    } else {
      await backend.stopMCPServer();
      await updateStatus();
      toast.success('MCP server stopped');
    }
  } catch (error: any) {
    toast.error(error?.message || 'Failed to toggle MCP server');
  } finally {
    isTogglingServer.value = false;
  }
};

const formatUptime = (seconds: number): string => {
  if (seconds === 0) return 'Not running';
  const hours = Math.floor(seconds / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
  const secs = seconds % 60;
  if (hours > 0) return `${hours}h ${minutes}m ${secs}s`;
  if (minutes > 0) return `${minutes}m ${secs}s`;
  return `${secs}s`;
};

onMounted(async () => {
  statusUnsubscribe = onBackendEvent('mcp:status', (payload: MCPServerStatus) => {
    status.value = { ...status.value, ...payload, lastError: payload.lastError };
  });
  await updateStatus();
});

onUnmounted(() => {
  statusUnsubscribe?.();
});
</script>

<template>
  <UiCard>
    <template #header>
      <div class="flex items-center gap-2.5">
        <h4 class="text-sm font-semibold text-text-primary">Server Status</h4>
        <UiBadge :variant="status.isRunning ? 'success' : 'neutral'" size="sm">
          {{ status.isRunning ? 'On' : 'Off' }}
        </UiBadge>
        <UiSpinner v-if="isStatusLoading" size="xs" label="Refreshing status" />
      </div>

      <div class="flex items-center gap-2">
        <UiSwitch
          :model-value="status.isRunning"
          :disabled="isTogglingServer"
          aria-label="Toggle MCP server"
          @update:model-value="toggleServer"
        />
        <span class="text-xs font-medium text-text-secondary">
          {{ status.isRunning ? 'Running' : 'Stopped' }}
        </span>
      </div>
    </template>

    <div class="space-y-4">
      <div class="status-grid grid grid-cols-2 gap-3 sm:grid-cols-4">
        <div class="rounded-sm border border-border-subtle bg-surface-sidebar/60 p-3">
          <span class="block text-[11px] text-text-muted">Uptime</span>
          <span class="mt-1 block font-mono text-base font-semibold text-text-primary">
            {{ formatUptime(status.uptime) }}
          </span>
        </div>
        <div class="rounded-sm border border-border-subtle bg-surface-sidebar/60 p-3">
          <span class="block text-[11px] text-text-muted">Active Connections</span>
          <span class="mt-1 block font-mono text-base font-semibold text-text-primary">
            {{ status.activeConnections }}
          </span>
        </div>
        <div class="rounded-sm border border-border-subtle bg-surface-sidebar/60 p-3">
          <span class="block text-[11px] text-text-muted">Total Requests</span>
          <span class="mt-1 block font-mono text-base font-semibold text-text-primary">
            {{ status.totalRequests }}
          </span>
        </div>
        <div class="rounded-sm border border-border-subtle bg-surface-sidebar/60 p-3">
          <span class="block text-[11px] text-text-muted">Avg Response Time</span>
          <span class="mt-1 block font-mono text-base font-semibold text-text-primary">
            {{ status.averageResponseTime.toFixed(1) }}ms
          </span>
        </div>
      </div>

      <UiAlert v-if="status.lastError" variant="danger" title="Server Error">
        {{ status.lastError }}
      </UiAlert>
    </div>
  </UiCard>
</template>
