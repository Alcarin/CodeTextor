<script setup lang="ts">
import { FolderPlus, Plus } from '@lucide/vue';
import { useStorage } from '@vueuse/core';
import { onMounted, ref } from 'vue';
import { toast } from 'vue-sonner';
import { backend } from '../api/backend';
import DeleteConfirmModal from '../components/DeleteConfirmModal.vue';
import ProjectCard from '../components/ProjectCard.vue';
import ProjectsToolbar from '../components/projects/ProjectsToolbar.vue';
import ProjectTable from '../components/ProjectTable.vue';
import { UiButton, UiEmptyState, UiSpinner } from '../components/ui';
import { useCurrentProject } from '../composables/useCurrentProject';
import { useNavigation } from '../composables/useNavigation';
import { useProjects } from '../composables/useProjects';
import type { Project } from '../types';

const { currentProject, setCurrentProject, clearCurrentProject } = useCurrentProject();
const { navigateTo, openProjectForm } = useNavigation();
const {
  projects,
  loading: isLoading,
  loaded,
  loadProjects: fetchProjects,
  removeProjectLocal,
} = useProjects();

const showDeleteConfirm = ref(false);
const projectToDelete = ref<Project | null>(null);
const viewMode = useStorage<'grid' | 'table'>('codetextor_projects_view_mode', 'grid');

const loadProjects = async (options?: { silent?: boolean; force?: boolean }) => {
  try {
    await fetchProjects(options);
  } catch (error: any) {
    toast.error(error?.message || 'Failed to load projects');
  }
};

const openCreateForm = () => {
  openProjectForm(null, 'projects');
};

const openEditForm = (project: Project) => {
  openProjectForm(project, 'projects');
};

const confirmDelete = (project: Project) => {
  projectToDelete.value = project;
  showDeleteConfirm.value = true;
};

const cancelDelete = () => {
  projectToDelete.value = null;
  showDeleteConfirm.value = false;
};

const deleteProject = async () => {
  if (!projectToDelete.value) return;
  const target = projectToDelete.value;
  try {
    await backend.deleteProject(target.id);
    removeProjectLocal(target.id);
    if (currentProject.value?.id === target.id) {
      clearCurrentProject();
    }
    toast.success(`Deleted "${target.name}"`);
    showDeleteConfirm.value = false;
    projectToDelete.value = null;
  } catch (error: any) {
    console.error('Failed to delete project:', error);
    toast.error(error?.message || 'Failed to delete project');
  }
};

const goToIndexing = async (project: Project) => {
  try {
    await setCurrentProject(project);
    navigateTo('indexing');
  } catch (error: any) {
    console.error('Failed to select project:', error);
    toast.error(error?.message || 'Failed to select project');
  }
};

onMounted(() => {
  void loadProjects({ silent: loaded.value, force: true });
});
</script>

<template>
  <div class="@container w-full space-y-5 p-6">
    <ProjectsToolbar
      v-model:view-mode="viewMode"
      :has-projects="projects.length > 0"
      @create="openCreateForm"
    />

    <div
      v-if="isLoading"
      class="flex flex-col items-center justify-center gap-3 rounded-md border border-border-subtle bg-surface-panel py-16"
    >
      <UiSpinner size="lg" label="Loading projects" />
      <p class="text-xs text-text-secondary">Loading projects…</p>
    </div>

    <div
      v-else-if="projects.length === 0"
      class="rounded-md border border-border-subtle bg-surface-panel"
    >
      <UiEmptyState
        title="No Projects Yet"
        description="Create your first project to get started with code indexing and semantic search."
      >
        <template #icon>
          <FolderPlus class="h-5 w-5" aria-hidden="true" />
        </template>
        <template #action>
          <UiButton variant="primary" @click="openCreateForm">
            <Plus class="h-4 w-4" aria-hidden="true" />
            <span>Create Your First Project</span>
          </UiButton>
        </template>
      </UiEmptyState>
    </div>

    <div v-else-if="viewMode === 'grid'" class="grid grid-cols-1 gap-4 @[640px]:grid-cols-2 @[1040px]:grid-cols-3">
      <ProjectCard
        v-for="project in projects"
        :key="project.id"
        :project="project"
        :is-active="currentProject?.id === project.id"
        @go-to-indexing="goToIndexing"
        @edit="openEditForm"
        @delete="confirmDelete"
      />
    </div>

    <ProjectTable
      v-else
      :projects="projects"
      :current-project-id="currentProject?.id"
      @go-to-indexing="goToIndexing"
      @edit="openEditForm"
      @delete="confirmDelete"
    />

    <DeleteConfirmModal
      v-if="showDeleteConfirm && projectToDelete"
      :project="projectToDelete"
      @confirm="deleteProject"
      @cancel="cancelDelete"
    />
  </div>
</template>
