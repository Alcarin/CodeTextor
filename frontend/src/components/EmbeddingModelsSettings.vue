<script setup lang="ts">
import { Plus, X } from '@lucide/vue';
import { onBeforeUnmount, onMounted, ref } from 'vue';
import { onBackendEvent } from '../api/events';
import { backend } from '../api/backend';
import { EMBEDDING_DOWNLOAD_PROGRESS_EVENT } from '../constants/events';
import type { EmbeddingModelInfo } from '../types';
import EmbeddingModelForm, { type CustomModelFormData } from './embedding/EmbeddingModelForm.vue';
import EmbeddingModelRow from './embedding/EmbeddingModelRow.vue';
import { UiAlert, UiButton, UiCard, UiEmptyState, UiSpinner } from './ui';

interface EmbeddingDownloadProgressPayload {
  modelId: string;
  stage: string;
  downloaded: number;
  total: number;
}

const models = ref<EmbeddingModelInfo[]>([]);
const isLoading = ref(false);
const errorMessage = ref('');
const showAddForm = ref(false);
const isSaving = ref(false);
const downloadingModelId = ref('');
const downloadStage = ref('');
const downloadPercent = ref(0);
const downloadHasTotal = ref(false);
let downloadEventOff: (() => void) | null = null;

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
  if (downloadingModelId.value) return;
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
</script>

<template>
  <UiCard>
    <template #header>
      <div class="card-header flex w-full items-center justify-between gap-3">
        <div>
          <p class="text-[11px] font-semibold uppercase tracking-wider text-text-muted">
            Models catalog
          </p>
          <h4 class="text-sm font-semibold text-text-primary">Embedding Models</h4>
        </div>
        <UiButton variant="secondary" size="sm" :disabled="isSaving" @click="toggleAddForm">
          <X v-if="showAddForm" class="h-3.5 w-3.5" aria-hidden="true" />
          <Plus v-else class="h-3.5 w-3.5" aria-hidden="true" />
          <span>{{ showAddForm ? 'Close form' : 'Add custom model' }}</span>
        </UiButton>
      </div>
    </template>

    <div class="space-y-3.5">
      <p class="text-xs text-text-secondary">
        Manage available embedding models, download missing weights, or register custom models for all projects.
      </p>

      <UiAlert v-if="errorMessage" variant="danger">{{ errorMessage }}</UiAlert>

      <EmbeddingModelForm
        v-if="showAddForm"
        :is-saving="isSaving"
        @submit="saveCustomModel"
        @cancel="showAddForm = false"
      />

      <div v-if="isLoading" class="flex items-center gap-2 py-6 text-xs text-text-secondary">
        <UiSpinner size="sm" label="Loading embedding models" />
        <span>Loading embedding models…</span>
      </div>

      <UiEmptyState
        v-else-if="models.length === 0"
        title="No embedding models configured"
        compact
      />

      <ul v-else class="space-y-2">
        <EmbeddingModelRow
          v-for="model in models"
          :key="model.id"
          :model="model"
          :is-downloading="downloadingModelId === model.id"
          :any-downloading="Boolean(downloadingModelId)"
          :download-stage="downloadStage"
          :download-percent="downloadPercent"
          :download-has-total="downloadHasTotal"
          @download="downloadModel"
        />
      </ul>
    </div>
  </UiCard>
</template>
