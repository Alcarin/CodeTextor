<script setup lang="ts">
import { Settings } from '@lucide/vue';
import { computed, onMounted, onUnmounted, ref } from 'vue';
import { backend, type MCPServerConfigDTO } from '../api/backend';
import { onBackendEvent } from '../api/events';
import McpClientSnippets from '../components/mcp/McpClientSnippets.vue';
import { UiAlert, UiButton } from '../components/ui';
import { useCurrentProject } from '../composables/useCurrentProject';
import { useNavigation } from '../composables/useNavigation';
import type { MCPServerConfig, MCPServerStatus } from '../types';

const { currentProject } = useCurrentProject();
const { openSettings } = useNavigation();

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

let statusUnsubscribe: (() => void) | null = null;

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

let isUnmounted = false;

onMounted(async () => {
  statusUnsubscribe = onBackendEvent('mcp:status', (payload: MCPServerStatus) => {
    status.value = { ...status.value, ...payload, lastError: payload.lastError };
  });

  try {
    const cfg = normalizeConfig(await backend.getMCPConfig());
    if (!isUnmounted) config.value = cfg;
  } catch (error) {
    console.error('Failed to load MCP config:', error);
  }

  try {
    const next = await backend.getMCPStatus();
    if (!isUnmounted) {
      status.value = { ...status.value, ...next, lastError: next.lastError };
    }
  } catch (error) {
    console.error('Failed to load MCP status:', error);
  }
});

onUnmounted(() => {
  isUnmounted = true;
  statusUnsubscribe?.();
});
</script>

<template>
  <div class="w-full space-y-5 p-6">
    <UiAlert v-if="!status.isRunning" variant="warning" title="MCP server is stopped">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <span>Start the global MCP server in Settings to let IDE clients connect to this project.</span>
        <UiButton variant="secondary" size="sm" @click="openSettings('mcp')">
          <Settings class="h-3.5 w-3.5" aria-hidden="true" />
          <span>Open MCP Settings</span>
        </UiButton>
      </div>
    </UiAlert>

    <McpClientSnippets
      :project-id="projectId"
      :project-server-url="projectServerUrl"
      :project-label="currentProjectLabel"
      :host="config.host"
      :has-project="Boolean(currentProject)"
    />
  </div>
</template>
