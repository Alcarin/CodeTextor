import { onBeforeUnmount, onMounted, ref } from 'vue';
import { backend } from '../api/backend';
import { useProjects } from './useProjects';
import { onBackendEvent } from '../api/events';
import { EMBEDDING_DOWNLOAD_PROGRESS_EVENT } from '../constants/events';
import { cleanModelDisplayName } from '../lib/embeddingEngine';
import type { CustomModelFormData } from '../components/embedding/EmbeddingModelForm.vue';
import type { EmbeddingModelInfo } from '../types';

interface EmbeddingDownloadProgressPayload {
  modelId: string;
  stage: string;
  downloaded: number;
  total: number;
}

export function useEmbeddingModels() {
  const models = ref<EmbeddingModelInfo[]>([]);
  const isLoading = ref(false);
  const errorMessage = ref('');
  const showAddForm = ref(false);
  const isSaving = ref(false);
  const downloadingModelId = ref('');
  const deletingModelId = ref('');
  const downloadStage = ref('');
  const downloadPercent = ref(0);
  const downloadHasTotal = ref(false);
  const blockedDelete = ref<{ modelName: string; projects: string[] } | null>(null);
  let downloadEventOff: (() => void) | null = null;

  const closeBlockedDelete = () => {
    blockedDelete.value = null;
  };

  const loadModels = async () => {
    isLoading.value = true;
    errorMessage.value = '';
    try {
      models.value = await backend.listEmbeddingModels();
    } catch (error) {
      console.error('Failed to load embedding models:', error);
      errorMessage.value = error instanceof Error ? error.message : 'Unable to load embedding models.';
    } finally {
      isLoading.value = false;
    }
  };

  const toggleAddForm = () => {
    if (isSaving.value) return;
    showAddForm.value = !showAddForm.value;
    if (showAddForm.value) errorMessage.value = '';
  };

  const saveCustomModel = async (form: CustomModelFormData) => {
    if (!form.displayName.trim()) {
      errorMessage.value = 'Please provide a display name for the model.';
      return;
    }
    if (!form.dimension || form.dimension <= 0) {
      errorMessage.value = 'Dimension must be greater than zero.';
      return;
    }

    isSaving.value = true;
    errorMessage.value = '';
    try {
      const payload = {
        id: form.id.trim(),
        displayName: form.displayName.trim(),
        description: form.description.trim(),
        dimension: form.dimension,
        diskSizeBytes: Math.round((form.diskSizeMB || 0) * 1024 * 1024),
        ramRequirementBytes: Math.round((form.ramMB || 0) * 1024 * 1024),
        cpuLatencyMs: form.cpuLatencyMs || undefined,
        isMultilingual: form.isMultilingual,
        codeQuality: form.codeQuality,
        notes: form.notes.trim(),
        backend: form.sourceType === 'gguf' ? 'llamacpp' : undefined,
        sourceType: form.sourceType || 'custom',
        sourceUri: form.sourceUri.trim(),
        license: form.license.trim(),
        downloadStatus: 'pending',
        codeFocus: form.codeFocus,
        maxSequenceLength: form.maxSequenceLength || 512,
        queryPrefix: form.queryPrefix || '',
        passagePrefix: form.passagePrefix || '',
      } as EmbeddingModelInfo;

      await backend.saveEmbeddingModel(payload);
      await loadModels();
      showAddForm.value = false;
    } catch (error) {
      console.error('Failed to save embedding model:', error);
      errorMessage.value = error instanceof Error ? error.message : 'Failed to save embedding model.';
    } finally {
      isSaving.value = false;
    }
  };

  const downloadModel = async (modelId: string) => {
    if (downloadingModelId.value || deletingModelId.value) return;
    downloadingModelId.value = modelId;
    downloadStage.value = 'Preparing download…';
    downloadPercent.value = 0;
    downloadHasTotal.value = false;
    errorMessage.value = '';

    try {
      await backend.downloadEmbeddingModel(modelId);
      await loadModels();
    } catch (error) {
      console.error('Failed to download embedding model:', error);
      errorMessage.value = error instanceof Error ? error.message : 'Failed to download embedding model.';
    } finally {
      downloadingModelId.value = '';
      downloadStage.value = '';
      downloadPercent.value = 0;
      downloadHasTotal.value = false;
    }
  };

  const deleteModel = async (modelId: string) => {
    if (downloadingModelId.value || deletingModelId.value) return;
    deletingModelId.value = modelId;
    errorMessage.value = '';

    try {
      const { projects: cachedProjects, loaded, loadProjects } = useProjects();
      const projects = loaded.value ? cachedProjects.value : await loadProjects({ silent: true });
      const targetId = modelId.trim().toLowerCase();
      const usedBy = projects
        .filter((p) => (p.config?.embeddingModel || '').trim().toLowerCase() === targetId)
        .map((p) => p.name || p.id);

      if (usedBy.length > 0) {
        const model = models.value.find((m) => m.id === modelId);
        blockedDelete.value = {
          modelName: cleanModelDisplayName(model?.displayName, modelId),
          projects: usedBy,
        };
        return;
      }

      await backend.deleteEmbeddingModelDownload(modelId);
      await loadModels();
    } catch (error) {
      console.error('Failed to delete downloaded embedding model:', error);
      errorMessage.value = error instanceof Error ? error.message : 'Failed to delete downloaded embedding model.';
    } finally {
      deletingModelId.value = '';
    }
  };

  onMounted(async () => {
    downloadEventOff = onBackendEvent(
      EMBEDDING_DOWNLOAD_PROGRESS_EVENT,
      (payload: EmbeddingDownloadProgressPayload) => {
        if (!payload?.modelId) return;
        if (downloadingModelId.value && payload.modelId !== downloadingModelId.value) return;

        downloadingModelId.value = payload.modelId;
        downloadStage.value = payload.stage || 'Downloading…';
        if (payload.total > 0) {
          downloadHasTotal.value = true;
          downloadPercent.value = Math.min(100, Math.round((payload.downloaded / payload.total) * 100));
        } else {
          downloadHasTotal.value = false;
        }
      }
    );
    await loadModels();
  });

  onBeforeUnmount(() => {
    downloadEventOff?.();
    downloadEventOff = null;
  });

  return {
    models,
    isLoading,
    errorMessage,
    showAddForm,
    isSaving,
    downloadingModelId,
    deletingModelId,
    downloadStage,
    downloadPercent,
    downloadHasTotal,
    blockedDelete,
    closeBlockedDelete,
    toggleAddForm,
    saveCustomModel,
    downloadModel,
    deleteModel,
  };
}
