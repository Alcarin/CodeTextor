<script setup lang="ts">
import { toast } from 'vue-sonner';
import ProjectBasicFields from '../components/projects/ProjectBasicFields.vue';
import ProjectIndexingFields from '../components/projects/ProjectIndexingFields.vue';
import { UiButton } from '../components/ui';
import { useCurrentProject } from '../composables/useCurrentProject';
import { useNavigation } from '../composables/useNavigation';
import { useProjectForm } from '../composables/useProjectForm';

const { projectFormTarget, projectFormReturnView, navigateTo } = useNavigation();
const { currentProject, setCurrentProject } = useCurrentProject();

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
} = useProjectForm(projectFormTarget);

function handleCancel() {
  const target = projectFormReturnView.value;
  projectFormTarget.value = null;
  navigateTo(target === 'project-form' ? 'projects' : target);
}

async function handleSubmit() {
  const editing = isEditMode.value;
  const saved = await saveProject();
  if (!saved) return;

  if (editing) {
    if (currentProject.value?.id === saved.id) {
      await setCurrentProject(saved);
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
</script>

<template>
  <div class="w-full space-y-6 p-6">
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

    <div class="grid grid-cols-1 gap-6 lg:grid-cols-2">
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
  </div>
</template>
