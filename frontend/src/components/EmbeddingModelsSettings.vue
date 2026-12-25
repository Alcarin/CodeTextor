<!--
  File: components/EmbeddingModelsSettings.vue
  Purpose: App-level settings card for managing embedding models (catalog, downloads, and custom models).
  Author: CodeTextor project
-->

<script setup lang="ts">
import { ref, reactive, onMounted, onBeforeUnmount } from 'vue';
import { backend } from '../api/backend';
import type { EmbeddingModelInfo } from '../types';
import { EventsOn } from '../../wailsjs/runtime/runtime';
import { EMBEDDING_DOWNLOAD_PROGRESS_EVENT } from '../constants/events';

interface EmbeddingDownloadProgressPayload {
  modelId: string;
  stage: string;
  downloaded: number;
  total: number;
}

interface CustomModelFormData {
  id: string;
  displayName: string;
  description: string;
  dimension: number;
  diskSizeMB: number;
  ramMB: number;
  cpuLatencyMs: number;
  isMultilingual: boolean;
  codeQuality: string;
  notes: string;
  sourceType: string;
  sourceUri: string;
  license: string;
  codeFocus: string;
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

const customModelForm = reactive<CustomModelFormData>({
  id: '',
  displayName: '',
  description: '',
  dimension: 384,
  diskSizeMB: 0,
  ramMB: 0,
  cpuLatencyMs: 0,
  isMultilingual: false,
  codeQuality: 'good',
  notes: '',
  sourceType: 'custom',
  sourceUri: '',
  license: '',
  codeFocus: 'general',
});

const resetCustomModelForm = () => {
  customModelForm.id = '';
  customModelForm.displayName = '';
  customModelForm.description = '';
  customModelForm.dimension = 384;
  customModelForm.diskSizeMB = 0;
  customModelForm.ramMB = 0;
  customModelForm.cpuLatencyMs = 0;
  customModelForm.isMultilingual = false;
  customModelForm.codeQuality = 'good';
  customModelForm.notes = '';
  customModelForm.sourceType = 'custom';
  customModelForm.sourceUri = '';
  customModelForm.license = '';
  customModelForm.codeFocus = 'general';
};

const statusLabel = (status?: string) => {
  switch (status) {
    case 'ready':
      return 'Ready';
    case 'downloading':
      return 'Downloading…';
    case 'error':
      return 'Error';
    case 'missing':
      return 'Missing';
    default:
      return 'Pending';
  }
};

const statusClass = (status?: string) => {
  switch (status) {
    case 'ready':
      return 'chip-ok';
    case 'downloading':
      return 'chip-warn';
    case 'error':
    case 'missing':
      return 'chip-err';
    default:
      return 'chip-muted';
  }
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
  if (showAddForm.value) {
    resetCustomModelForm();
    errorMessage.value = '';
  }
};

const cancelAddForm = () => {
  if (isSaving.value) return;
  showAddForm.value = false;
};

const saveCustomModel = async () => {
  if (!customModelForm.displayName.trim()) {
    errorMessage.value = 'Please provide a display name for the model.';
    return;
  }
  if (!customModelForm.dimension || customModelForm.dimension <= 0) {
    errorMessage.value = 'Dimension must be greater than zero.';
    return;
  }

  isSaving.value = true;
  errorMessage.value = '';
  try {
    const payload = {
      id: customModelForm.id.trim(),
      displayName: customModelForm.displayName.trim(),
      description: customModelForm.description.trim(),
      dimension: customModelForm.dimension,
      diskSizeBytes: Math.round((customModelForm.diskSizeMB || 0) * 1024 * 1024),
      ramRequirementBytes: Math.round((customModelForm.ramMB || 0) * 1024 * 1024),
      cpuLatencyMs: customModelForm.cpuLatencyMs || undefined,
      isMultilingual: customModelForm.isMultilingual,
      codeQuality: customModelForm.codeQuality,
      notes: customModelForm.notes.trim(),
      sourceType: customModelForm.sourceType || 'custom',
      sourceUri: customModelForm.sourceUri.trim(),
      license: customModelForm.license.trim(),
      downloadStatus: 'pending',
      codeFocus: customModelForm.codeFocus,
    } as EmbeddingModelInfo;

    await backend.saveEmbeddingModel(payload);
    await loadModels();
    showAddForm.value = false;
    resetCustomModelForm();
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
  downloadEventOff = EventsOn(EMBEDDING_DOWNLOAD_PROGRESS_EVENT, (payload: EmbeddingDownloadProgressPayload) => {
    if (!payload || !payload.modelId) return;
    if (downloadingModelId.value && payload.modelId !== downloadingModelId.value) return;

    downloadingModelId.value = payload.modelId;
    downloadStage.value = payload.stage || 'Downloading…';
    if (payload.total > 0) {
      downloadHasTotal.value = true;
      downloadPercent.value = Math.min(100, Math.round((payload.downloaded / payload.total) * 100));
    } else {
      downloadHasTotal.value = false;
    }
  });

  await loadModels();
});

onBeforeUnmount(() => {
  if (downloadEventOff) {
    downloadEventOff();
    downloadEventOff = null;
  }
});
</script>

<template>
  <section class="settings-card embedding-models-settings">
    <div class="card-header">
      <div>
        <p class="modal-eyebrow">Models catalog</p>
        <h4>Embedding Models</h4>
      </div>
      <button type="button" class="btn btn-secondary btn-sm" @click="toggleAddForm" :disabled="isSaving">
        {{ showAddForm ? 'Close form' : 'Add custom model' }}
      </button>
    </div>

