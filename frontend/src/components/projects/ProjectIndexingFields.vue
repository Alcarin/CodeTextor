<script setup lang="ts">
import { Ban, CheckCircle2, Folder, FolderTree, Plus, Settings2, X } from '@lucide/vue';
import { ref } from 'vue';
import type { EmbeddingModelInfo } from '../../types';
import { UiButton, UiFormField, UiInput, UiSwitch } from '../ui';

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
}>();

const newExcludePattern = ref('');

function handleAddExclude() {
  if (!newExcludePattern.value.trim()) return;
  emit('addExclude', newExcludePattern.value);
  newExcludePattern.value = '';
}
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

    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
      <UiFormField
        label="Embedding Model"
        for-id="embedding-model"
        hint="Determines vector dimensions and semantic quality."
      >
        <select
          id="embedding-model"
          v-model="selectedEmbeddingModelId"
          :disabled="isSaving || isLoadingModels"
          class="h-9 w-full rounded-sm border border-border-default bg-surface-input px-3 text-sm text-text-primary focus:border-accent focus:outline-none focus:ring-2 focus:ring-accent-subtle disabled:opacity-50"
        >
          <option v-if="!isLoadingModels && embeddingModels.length === 0" value="">
            No models available
          </option>
          <option v-for="model in embeddingModels" :key="model.id" :value="model.id">
            {{ model.displayName }} ({{ model.dimension }}d)
          </option>
        </select>
      </UiFormField>

      <UiFormField
        label="Continuous Indexing"
        :hint="
          continuousIndexing
            ? 'Enabled — files indexed automatically'
            : 'Disabled — manual indexing only'
        "
      >
        <div class="flex h-9 items-center">
          <UiSwitch
            v-model="continuousIndexing"
            :disabled="isSaving"
            aria-label="Continuous Indexing"
          />
        </div>
      </UiFormField>
    </div>
  </section>

  <section class="rounded-md border border-border-subtle bg-surface-sidebar/50 p-4 lg:col-span-2">
    <div class="mb-3 border-b border-border-subtle pb-2.5">
      <div class="flex items-center gap-2">
        <FolderTree class="h-4 w-4 text-accent-hover" aria-hidden="true" />
        <h4 class="text-sm font-semibold text-text-primary">Indexing Scope</h4>
      </div>
      <p class="mt-0.5 text-xs text-text-secondary">
        Define which folders and patterns to include or exclude from the semantic index.
      </p>
    </div>

    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
      <div class="flex flex-col gap-2">
        <div class="flex items-center justify-between">
          <span class="inline-flex items-center gap-1.5 text-xs font-medium text-text-secondary">
            <CheckCircle2 class="h-3.5 w-3.5 text-success-text" aria-hidden="true" />
            Include Folders
          </span>
          <UiButton variant="ghost" size="xs" @click="emit('browseInclude')">
            <Plus class="h-3.5 w-3.5" aria-hidden="true" />
            Add Folder
          </UiButton>
        </div>

        <div class="flex max-h-36 flex-col gap-1 overflow-y-auto rounded-sm border border-border-subtle bg-surface-input p-2">
          <div
            v-for="(path, index) in includePaths"
            :key="`${path}-${index}`"
            class="path-item flex items-center justify-between gap-2 rounded-xs bg-surface-panel px-2 py-1 text-xs"
          >
            <span class="flex min-w-0 items-center gap-1.5 font-mono text-text-primary" :title="path">
              <Folder class="h-3.5 w-3.5 shrink-0 text-text-muted" aria-hidden="true" />
              <span class="truncate">{{ path }}</span>
            </span>
            <button
              type="button"
              aria-label="Remove include path"
              class="text-text-muted transition-colors hover:text-danger-text cursor-pointer"
              @click="emit('removeInclude', index)"
            >
              <X class="h-3.5 w-3.5" aria-hidden="true" />
            </button>
          </div>
          <p v-if="includePaths.length === 0" class="py-2 text-center text-xs text-text-muted">
            No folders included
          </p>
        </div>
      </div>

      <div class="flex flex-col gap-2">
        <div class="flex items-center justify-between">
          <span class="inline-flex items-center gap-1.5 text-xs font-medium text-text-secondary">
            <Ban class="h-3.5 w-3.5 text-danger-text" aria-hidden="true" />
            Exclude Patterns
          </span>
        </div>

        <div class="flex items-center gap-1.5">
          <UiInput
            id="exclude-pattern-input"
            v-model="newExcludePattern"
            aria-label="New exclude pattern"
            placeholder="e.g. *.log, dist/**"
            class="h-8 text-xs font-mono"
            @keydown.enter.prevent="handleAddExclude"
          />
          <UiButton variant="secondary" size="sm" @click="handleAddExclude">
            <Plus class="h-3.5 w-3.5" aria-hidden="true" />
            Add
          </UiButton>
        </div>

        <div class="flex max-h-28 flex-col gap-1 overflow-y-auto rounded-sm border border-border-subtle bg-surface-input p-2">
          <div
            v-for="(pattern, index) in excludePatterns"
            :key="`${pattern}-${index}`"
            class="path-item flex items-center justify-between gap-2 rounded-xs bg-danger-subtle/50 px-2 py-1 text-xs"
          >
            <span class="truncate font-mono text-text-primary" :title="pattern">{{ pattern }}</span>
            <button
              type="button"
              aria-label="Remove exclude pattern"
              class="text-text-muted transition-colors hover:text-danger-text cursor-pointer"
              @click="emit('removeExclude', index)"
            >
              <X class="h-3.5 w-3.5" aria-hidden="true" />
            </button>
          </div>
          <p v-if="excludePatterns.length === 0" class="py-2 text-center text-xs text-text-muted">
            No exclusions defined
          </p>
        </div>
      </div>
    </div>

    <div class="mt-4 flex flex-wrap items-center gap-5 border-t border-border-subtle pt-3 text-xs text-text-secondary">
      <label class="inline-flex cursor-pointer items-center gap-2">
        <input v-model="autoExcludeHidden" type="checkbox" class="accent-accent" />
        <span>Exclude hidden files and folders <code class="font-mono text-text-primary">.*</code></span>
      </label>
      <label class="inline-flex cursor-pointer items-center gap-2">
        <input v-model="useGitIgnore" type="checkbox" class="accent-accent" />
        <span>Respect <code class="font-mono text-text-primary">.gitignore</code> patterns</span>
      </label>
    </div>
  </section>
</template>
