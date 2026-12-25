<script setup lang="ts">
import { Download, FlaskConical, FolderOpen, Save, Trash2 } from '@lucide/vue';
import { useOnnxRuntimeSettings } from '../../composables/useOnnxRuntimeSettings';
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
} = useOnnxRuntimeSettings();
</script>

<template>
  <UiCard>
    <template #header>
      <div>
        <p class="text-[11px] font-semibold uppercase tracking-wider text-text-muted">
          Embeddings runtime
        </p>
        <h4 class="text-sm font-semibold text-text-primary">ONNX Runtime</h4>
      </div>
      <UiBadge :variant="statusVariant">
        {{ settingsLoading ? 'Checking…' : runtimeStatus }}
      </UiBadge>
    </template>

    <div class="space-y-3.5">
      <p class="text-xs text-text-secondary">
        Use the ONNX runtime shared library to run FastEmbed models locally.
      </p>

      <UiFormField
        label="Shared library path"
        for-id="onnx-path"
        hint="Leave empty to use system defaults (.dll on Windows, .so on Linux, .dylib on macOS)."
      >
        <div class="flex items-center gap-2">
          <UiInput
            id="onnx-path"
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
          <span class="block text-text-muted">Active path</span>
          <span class="break-all font-mono text-text-primary">
            {{ runtimeSettings?.activePath || 'Default / unknown' }}
          </span>
        </div>
        <div>
          <span class="block text-text-muted">Saved path</span>
          <span class="break-all font-mono text-text-primary">
            {{ runtimeSettings?.sharedLibraryPath || 'Not set' }}
          </span>
        </div>
        <div>
          <span class="block text-text-muted">Execution provider</span>
          <span class="font-mono text-text-primary">
            {{ runtimeSettings?.activeExecutionProvider || 'Unknown' }}
          </span>
        </div>
      </div>

      <UiAlert
        v-if="runtimeSettings?.runtimeAvailable && runtimeSettings?.activeExecutionProvider === 'CPU' && runtimeSettings?.activePath"
        variant="warning"
        title="Running in CPU mode"
      >
        If you configured a GPU-accelerated library, verify CUDA/DirectML dependencies or hardware support.
      </UiAlert>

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
        ONNX Runtime installed. Restart the application to apply the changes.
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
        Clear path
      </UiButton>
      <UiButton
        variant="secondary"
        size="sm"
        :loading="isDownloadingRuntime"
        :disabled="settingsSaving || settingsTesting"
        @click="downloadRuntime"
      >
        <Download class="h-3.5 w-3.5" aria-hidden="true" />
        {{ isDownloadingRuntime ? 'Downloading…' : 'Download Runtime' }}
      </UiButton>
      <div class="flex-1" />
      <UiButton
        variant="secondary"
        size="sm"
        :loading="settingsTesting"
        :disabled="isDownloadingRuntime"
        @click="testRuntimePath"
      >
        <FlaskConical class="h-3.5 w-3.5" aria-hidden="true" />
        Test path
      </UiButton>
      <UiButton
        variant="primary"
        size="sm"
        :loading="settingsSaving"
        :disabled="isDownloadingRuntime"
        @click="saveRuntimeSettings"
      >
        <Save class="h-3.5 w-3.5" aria-hidden="true" />
        Save runtime
      </UiButton>
    </template>
  </UiCard>
</template>