    <p class="card-description">
      Manage available embedding models, download missing weights, or register custom models for all projects.
    </p>

    <div v-if="errorMessage" class="alert alert-error">
      {{ errorMessage }}
    </div>

    <form v-if="showAddForm" class="custom-model-form" @submit.prevent="saveCustomModel">
      <div class="form-grid">
        <label class="form-field">
          <span>Display name *</span>
          <input v-model="customModelForm.displayName" type="text" placeholder="Model name" required />
        </label>
        <label class="form-field">
          <span>Model ID / slug</span>
          <input v-model="customModelForm.id" type="text" placeholder="hf-org/model" />
        </label>
        <label class="form-field">
          <span>Dimension *</span>
          <input v-model.number="customModelForm.dimension" type="number" min="1" required />
        </label>
        <label class="form-field">
          <span>Disk size (MB)</span>
          <input v-model.number="customModelForm.diskSizeMB" type="number" min="0" step="1" />
        </label>
        <label class="form-field">
          <span>RAM (MB)</span>
          <input v-model.number="customModelForm.ramMB" type="number" min="0" step="1" />
        </label>
        <label class="form-field">
          <span>Latency (ms @512 tok)</span>
          <input v-model.number="customModelForm.cpuLatencyMs" type="number" min="0" step="1" />
        </label>
        <label class="form-field">
          <span>Code quality</span>
          <select v-model="customModelForm.codeQuality">
            <option value="excellent">Excellent</option>
            <option value="great">Great</option>
            <option value="good">Good</option>
            <option value="fair">Fair</option>
          </select>
        </label>
        <label class="form-field">
          <span>Code focus</span>
          <select v-model="customModelForm.codeFocus">
            <option value="general">General</option>
            <option value="code">Code</option>
            <option value="docs">Docs</option>
          </select>
        </label>
        <label class="form-field">
          <span>Source type</span>
          <select v-model="customModelForm.sourceType">
            <option value="huggingface">Hugging Face</option>
            <option value="onnx">ONNX</option>
            <option value="custom">Custom</option>
          </select>
        </label>
        <label class="form-field">
          <span>Source URL / path</span>
          <input v-model="customModelForm.sourceUri" type="text" placeholder="https://huggingface.co/..." />
        </label>
        <label class="form-field">
          <span>License</span>
          <input v-model="customModelForm.license" type="text" placeholder="Apache-2.0" />
        </label>
        <label class="form-field checkbox-field">
          <input type="checkbox" v-model="customModelForm.isMultilingual" />
          <span>Multilingual</span>
        </label>
      </div>

      <label class="form-field">
        <span>Notes</span>
        <textarea v-model="customModelForm.notes" rows="2" placeholder="Optional notes"></textarea>
      </label>

      <div class="form-actions">
        <button type="button" class="btn btn-ghost btn-sm" @click="cancelAddForm" :disabled="isSaving">
          Cancel
        </button>
        <button type="submit" class="btn btn-primary btn-sm" :disabled="isSaving">
          {{ isSaving ? 'Saving…' : 'Save model' }}
        </button>
      </div>
    </form>

    <div v-if="isLoading" class="models-loading">Loading embedding models…</div>

    <div v-else-if="models.length === 0" class="models-empty">
      No embedding models configured.
    </div>

    <ul v-else class="models-list">
      <li v-for="model in models" :key="model.id" class="model-item">
        <div class="model-info">
          <div class="model-title-row">
            <strong>{{ model.displayName || model.id }}</strong>
            <span class="model-meta">{{ model.dimension }}d</span>
            <span v-if="model.backend" class="model-meta">{{ model.backend }}</span>
            <span :class="['status-chip', statusClass(model.downloadStatus)]">
              {{ downloadingModelId === model.id ? 'Downloading…' : statusLabel(model.downloadStatus) }}
            </span>
          </div>
          <div class="model-id">{{ model.id }}</div>
          <div v-if="downloadingModelId === model.id" class="download-progress">
            <span class="download-stage">{{ downloadStage || 'Downloading…' }}</span>
            <div class="progress-bar-track">
              <div
                class="progress-bar-fill"
                :style="{ width: downloadHasTotal ? downloadPercent + '%' : '100%' }"
                :class="{ indeterminate: !downloadHasTotal }"
              ></div>
            </div>
            <span v-if="downloadHasTotal" class="download-percent">{{ downloadPercent }}%</span>
          </div>
        </div>

