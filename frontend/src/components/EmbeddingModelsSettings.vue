<script setup lang="ts">
import { Plus, X } from '@lucide/vue';
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
import { onBackendEvent } from '../api/events';
import { backend } from '../api/backend';
import { EMBEDDING_DOWNLOAD_PROGRESS_EVENT } from '../constants/events';
import { resolveEmbeddingEngine } from '../lib/embeddingEngine';
import type { EmbeddingModelInfo } from '../types';
import EmbeddingModelForm, { type CustomModelFormData } from './embedding/EmbeddingModelForm.vue';
import EmbeddingModelRow from './embedding/EmbeddingModelRow.vue';
import EngineIcon from './embedding/EngineIcon.vue';
import { UiAlert, UiButton, UiCard, UiEmptyState, UiSpinner } from './ui';

interface EmbeddingDownloadProgressPayload {
  modelId: string;
  stage: string;
  downloaded: number;
  total: number;
}

const props = defineProps<{
  backendFilter?: 'llamacpp' | 'onnx';
}>();

const isLlamaCppModel = (model: EmbeddingModelInfo) => resolveEmbeddingEngine(model.backend, model.sourceType) === 'llamacpp';

const filterMeta = {
  llamacpp: {
    title: 'llama.cpp Models (GGUF)',
    description: 'Download or register quantized GGUF embedding models executed by the llama-server sidecar.',
    empty: 'No llama.cpp models configured',
  },
  onnx: {
    title: 'ONNX & FastEmbed Models',
    description: 'Download or register ONNX and FastEmbed models executed locally by ONNX Runtime.',
    empty: 'No ONNX models configured',
  },
  all: {
    title: 'Embedding Models',
    description: 'Manage available embedding models, download missing weights, or register custom models for all projects.',
    empty: 'No embedding models configured',
  },
} as const;

const filteredModels = computed(() =>
  !props.backendFilter
    ? models.value
    : models.value.filter((m) => (props.backendFilter === 'llamacpp' ? isLlamaCppModel(m) : !isLlamaCppModel(m)))
);
const meta = computed(() => filterMeta[props.backendFilter ?? 'all']);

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
        <h4 class="flex items-center gap-2.5 text-sm font-semibold text-text-primary">
          <span v-if="backendFilter" class="flex h-7 w-7 shrink-0 items-center justify-center rounded-md border border-border-subtle bg-surface-sidebar text-text-secondary">
            <EngineIcon :engine="backendFilter" class="h-4 w-4" />
          </span>
          <span>{{ meta.title }}</span>
        </h4>
        <UiButton variant="secondary" size="sm" :disabled="isSaving" @click="toggleAddForm">
          <X v-if="showAddForm" class="h-3.5 w-3.5" aria-hidden="true" />
          <Plus v-else class="h-3.5 w-3.5" aria-hidden="true" />
          <span>{{ showAddForm ? 'Close form' : 'Add custom model' }}</span>
        </UiButton>
      </div>
    </template>

    <div class="space-y-3.5">
      <p class="text-xs text-text-secondary">{{ meta.description }}</p>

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

      <UiEmptyState v-else-if="filteredModels.length === 0" :title="meta.empty" compact />

      <div v-else tabindex="0" role="region" :aria-label="meta.title" class="@container overflow-x-auto rounded-sm border border-border-subtle bg-surface-panel">
        <table class="w-full border-collapse text-left text-xs">
          <thead>
            <tr class="border-b border-border-subtle bg-surface-sidebar text-[11px] font-semibold uppercase tracking-wider text-text-muted">
              <th class="px-2.5 py-2 @[760px]:px-3">Model</th>
              <th class="hidden px-2.5 py-2 @[1020px]:table-cell @[760px]:px-3">Description</th>
              <th class="px-2.5 py-2 @[760px]:px-3">Language</th>
              <th class="px-2.5 py-2 @[760px]:px-3">Dim</th>
              <th class="hidden px-2.5 py-2 @[780px]:table-cell @[760px]:px-3">Context</th>
              <th class="hidden px-2.5 py-2 @[700px]:table-cell @[760px]:px-3">Disk</th>
              <th class="px-2.5 py-2 @[760px]:px-3">RAM</th>
              <th class="hidden px-2.5 py-2 @[940px]:table-cell @[760px]:px-3">Latency</th>
              <th class="hidden px-2.5 py-2 @[860px]:table-cell @[760px]:px-3">Quality</th>
              <th class="px-2.5 py-2 text-right @[760px]:px-3">Status</th>
            </tr>
          </thead>
          <tbody>
            <EmbeddingModelRow
              v-for="model in filteredModels"
              :key="model.id"
              :model="model"
              :is-downloading="downloadingModelId === model.id"
              :any-downloading="Boolean(downloadingModelId)"
              :download-stage="downloadStage"
              :download-percent="downloadPercent"
              :download-has-total="downloadHasTotal"
              @download="downloadModel"
            />
          </tbody>
        </table>
      </div>
    </div>
  </UiCard>
</template>
