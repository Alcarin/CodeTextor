<script setup lang="ts">
import { Save } from '@lucide/vue';
import { onMounted, ref } from 'vue';
import { toast } from 'vue-sonner';
import { backend } from '../../api/backend';
import type { MCPServerConfig } from '../../types';
import { UiAlert, UiBadge, UiButton, UiCard, UiFormField, UiInput, UiSwitch } from '../ui';

const mcpConfig = ref<MCPServerConfig | null>(null);
const host = ref('127.0.0.1');
const port = ref('3030');
const autoStart = ref(false);
const loading = ref(false);
const saving = ref(false);
const errorMessage = ref('');

const normalizeProtocol = (protocol: string): MCPServerConfig['protocol'] =>
  protocol === 'stdio' ? 'stdio' : 'http';

const loadConfig = async () => {
  loading.value = true;
  errorMessage.value = '';
  try {
    const cfg = await backend.getMCPConfig();
    mcpConfig.value = {
      host: cfg.host,
      port: cfg.port,
      protocol: normalizeProtocol(cfg.protocol),
      autoStart: cfg.autoStart,
      maxConnections: cfg.maxConnections,
    };
    host.value = cfg.host;
    port.value = String(cfg.port);
    autoStart.value = cfg.autoStart;
  } catch (error: any) {
    errorMessage.value = error?.message || 'Unable to load MCP server configuration.';
  } finally {
    loading.value = false;
  }
};

const saveConfig = async () => {
  saving.value = true;
  errorMessage.value = '';
  try {
    const updated = await backend.updateMCPConfig({
      host: host.value,
      port: Number(port.value) || 3030,
      autoStart: autoStart.value,
      protocol: mcpConfig.value?.protocol ?? 'http',
      maxConnections: mcpConfig.value?.maxConnections ?? 32,
    });
    mcpConfig.value = {
      host: updated.host,
      port: updated.port,
      protocol: normalizeProtocol(updated.protocol),
      autoStart: updated.autoStart,
      maxConnections: updated.maxConnections,
    };
    toast.success('MCP server configuration saved');
  } catch (error: any) {
    errorMessage.value = error?.message || 'Failed to save MCP configuration.';
  } finally {
    saving.value = false;
  }
};

onMounted(loadConfig);
</script>

<template>
  <UiCard>
    <template #header>
      <div>
        <p class="text-[11px] font-semibold uppercase tracking-wider text-text-muted">
          Model Context Protocol
        </p>
        <h4 class="text-sm font-semibold text-text-primary">Local Server</h4>
      </div>
      <UiBadge variant="neutral">HTTP · localhost</UiBadge>
    </template>

    <div class="space-y-3.5">
      <p class="text-xs text-text-secondary">
        Configure the MCP server that IDE clients connect to.
      </p>

      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
        <UiFormField label="Host" for-id="mcp-host">
          <UiInput id="mcp-host" v-model="host" placeholder="127.0.0.1" :disabled="loading" />
        </UiFormField>
        <UiFormField label="Port" for-id="mcp-port">
          <UiInput
            id="mcp-port"
            v-model="port"
            type="number"
            min="1"
            max="65535"
            :disabled="loading"
          />
        </UiFormField>
      </div>

      <div class="flex items-center gap-2.5 pt-1">
        <UiSwitch
          v-model="autoStart"
          :disabled="loading"
          aria-label="Auto-start MCP server on app launch"
        />
        <span class="text-xs text-text-secondary">Auto-start MCP server on app launch</span>
      </div>

      <UiAlert v-if="errorMessage" variant="danger">{{ errorMessage }}</UiAlert>
    </div>

    <template #footer>
      <UiButton variant="primary" size="sm" :loading="saving" @click="saveConfig">
        <Save class="h-3.5 w-3.5" aria-hidden="true" />
        Save server
      </UiButton>
    </template>
  </UiCard>
</template>
