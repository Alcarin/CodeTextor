import { computed, onMounted, onUnmounted, ref } from 'vue';
import { EventsOn } from '../../wailsjs/runtime/runtime';
import { backend } from '../api/backend';
import type { ONNXRuntimeSettings, ONNXRuntimeTestResult } from '../types';

export function useOnnxRuntimeSettings() {
  const runtimeSettings = ref<ONNXRuntimeSettings | null>(null);
  const runtimePathInput = ref('');
  const runtimeTestResult = ref<ONNXRuntimeTestResult | null>(null);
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
    if (ua.includes('win')) return 'C:\\path\\to\\onnxruntime.dll';
    if (ua.includes('mac')) return '/usr/local/lib/libonnxruntime.dylib';
    return '/usr/lib/libonnxruntime.so';
  });

  const runtimeStatus = computed(() => {
    const s = runtimeSettings.value;
    if (!s) return 'Unknown';
    if (!s.runtimeAvailable) return 'Runtime unavailable';
    let label = 'Runtime ready';
    if (s.activeExecutionProvider && s.activeExecutionProvider !== 'CPU') {
      label += ` (${s.activeExecutionProvider} GPU)`;
    } else if (s.activeExecutionProvider === 'CPU') {
      label += ' (CPU)';
    }
    if (s.requiresRestart) label += ' · restart required';
    return label;
  });

  const statusVariant = computed<'neutral' | 'danger' | 'warning' | 'success'>(() => {
    const s = runtimeSettings.value;
    if (!s) return 'neutral';
    if (!s.runtimeAvailable) return 'danger';
    return s.requiresRestart ? 'warning' : 'success';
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
      const settings = await backend.getONNXRuntimeSettings();
      runtimeSettings.value = settings;
      runtimePathInput.value = settings.sharedLibraryPath || '';
    } catch (error: any) {
      runtimeError.value = error?.message || 'Unable to load ONNX runtime settings.';
    } finally {
      settingsLoading.value = false;
    }
  };

  const browseRuntimePath = async () => {
    filePickerLoading.value = true;
    runtimeError.value = '';
    try {
      const selected = await backend.selectFile(
        'Select ONNX runtime shared library',
        runtimePathInput.value || runtimeSettings.value?.sharedLibraryPath || '',
        '*.so;*.dylib;*.dll'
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
      runtimeTestResult.value = await backend.testONNXRuntimePath(runtimePathInput.value.trim());
    } catch (error: any) {
      runtimeError.value = error?.message || 'Failed to test runtime path.';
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
      runtimeSettings.value = await backend.updateONNXRuntimeSettings(runtimePathInput.value);
    } catch (error: any) {
      runtimeError.value = error?.message || 'Failed to save runtime settings.';
    } finally {
      settingsSaving.value = false;
    }
  };

  const downloadRuntime = async () => {
    isDownloadingRuntime.value = true;
    runtimeDownloadError.value = '';
    runtimeDownloadProgress.value = null;
    try {
      await backend.DownloadONNXRuntime();
      await refresh();
      isDownloadSuccess.value = true;
    } catch (err: any) {
      runtimeDownloadError.value = err?.message || 'Download failed.';
    } finally {
      isDownloadingRuntime.value = false;
    }
  };

  onMounted(() => {
    refresh();
    unsubscribeProgress = EventsOn('runtime_download_progress', (p: any) => {
      runtimeDownloadProgress.value = p;
    });
  });

  onUnmounted(() => {
    unsubscribeProgress?.();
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
