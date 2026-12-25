<script setup lang="ts">
import { FolderPlus, Plus } from '@lucide/vue';
import { useStorage } from '@vueuse/core';
import { onMounted, onUnmounted, ref } from 'vue';
import { toast } from 'vue-sonner';
import { EventsOn } from '../../wailsjs/runtime/runtime';
import { backend } from '../api/backend';
import DeleteConfirmModal from '../components/DeleteConfirmModal.vue';
import ProjectCard from '../components/ProjectCard.vue';
import ProjectFormModal from '../components/ProjectFormModal.vue';
import ProjectsToolbar from '../components/projects/ProjectsToolbar.vue';
import ProjectTable from '../components/ProjectTable.vue';
import AppSettingsModal from '../components/settings/AppSettingsModal.vue';
import { UiButton, UiEmptyState, UiSpinner } from '../components/ui';
import { useCurrentProject } from '../composables/useCurrentProject';
import { useNavigation } from '../composables/useNavigation';
import type { Project } from '../types';

const { currentProject, setCurrentProject, clearCurrentProject } = useCurrentProject();
const { navigateTo } = useNavigation();

const projects = ref<Project[]>([]);
const isLoading = ref(false);
const showProjectForm = ref(false);
const showDeleteConfirm = ref(false);
const showSettingsModal = ref(false);
const projectToDelete = ref<Project | null>(null);
const projectToEdit = ref<Project | null>(null);
const viewMode = useStorage<'grid' | 'table'>('codetextor_projects_view_mode', 'grid');
let unsubscribeStatus: (() => void) | null = null;

const loadProjects = async () => {
  isLoading.value = true;
  try {
    projects.value = await backend.listProjects();
  } catch (error: any) {
    console.error('Failed to load projects:', error);
    toast.error(error?.message || 'Failed to load projects');
  } finally {
    isLoading.value = false;
  }
};

const openCreateForm = () => {
  projectToEdit.value = null;
  showProjectForm.value = true;
};

const openEditForm = (project: Project) => {
  projectToEdit.value = project;
  showProjectForm.value = true;
};

const cancelProjectForm = () => {
  showProjectForm.value = false;
  projectToEdit.value = null;
};

const handleProjectSave = async (project: Project) => {
  const index = projects.value.findIndex((p) => p.id === project.id);
  if (index !== -1) {
    projects.value[index] = project;
    toast.success(`Updated "${project.name}"`);
  } else {
    projects.value.push(project);
    await setCurrentProject(project);
    toast.success(`Created "${project.name}"`);
    navigateTo('indexing');
  }
  showProjectForm.value = false;
  projectToEdit.value = null;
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
    projects.value = projects.value.filter((p) => p.id !== target.id);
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
  loadProjects();
  unsubscribeStatus = EventsOn('project:status', (payload: any) => {
    if (!payload?.projectId) return;
    const p = projects.value.find((prj) => prj.id === payload.projectId);
    if (!p) return;

    p.isIndexing = payload.status === 'indexing';
    if (!p.stats) {
      p.stats = {
        totalFiles: payload.totalFiles,
        totalChunks: 0,
        totalSymbols: 0,
        databaseSize: 0,
        indexingProgress: 0,
        lastIndexedAtUnix: 0,
        embeddingModels: [],
      } as any;
    }
    if (p.stats) {
      p.stats.totalFiles = payload.totalFiles;
      p.stats.indexingProgress =
        payload.totalFiles > 0 ? payload.processedFiles / payload.totalFiles : 0;
      if (payload.status === 'completed') {
        p.stats.lastIndexedAtUnix = Math.floor(Date.now() / 1000);
      }
    }
  });
});

onUnmounted(() => {
  unsubscribeStatus?.();
});
</script>

<template>
  <div class="mx-auto max-w-7xl space-y-5 p-6">
    <ProjectsToolbar
      v-model:view-mode="viewMode"
      :is-loading="isLoading"
      @create="openCreateForm"
      @refresh="loadProjects"
      @open-settings="showSettingsModal = true"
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

    <div v-else-if="viewMode === 'grid'" class="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3">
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

    <ProjectFormModal
      v-if="showProjectForm"
      :project="projectToEdit"
      @save="handleProjectSave"
      @cancel="cancelProjectForm"
    />

    <DeleteConfirmModal
      v-if="showDeleteConfirm && projectToDelete"
      :project="projectToDelete"
      @confirm="deleteProject"
      @cancel="cancelDelete"
    />

    <AppSettingsModal v-if="showSettingsModal" :open="showSettingsModal" @close="showSettingsModal = false" />
  </div>
</template>
