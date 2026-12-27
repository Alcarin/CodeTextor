<script setup lang="ts">
import { FolderOpen, RefreshCw, Settings2 } from '@lucide/vue';
import { ref } from 'vue';
import IndexedFilesTable from '../components/indexing/IndexedFilesTable.vue';
import IndexingProgressCard from '../components/indexing/IndexingProgressCard.vue';
import EngineIcon from '../components/embedding/EngineIcon.vue';
import { UiButton, UiCard, UiConfirmDialog, UiEmptyState } from '../components/ui';
import { useIndexingView } from '../composables/useIndexingView';
import { useNavigation } from '../composables/useNavigation';
import {
  cleanModelDisplayName,
  getEmbeddingEngineMeta,
} from '../lib/embeddingEngine';

const { navigateTo, openProjectForm, openFileInOutline, openFileInChunks } = useNavigation();
const {
  currentProject,
  progress,
  indexingEnabled,
  statsError,
  isLoadingFiles,
  searchText,
  languageFilter,
  supportedExtensions,
  sortKey,
  sortOrder,
  isIndexing,
  isReindexing,
  progressPercentage,
  hasCurrentProject,
  includePathsCount,
  excludePathsCount,
  availableLanguages,
  displayedFiles,
  toggleSort,
  toggleContinuousIndexing,
  reindexProject,
} = useIndexingView();

const isReindexConfirmOpen = ref(false);

const handleConfirmReindex = async () => {
  isReindexConfirmOpen.value = false;
  await reindexProject();
};
</script>

<template>
  <div class="w-full space-y-5 p-6">
    <template v-if="hasCurrentProject && currentProject">
      <IndexingProgressCard
        :project-name="currentProject.name"
        :progress="progress"
        :progress-percentage="progressPercentage"
        :is-indexing="isIndexing"
        :indexing-enabled="indexingEnabled"
        :stats-error="statsError"
        @toggle="toggleContinuousIndexing"
      />

      <UiCard>
        <div class="flex flex-wrap items-center justify-between gap-4">
          <div class="flex flex-wrap items-center gap-6">
            <div>
              <span class="block text-[11px] font-semibold uppercase tracking-wider text-text-muted">
                Embedding Model
              </span>
              <div class="mt-0.5 flex items-baseline gap-2 text-sm">
                <strong
                  class="inline-flex items-center gap-1.5 font-semibold text-text-primary"
                  :title="
                    currentProject.config.embeddingModelInfo
                      ? getEmbeddingEngineMeta(
                          currentProject.config.embeddingModelInfo.backend,
                          currentProject.config.embeddingModelInfo.sourceType
                        ).label
                      : undefined
                  "
                >
                  <EngineIcon
                    v-if="currentProject.config.embeddingModelInfo"
                    :backend="currentProject.config.embeddingModelInfo.backend"
                    :source-type="currentProject.config.embeddingModelInfo.sourceType"
                    class="h-4 w-4 shrink-0 text-text-muted"
                  />
                  {{
                    cleanModelDisplayName(
                      currentProject.config.embeddingModelInfo?.displayName,
                      currentProject.config.embeddingModel
                    ) || 'None'
                  }}
                </strong>
                <span class="font-mono text-xs text-text-secondary">
                  {{ currentProject.config.embeddingModelInfo?.dimension || '?' }} dimensions
                </span>
              </div>
            </div>

            <div>
              <span class="block text-[11px] font-semibold uppercase tracking-wider text-text-muted">
                Project Scope
              </span>
              <p class="mt-0.5 text-sm text-text-secondary">
                {{ includePathsCount }} folders included, {{ excludePathsCount }} excluded
              </p>
            </div>
          </div>

          <div class="summary-actions flex items-center gap-2">
            <UiButton variant="secondary" size="sm" @click="openProjectForm(currentProject, 'indexing')">
              <Settings2 class="h-3.5 w-3.5" aria-hidden="true" />
              <span>Edit Configuration</span>
            </UiButton>
            <UiButton
              variant="secondary"
              size="sm"
              :disabled="isIndexing || isReindexing"
              :loading="isReindexing"
              @click="isReindexConfirmOpen = true"
            >
              <RefreshCw class="h-3.5 w-3.5" aria-hidden="true" />
              <span>Reindex</span>
            </UiButton>
          </div>
        </div>
      </UiCard>

      <IndexedFilesTable
        v-model:search="searchText"
        v-model:language="languageFilter"
        :files="displayedFiles"
        :is-loading="isLoadingFiles"
        :available-languages="availableLanguages"
        :supported-extensions="supportedExtensions"
        :sort-key="sortKey"
        :sort-order="sortOrder"
        @sort="toggleSort"
        @open-outline="openFileInOutline"
        @open-chunks="openFileInChunks"
      />

      <UiConfirmDialog
        :open="isReindexConfirmOpen"
        title="Reindex Project?"
        description="This will clear all existing chunks, embeddings, and symbols for this project and rebuild the index from scratch."
        confirm-label="Reindex Project"
        cancel-label="Cancel"
        variant="danger"
        @confirm="handleConfirmReindex"
        @cancel="isReindexConfirmOpen = false"
      />
    </template>

    <UiCard v-else>
      <UiEmptyState
        title="No Project Selected"
        description="Go to the Projects page to create a new project or select an existing one."
      >
        <template #icon>
          <FolderOpen class="h-5 w-5" aria-hidden="true" />
        </template>
        <template #action>
          <UiButton variant="primary" @click="navigateTo('projects')">Go to Projects</UiButton>
        </template>
      </UiEmptyState>
    </UiCard>
  </div>
</template>
