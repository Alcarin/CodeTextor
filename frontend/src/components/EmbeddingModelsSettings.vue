<script setup lang="ts">
import { Plus, X } from '@lucide/vue';
import { computed } from 'vue';
import { useEmbeddingModels } from '../composables/useEmbeddingModels';
import { resolveEmbeddingEngine } from '../lib/embeddingEngine';
import type { EmbeddingModelInfo } from '../types';
import EmbeddingModelForm from './embedding/EmbeddingModelForm.vue';
import EmbeddingModelRow from './embedding/EmbeddingModelRow.vue';
import EngineIcon from './embedding/EngineIcon.vue';
import { UiAlert, UiButton, UiCard, UiEmptyState, UiModal, UiSpinner } from './ui';

const props = defineProps<{
  backendFilter?: 'llamacpp' | 'onnx';
}>();

const isLlamaCppModel = (model: EmbeddingModelInfo) =>
  resolveEmbeddingEngine(model.backend, model.sourceType) === 'llamacpp';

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

const {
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
} = useEmbeddingModels();

const filteredModels = computed(() =>
  !props.backendFilter
    ? models.value
    : models.value.filter((m) => (props.backendFilter === 'llamacpp' ? isLlamaCppModel(m) : !isLlamaCppModel(m)))
);
const meta = computed(() => filterMeta[props.backendFilter ?? 'all']);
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
              :is-deleting="deletingModelId === model.id"
              :any-downloading="Boolean(downloadingModelId || deletingModelId)"
              :download-stage="downloadStage"
              :download-percent="downloadPercent"
              :download-has-total="downloadHasTotal"
              @download="downloadModel"
              @delete="deleteModel"
            />
          </tbody>
        </table>
      </div>
    </div>

    <UiModal
      :open="Boolean(blockedDelete)"
      title="Cannot Delete Model"
      size="sm"
      @update:open="(open) => { if (!open) closeBlockedDelete(); }"
    >
      <div v-if="blockedDelete" class="space-y-3 text-xs text-text-secondary">
        <p>
          <strong class="font-semibold text-text-primary">{{ blockedDelete.modelName }}</strong>
          cannot be deleted because it is currently used by the following
          {{ blockedDelete.projects.length === 1 ? 'project' : 'projects' }}:
        </p>
        <ul class="list-disc space-y-1 pl-5 text-text-primary">
          <li v-for="projectName in blockedDelete.projects" :key="projectName">
            {{ projectName }}
          </li>
        </ul>
        <p>Switch those projects to another embedding model before removing this download.</p>
      </div>
      <template #footer>
        <UiButton variant="primary" size="sm" @click="closeBlockedDelete">
          Close
        </UiButton>
      </template>
    </UiModal>
  </UiCard>
</template>
