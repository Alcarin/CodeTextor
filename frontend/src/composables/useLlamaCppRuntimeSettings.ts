import { computed, onMounted, onUnmounted, ref } from 'vue';
import { onBackendEvent } from '../api/events';
import { backend } from '../api/backend';
import type { LlamaCppRuntimeSettings, LlamaCppRuntimeTestResult } from '../types';

export function useLlamaCppRuntimeSettings() {
  const runtimeSettings = ref<LlamaCppRuntimeSettings | null>(null);
  const runtimePathInput = ref('');
  const runtimeTestResult = ref<LlamaCppRuntimeTestResult | null>(null);
  const runtimeError = ref('');
  const settingsLoading = ref(false);
  const settingsSaving = ref(false);
  const settingsTesting = ref(false);
  const filePickerLoading = ref(false);
  const isDownloadingRuntime = ref(false);
  const isDownloadSuccess = ref(false);
  const runtimeDownloadProgress = ref<{ stage?: string; downloaded?: number; total?: number } | null>(null);
  const runtimeDownloadError = ref('');
  let unsubscribeProgress: (() => void) | null = null;

  const runtimePlaceholder = computed(() => {
    const ua = window.navigator.userAgent.toLowerCase();
    if (ua.includes('win')) return 'C:\\path\\to\\llama-server.exe';
    return '/usr/local/bin/llama-server';
  });

  const runtimeStatus = computed(() => {
    const s = runtimeSettings.value;
    if (!s) return 'Unknown';
    if (!s.runtimeAvailable) return 'Not installed';
    return 'Ready';
  });

  const statusVariant = computed<'neutral' | 'danger' | 'warning' | 'success'>(() => {
    const s = runtimeSettings.value;
    if (!s) return 'neutral';
    return s.runtimeAvailable ? 'success' : 'warning';
  });

  const downloadPercent = computed(() => {
    const p = runtimeDownloadProgress.value;
    return p?.total ? Math.round(((p.downloaded || 0) / p.total) * 100) : 0;
  });

  const refresh = async () => {
    settingsLoading.value = true;
    runtimeError.value = '';
    runtimeTestResult.value = null;
    try {
      const settings = await backend.getLlamaCppRuntimeSettings();
      runtimeSettings.value = settings;
      runtimePathInput.value = settings.binaryPath || '';
    } catch (error: any) {
      runtimeError.value = error?.message || 'Unable to load llama.cpp runtime settings.';
    } finally {
      settingsLoading.value = false;
    }
  };

  const browseRuntimePath = async () => {
    filePickerLoading.value = true;
    runtimeError.value = '';
    try {
      const selected = await backend.selectFile(
        'Select llama-server executable',
        runtimePathInput.value || runtimeSettings.value?.binaryPath || '',
        '*.exe;*'
      );
      if (selected) {
        runtimePathInput.value = selected;
        runtimeTestResult.value = null;
      }
    } catch (error: any) {
      runtimeError.value = error?.message || 'Unable to open file picker.';
    } finally {
      filePickerLoading.value = false;
    }
  };

  const clearRuntimePath = () => {
    runtimePathInput.value = '';
    runtimeTestResult.value = null;
    runtimeError.value = '';
  };

  const testRuntimePath = async () => {
    settingsTesting.value = true;
    runtimeError.value = '';
    runtimeTestResult.value = null;
    try {
      runtimeTestResult.value = await backend.testLlamaCppRuntimePath(runtimePathInput.value.trim());
    } catch (error: any) {
      runtimeError.value = error?.message || 'Failed to test llama-server path.';
    } finally {
      settingsTesting.value = false;
    }
  };

  const saveRuntimeSettings = async () => {
    settingsSaving.value = true;
    runtimeError.value = '';
    runtimeTestResult.value = null;
    try {
      runtimePathInput.value = runtimePathInput.value.trim();
      runtimeSettings.value = await backend.updateLlamaCppRuntimeSettings(runtimePathInput.value);
    } catch (error: any) {
      runtimeError.value = error?.message || 'Failed to save llama.cpp runtime settings.';
    } finally {
      settingsSaving.value = false;
    }
  };

  const downloadRuntime = async () => {
    isDownloadingRuntime.value = true;
    isDownloadSuccess.value = false;
    runtimeDownloadError.value = '';
    runtimeDownloadProgress.value = { stage: 'Starting download…', downloaded: 0, total: 0 };
    try {
      await backend.downloadLlamaCppRuntime();
      isDownloadSuccess.value = true;
      await refresh();
    } catch (error: any) {
      runtimeDownloadError.value = error?.message || 'Failed to download llama.cpp runtime.';
    } finally {
      isDownloadingRuntime.value = false;
    }
  };

  onMounted(() => {
    refresh();
    unsubscribeProgress = onBackendEvent('llamacpp_runtime_download_progress', (data: any) => {
      runtimeDownloadProgress.value = data;
    });
  });

  onUnmounted(() => {
    unsubscribeProgress?.();
    unsubscribeProgress = null;
  });

  return {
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
  };
}
