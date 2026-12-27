<script setup lang="ts">
import { Settings2 } from '@lucide/vue';
import type { EmbeddingModelInfo } from '../../types';
import { UiAlert, UiBadge, UiButton, UiFormField, UiSwitch } from '../ui';
import EmbeddingModelSelect from './EmbeddingModelSelect.vue';
import ProjectScopeSection from './ProjectScopeSection.vue';

defineProps<{
  embeddingModels: EmbeddingModelInfo[];
  isLoadingModels: boolean;
  isSaving: boolean;
}>();

const selectedEmbeddingModelId = defineModel<string>('embeddingModel', { required: true });
const continuousIndexing = defineModel<boolean>('continuousIndexing', { required: true });
const includePaths = defineModel<string[]>('includePaths', { required: true });
const excludePatterns = defineModel<string[]>('excludePatterns', { required: true });
const autoExcludeHidden = defineModel<boolean>('autoExcludeHidden', { required: true });
const useGitIgnore = defineModel<boolean>('useGitIgnore', { required: true });

const emit = defineEmits<{
  browseInclude: [];
  removeInclude: [index: number];
  addExclude: [pattern: string];
  removeExclude: [index: number];
  openSettings: [];
}>();
</script>

<template>
  <section class="rounded-md border border-border-subtle bg-surface-sidebar/50 p-4">
    <div class="mb-3 border-b border-border-subtle pb-2.5">
      <div class="flex items-center gap-2">
        <Settings2 class="h-4 w-4 text-accent-hover" aria-hidden="true" />
        <h4 class="text-sm font-semibold text-text-primary">Indexing Configuration</h4>
      </div>
      <p class="mt-0.5 text-xs text-text-secondary">
        Configure the embedding model and automatic indexing behavior.
      </p>
    </div>

    <div class="flex flex-col gap-4">
      <UiFormField
        label="Embedding Model"
        for-id="embedding-model"
        hint="Determines vector dimensions and semantic quality."
      >
        <EmbeddingModelSelect
          id="embedding-model"
          v-model="selectedEmbeddingModelId"
          :models="embeddingModels"
          :is-loading="isLoadingModels"
          :disabled="isSaving"
        />
        <UiAlert v-if="!isLoadingModels && embeddingModels.length === 0" variant="warning" class="mt-2">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <span>
              No embedding models are downloaded yet. Open General Settings to download at least one model.
            </span>
            <UiButton variant="secondary" size="xs" @click="emit('openSettings')">
              Open Settings
            </UiButton>
          </div>
        </UiAlert>
      </UiFormField>

      <UiFormField
        label="Continuous Indexing"
        for-id="continuous-indexing"
      >
        <div
          class="flex items-start justify-between gap-3 rounded-sm border border-border-subtle bg-surface-input px-3 py-2.5"
        >
          <div class="space-y-1">
            <div class="flex items-center gap-2">
              <label
                for="continuous-indexing"
                class="cursor-pointer text-xs font-medium text-text-primary"
              >
                Watch files automatically
              </label>
              <UiBadge :variant="continuousIndexing ? 'success' : 'neutral'" size="sm">
                {{ continuousIndexing ? 'On' : 'Off' }}
              </UiBadge>
            </div>
            <p class="text-[11px] leading-relaxed text-text-muted">
              {{
                continuousIndexing
                  ? 'Watches included folders in the background and re-indexes changed files automatically (also on app startup). Save changes to persist.'
                  : 'Background file watching is disabled. Run indexing or reindexing manually from the Indexing view. Save changes to persist.'
              }}
            </p>
          </div>
          <UiSwitch
            id="continuous-indexing"
            v-model="continuousIndexing"
            :disabled="isSaving"
            aria-label="Continuous Indexing"
            class="mt-0.5 shrink-0"
          />
        </div>
      </UiFormField>
    </div>
  </section>

  <ProjectScopeSection
    v-model:include-paths="includePaths"
    v-model:exclude-patterns="excludePatterns"
    v-model:auto-exclude-hidden="autoExcludeHidden"
    v-model:use-git-ignore="useGitIgnore"
    :is-saving="isSaving"
    @browse-include="emit('browseInclude')"
    @remove-include="emit('removeInclude', $event)"
    @add-exclude="emit('addExclude', $event)"
    @remove-exclude="emit('removeExclude', $event)"
  />
</template>
