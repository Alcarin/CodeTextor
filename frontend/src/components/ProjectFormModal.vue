<script setup lang="ts">
import { toRef } from 'vue';
import { useProjectForm } from '../composables/useProjectForm';
import type { Project } from '../types';
import ProjectBasicFields from './projects/ProjectBasicFields.vue';
import ProjectIndexingFields from './projects/ProjectIndexingFields.vue';
import { UiButton, UiModal } from './ui';

const props = defineProps<{
  project?: Project | null;
}>();

const emit = defineEmits<{
  save: [project: Project];
  cancel: [];
}>();

const {
  projectName,
  projectSlug,
  projectDescription,
  projectRootFolder,
  isSaving,
  continuousIndexing,
  selectedEmbeddingModelId,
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
} = useProjectForm(toRef(props, 'project'));

async function handleSubmit() {
  const saved = await saveProject();
  if (saved) {
    emit('save', saved);
  }
}
</script>

<template>
  <UiModal
    :open="true"
    :title="isEditMode ? 'Project Settings' : 'Create New Project'"
    :eyebrow="isEditMode ? 'Configuration' : 'New Workspace'"
    size="lg"
    @close="emit('cancel')"
  >
    <div class="space-y-4">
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
      />
    </div>

    <template #footer>
      <UiButton variant="secondary" :disabled="isSaving" @click="emit('cancel')">
        Cancel
      </UiButton>
      <UiButton
        variant="success"
        :disabled="!projectName"
        :loading="isSaving"
        @click="handleSubmit"
      >
        {{ isSaving ? 'Saving…' : isEditMode ? 'Save Changes' : 'Create Project' }}
      </UiButton>
    </template>
  </UiModal>
</template>