        <button
          v-if="model.downloadStatus !== 'ready'"
          type="button"
          class="btn btn-secondary btn-sm"
          :disabled="!!downloadingModelId"
          @click="downloadModel(model.id)"
        >
          {{ downloadingModelId === model.id ? 'Downloading…' : 'Download' }}
        </button>
      </li>
    </ul>
  </section>
</template>

<style scoped>
.embedding-models-settings {
  grid-column: 1 / -1;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 1rem;
  margin-bottom: 0.5rem;
}

.card-header h4 {
  margin: 0.15rem 0 0 0;
  color: #f3f3f3;
  font-size: 1.05rem;
}

.modal-eyebrow {
  margin: 0;
  font-size: 0.72rem;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: #8f96a3;
}

.card-description {
  margin: 0 0 1rem 0;
  color: #9da3ae;
  font-size: 0.875rem;
}

.alert-error {
  background: rgba(244, 67, 54, 0.14);
  border: 1px solid rgba(244, 67, 54, 0.45);
  color: #f8b4b4;
  border-radius: 6px;
  padding: 0.6rem 0.85rem;
  margin-bottom: 0.9rem;
  font-size: 0.85rem;
}

.custom-model-form {
  background: #1e1e1f;
  border: 1px solid #3c3c40;
  border-radius: 6px;
  padding: 1rem;
  margin-bottom: 1rem;
  display: flex;
  flex-direction: column;
  gap: 0.85rem;
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 0.75rem;
}

.form-field {
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
  font-size: 0.82rem;
  color: #c7ccd4;
}

.form-field input,
.form-field select,
.form-field textarea {
  background: #121213;
  border: 1px solid #3e3e42;
  color: #e5e7eb;
  border-radius: 5px;
  padding: 0.45rem 0.6rem;
  font-size: 0.85rem;
}

.checkbox-field {
  flex-direction: row;
  align-items: center;
  gap: 0.5rem;
  margin-top: 1.25rem;
}

.form-actions {
  display: flex;
  justify-content: flex-end;
  gap: 0.5rem;
}

.models-loading,
.models-empty {
  color: #9da3ae;
  font-size: 0.875rem;
  padding: 0.5rem 0;
}

.models-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 0.6rem;
}

.model-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 1rem;
  padding: 0.75rem 0.9rem;
  background: #1e1e1f;
  border: 1px solid #35353a;
  border-radius: 6px;
}

.model-info {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.model-title-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.5rem;
  color: #f3f3f3;
  font-size: 0.9rem;
}

.model-meta {
  color: #9da3ae;
  font-size: 0.78rem;
}

.model-id {
  color: #858585;
  font-size: 0.78rem;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}

.status-chip {
  font-size: 0.72rem;
  padding: 0.12rem 0.45rem;
  border-radius: 999px;
  font-weight: 500;
}

.chip-ok {
  background: rgba(34, 197, 94, 0.18);
  color: #86efac;
}

.chip-warn {
  background: rgba(234, 179, 8, 0.18);
  color: #fde047;
}

.chip-err {
  background: rgba(239, 68, 68, 0.18);
  color: #fca5a5;
}

.chip-muted {
  background: rgba(148, 163, 184, 0.16);
  color: #cbd5e1;
}

.download-progress {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  margin-top: 0.3rem;
  font-size: 0.78rem;
  color: #b4b9c4;
}

.progress-bar-track {
  flex: 1;
  height: 6px;
  background: #2f2f33;
  border-radius: 999px;
  overflow: hidden;
}

.progress-bar-fill {
  height: 100%;
  background: #0e74bc;
  transition: width 0.2s ease;
}

.progress-bar-fill.indeterminate {
  opacity: 0.7;
}

.btn {
  border: 1px solid transparent;
  border-radius: 5px;
  cursor: pointer;
  font-weight: 500;
}

.btn:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.btn-sm {
  padding: 0.35rem 0.75rem;
  font-size: 0.8rem;
}

.btn-primary {
  background: #0e74bc;
  color: #ffffff;
}

.btn-secondary {
  background: #333338;
  border-color: #4a4a52;
  color: #e5e7eb;
}

.btn-ghost {
  background: transparent;
  border-color: #4a4a52;
  color: #c7ccd4;
}
</style>
