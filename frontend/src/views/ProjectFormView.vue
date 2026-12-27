<script setup lang="ts">
import { computed, ref } from 'vue';
import { toast } from 'vue-sonner';
import { backend } from '../api/backend';
import ProjectBasicFields from '../components/projects/ProjectBasicFields.vue';
import ProjectIndexingFields from '../components/projects/ProjectIndexingFields.vue';
import { UiButton, UiConfirmDialog } from '../components/ui';
import { useCurrentProject } from '../composables/useCurrentProject';
import { useNavigation } from '../composables/useNavigation';
import { useProjectForm } from '../composables/useProjectForm';

const { projectFormTarget, projectFormReturnView, navigateTo, openSettings } = useNavigation();
const { currentProject, setCurrentProject } = useCurrentProject();

const {
  projectName,
  projectSlug,
  projectDescription,
  projectRootFolder,
  isSaving,
  continuousIndexing,
  selectedEmbeddingModelId,
  initialEmbeddingModelId,
  hasEmbeddingModelChanged,
  includePaths,
  excludePatterns,
  autoExcludeHidden,
  useGitIgnore,
  embeddingModels,
  isLoadingModels,
  isEditMode,
  chooseProjectRoot,
  browseIncludeFolder,
  removeIncludePath,
  addExcludePattern,
  removeExcludePattern,
  saveProject,
} = useProjectForm(projectFormTarget);

const isModelChangeConfirmOpen = ref(false);
const isReindexingAfterSave = ref(false);

const resolveModelName = (modelId: string) => {
  const model = embeddingModels.value.find((m) => m.id === modelId);
  return model?.displayName || modelId;
};

const modelChangeDescription = computed(() => {
  const previous = resolveModelName(initialEmbeddingModelId.value);
  const next = resolveModelName(selectedEmbeddingModelId.value);
  return `Changing the embedding model from "${previous}" to "${next}" requires reindexing the entire project. Existing chunks, embeddings, and symbols will be cleared and rebuilt automatically.`;
});

function handleCancel() {
  const target = projectFormReturnView.value;
  projectFormTarget.value = null;
  navigateTo(target === 'project-form' ? 'projects' : target);
}

async function performSave(triggerReindex: boolean) {
  const editing = isEditMode.value;
  const saved = await saveProject();
  if (!saved) return;

  if (editing) {
    const isCurrent = currentProject.value?.id === saved.id;
    if (isCurrent) {
      await setCurrentProject(saved);
    }

    if (triggerReindex) {
      // Close the modal and navigate immediately so synchronous backend
      // StopIndexer/ResetProjectData/GetFilePreviews do not freeze the dialog.
      isModelChangeConfirmOpen.value = false;
      isReindexingAfterSave.value = false;
      const target = isCurrent ? 'indexing' : projectFormReturnView.value;
      projectFormTarget.value = null;
      navigateTo(target === 'project-form' ? 'projects' : target);

      toast.info(`Updated "${saved.name}" — starting reindex…`);
      void backend.reindexProject(saved.id)
        .then(() => {
          toast.success(`Reindexing started for "${saved.name}"`);
        })
        .catch((error) => {
          console.error('Failed to reindex project after model change:', error);
          toast.error(
            `Updated "${saved.name}", but failed to start reindexing: ${
              error instanceof Error ? error.message : String(error)
            }`
          );
        });
      return;
    }

    toast.success(`Updated "${saved.name}"`);
    const target = projectFormReturnView.value;
    projectFormTarget.value = null;
    navigateTo(target === 'project-form' ? 'projects' : target);
  } else {
    await setCurrentProject(saved);
    toast.success(`Created "${saved.name}"`);
    projectFormTarget.value = null;
    navigateTo('indexing');
  }
}

async function handleSubmit() {
  if (hasEmbeddingModelChanged.value) {
    isModelChangeConfirmOpen.value = true;
    return;
  }
  await performSave(false);
}

async function handleConfirmModelChange() {
  await performSave(true);
}
</script>

<template>
  <div class="@container w-full space-y-6 p-6">
    <div class="flex flex-wrap items-center justify-between gap-4 border-b border-border-subtle pb-4">
      <div>
        <h1 class="text-lg font-semibold text-text-primary">
          {{ isEditMode ? 'Project Settings' : 'Create New Project' }}
        </h1>
        <p class="mt-0.5 text-xs text-text-secondary">
          {{
            isEditMode
              ? 'Update project metadata, embedding model, and indexing scope.'
              : 'Configure your workspace directory, embedding model, and indexing scope.'
          }}
        </p>
      </div>

      <div class="flex items-center gap-2">
        <UiButton variant="secondary" :disabled="isSaving" @click="handleCancel">
          Cancel
        </UiButton>
        <UiButton
          variant="primary"
          :disabled="!projectName"
          :loading="isSaving"
          @click="handleSubmit"
        >
          {{ isSaving ? 'Saving…' : isEditMode ? 'Save Changes' : 'Create Project' }}
        </UiButton>
      </div>
    </div>

    <div class="grid grid-cols-1 gap-6 @[860px]:grid-cols-2">
      <ProjectBasicFields
        v-model:name="projectName"
        v-model:slug="projectSlug"
        v-model:root-folder="projectRootFolder"
        v-model:description="projectDescription"
        :is-edit-mode="isEditMode"
        :is-saving="isSaving"
        @browse-root="chooseProjectRoot"
      />

      <ProjectIndexingFields
        v-model:embedding-model="selectedEmbeddingModelId"
        v-model:continuous-indexing="continuousIndexing"
        v-model:include-paths="includePaths"
        v-model:exclude-patterns="excludePatterns"
        v-model:auto-exclude-hidden="autoExcludeHidden"
        v-model:use-git-ignore="useGitIgnore"
        :embedding-models="embeddingModels"
        :is-loading-models="isLoadingModels"
        :is-saving="isSaving"
        @browse-include="browseIncludeFolder"
        @remove-include="removeIncludePath"
        @add-exclude="addExcludePattern"
        @remove-exclude="removeExcludePattern"
        @open-settings="openSettings('llamacpp')"
      />
    </div>

    <UiConfirmDialog
      :open="isModelChangeConfirmOpen"
      title="Change Embedding Model?"
      :description="modelChangeDescription"
      confirm-label="Confirm & Reindex"
      cancel-label="Cancel"
      variant="danger"
      :loading="isSaving || isReindexingAfterSave"
      @confirm="handleConfirmModelChange"
      @cancel="isModelChangeConfirmOpen = false"
    />
  </div>
</template>
