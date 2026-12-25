<script setup lang="ts">
import { Wrench } from '@lucide/vue';
import { computed, onMounted, onUnmounted, ref } from 'vue';
import { toast } from 'vue-sonner';
import { onBackendEvent } from '../api/events';
import { backend, type MCPServerConfigDTO } from '../api/backend';
import McpClientSnippets from '../components/mcp/McpClientSnippets.vue';
import { UiAlert, UiBadge, UiCard, UiEmptyState, UiSpinner, UiSwitch } from '../components/ui';
import { useCurrentProject } from '../composables/useCurrentProject';
import type { MCPServerConfig, MCPServerStatus, MCPTool } from '../types';

const { currentProject } = useCurrentProject();

const config = ref<MCPServerConfig>({
  host: 'localhost',
  port: 3000,
  protocol: 'http',
  autoStart: false,
  maxConnections: 10,
});

const status = ref<MCPServerStatus>({
  isRunning: false,
  uptime: 0,
  activeConnections: 0,
  totalRequests: 0,
  averageResponseTime: 0,
});

const tools = ref<MCPTool[]>([]);
const isStatusLoading = ref(false);
const isToolsLoading = ref(false);
const isTogglingServer = ref(false);
let statusUnsubscribe: (() => void) | null = null;
let toolsUnsubscribe: (() => void) | null = null;

const serverUrl = computed(() => `${config.value.protocol}://${config.value.host}:${config.value.port}`);
const projectId = computed(() => currentProject.value?.id ?? '<project-id>');
const projectServerUrl = computed(() => `${serverUrl.value}/mcp/${projectId.value}`);
const currentProjectLabel = computed(() =>
  currentProject.value
    ? `${currentProject.value.name} (${currentProject.value.id})`
    : 'No project selected'
);

const normalizeConfig = (cfg: MCPServerConfigDTO): MCPServerConfig => ({
  host: cfg.host,
  port: cfg.port,
  protocol: cfg.protocol === 'stdio' ? 'stdio' : 'http',
  autoStart: cfg.autoStart,
  maxConnections: cfg.maxConnections,
});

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

const loadConfig = async () => {
  try {
    config.value = normalizeConfig(await backend.getMCPConfig());
  } catch (error: any) {
    toast.error(`Failed to load MCP config: ${error?.message || 'Unknown error'}`);
  }
};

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
  await loadConfig();
  await Promise.all([updateStatus(), loadTools()]);
  statusUnsubscribe = onBackendEvent('mcp:status', (payload: MCPServerStatus) => {
    status.value = { ...status.value, ...payload, lastError: payload.lastError };
  });
  toolsUnsubscribe = onBackendEvent('mcp:tools', (payload: MCPTool[]) => {
    tools.value = payload ?? [];
  });
});

onUnmounted(() => {
  statusUnsubscribe?.();
  toolsUnsubscribe?.();
});
</script>

<template>
  <div class="mx-auto max-w-6xl space-y-5 p-6">
    <UiCard>
      <template #header>
        <div class="flex items-center gap-2.5">
          <h3 class="text-sm font-semibold text-text-primary">Server Status</h3>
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

    <UiCard>
      <template #header>
        <div class="space-y-0.5">
          <h3 class="text-sm font-semibold text-text-primary">Available Tools</h3>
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

    <McpClientSnippets
      :project-id="projectId"
      :project-server-url="projectServerUrl"
      :project-label="currentProjectLabel"
      :has-project="Boolean(currentProject)"
    />
  </div>
</template>
