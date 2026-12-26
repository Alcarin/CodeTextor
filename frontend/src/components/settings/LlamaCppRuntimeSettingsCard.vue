<script setup lang="ts">
import { Download, FlaskConical, FolderOpen, Save, Trash2 } from '@lucide/vue';
import { useLlamaCppRuntimeSettings } from '../../composables/useLlamaCppRuntimeSettings';
import { formatBytes } from '../../lib/formatters';
import { UiAlert, UiBadge, UiButton, UiCard, UiFormField, UiInput, UiProgressBar } from '../ui';

const {
  runtimeSettings,
  runtimePathInput,
  runtimeTestResult,
  runtimeError,
  settingsLoading,
  settingsSaving,
  settingsTesting,
  filePickerLoading,
  isDownloadingRuntime,
  isDownloadSuccess,
  runtimeDownloadProgress,
  runtimeDownloadError,
  runtimePlaceholder,
  runtimeStatus,
  statusVariant,
  downloadPercent,
  browseRuntimePath,
  clearRuntimePath,
  testRuntimePath,
  saveRuntimeSettings,
  downloadRuntime,
} = useLlamaCppRuntimeSettings();
</script>

<template>
  <UiCard>
    <template #header>
      <div>
        <p class="text-[11px] font-semibold uppercase tracking-wider text-text-muted">
          Embeddings runtime · GGUF
        </p>
        <h4 class="text-sm font-semibold text-text-primary">llama.cpp Runtime (Sidecar)</h4>
      </div>
      <UiBadge :variant="statusVariant">
        {{ settingsLoading ? 'Checking…' : runtimeStatus }}
      </UiBadge>
    </template>

    <div class="space-y-3.5">
      <p class="text-xs text-text-secondary">
        Managed <span class="font-mono">llama-server</span> sidecar for quantized GGUF embedding models
        (BGE, Nomic, Qwen3-Embedding). Runs in an isolated process with automatic GPU-to-CPU fallback and
        instant VRAM release on idle.
      </p>

      <UiFormField
        label="Custom llama-server binary path (optional)"
        for-id="llamacpp-path"
        hint="Leave empty to use the managed llama-server downloaded by CodeTextor."
      >
        <div class="flex items-center gap-2">
          <UiInput
            id="llamacpp-path"
            v-model="runtimePathInput"
            :placeholder="runtimePlaceholder"
            :disabled="settingsLoading"
            class="flex-1 font-mono text-xs"
          />
          <UiButton
            variant="secondary"
            size="md"
            :disabled="settingsLoading || filePickerLoading"
            @click="browseRuntimePath"
          >
            <FolderOpen class="h-4 w-4" aria-hidden="true" />
            <span>{{ filePickerLoading ? 'Opening…' : 'Browse' }}</span>
          </UiButton>
        </div>
      </UiFormField>

      <div class="grid grid-cols-1 gap-2 rounded-sm border border-border-subtle bg-surface-input p-3 text-xs sm:grid-cols-3">
        <div>
          <span class="block text-text-muted">Active binary</span>
          <span class="break-all font-mono text-text-primary">
            {{ runtimeSettings?.activePath || 'Not installed' }}
          </span>
        </div>
        <div>
          <span class="block text-text-muted">Custom override</span>
          <span class="break-all font-mono text-text-primary">
            {{ runtimeSettings?.binaryPath || 'Managed default' }}
          </span>
        </div>
        <div>
          <span class="block text-text-muted">Acceleration</span>
          <span class="font-mono text-text-primary">
            {{ runtimeSettings?.backendHint || 'Vulkan / Metal' }}
          </span>
        </div>
      </div>

      <UiAlert
        v-if="runtimeTestResult"
        :variant="runtimeTestResult.success ? 'success' : 'danger'"
        :title="runtimeTestResult.success ? 'Test OK' : 'Test Failed'"
      >
        {{ runtimeTestResult.message }}
        <span v-if="runtimeTestResult.error"> ({{ runtimeTestResult.error }})</span>
      </UiAlert>

      <UiAlert v-if="runtimeError" variant="danger">{{ runtimeError }}</UiAlert>
      <UiAlert v-if="runtimeDownloadError" variant="danger" title="Download Error">
        {{ runtimeDownloadError }}
      </UiAlert>
      <UiAlert v-if="isDownloadSuccess" variant="success" title="Download Complete">
        llama.cpp runtime installed and ready immediately (no restart required).
      </UiAlert>

      <div
        v-if="isDownloadingRuntime"
        class="space-y-2 rounded-sm border border-border-default bg-surface-elevated p-3"
      >
        <UiProgressBar
          :value="downloadPercent"
          :label="runtimeDownloadProgress?.stage || 'Preparing download…'"
          show-percent
        />
        <p class="font-mono text-[11px] text-text-muted">
          {{ formatBytes(runtimeDownloadProgress?.downloaded || 0) }} /
          {{ formatBytes(runtimeDownloadProgress?.total || 0) }}
        </p>
      </div>
    </div>

    <template #footer>
      <UiButton
        variant="ghost"
        size="sm"
        :disabled="settingsSaving || settingsTesting || isDownloadingRuntime"
        @click="clearRuntimePath"
      >
        <Trash2 class="h-3.5 w-3.5" aria-hidden="true" />
        Use managed
      </UiButton>
      <UiButton
        variant="secondary"
        size="sm"
        :disabled="settingsSaving || settingsTesting || isDownloadingRuntime"
        :loading="settingsTesting"
        @click="testRuntimePath"
      >
        <FlaskConical class="h-3.5 w-3.5" aria-hidden="true" />
        Test path
      </UiButton>
      <UiButton
        variant="secondary"
        size="sm"
        :disabled="settingsSaving || settingsTesting || isDownloadingRuntime"
        :loading="isDownloadingRuntime"
        @click="downloadRuntime"
      >
        <Download class="h-3.5 w-3.5" aria-hidden="true" />
        {{ runtimeSettings?.runtimeAvailable ? 'Re-download runtime' : 'Download runtime' }}
      </UiButton>
      <UiButton
        variant="primary"
        size="sm"
        :disabled="settingsSaving || settingsTesting || isDownloadingRuntime"
        :loading="settingsSaving"
        @click="saveRuntimeSettings"
      >
        <Save class="h-3.5 w-3.5" aria-hidden="true" />
        Save
      </UiButton>
    </template>
  </UiCard>
</template>
