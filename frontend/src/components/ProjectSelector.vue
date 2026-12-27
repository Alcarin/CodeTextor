<script setup lang="ts">
import { Check, ChevronDown, Folder, FolderKanban } from '@lucide/vue';
import { onClickOutside, onKeyStroke } from '@vueuse/core';
import { onMounted, ref } from 'vue';
import { useCurrentProject } from '../composables/useCurrentProject';
import { useNavigation } from '../composables/useNavigation';
import { useProjects } from '../composables/useProjects';
import type { Project } from '../types';
import { UiModal, UiSpinner } from './ui';

const props = withDefaults(
  defineProps<{
    mode?: 'dropdown' | 'modal';
  }>(),
  {
    mode: 'dropdown',
  }
);

const { currentProject, setCurrentProject } = useCurrentProject();
const { navigateTo } = useNavigation();
const { projects, loading, loaded, loadProjects } = useProjects();

const containerRef = ref<HTMLElement | null>(null);
const showDropdown = ref(false);

onClickOutside(containerRef, () => {
  if (props.mode === 'dropdown') {
    showDropdown.value = false;
  }
});

onKeyStroke('Escape', () => {
  if (props.mode === 'dropdown') {
    showDropdown.value = false;
  }
});

const handleSelectProject = async (project: Project) => {
  try {
    await setCurrentProject(project);
    showDropdown.value = false;
  } catch (error) {
    console.error('Failed to select project:', error);
  }
};

const handleViewAll = () => {
  showDropdown.value = false;
  navigateTo('projects');
};

const toggleDropdown = () => {
  showDropdown.value = !showDropdown.value;
  if (showDropdown.value && !loaded.value) {
    void loadProjects({ silent: false }).catch(() => {});
  }
};

onMounted(() => {
  if (!loaded.value) {
    void loadProjects({ silent: true }).catch(() => {});
  }
});
</script>

<template>
  <div ref="containerRef" class="project-selector relative">
    <button
      v-if="mode === 'modal'"
      type="button"
      :aria-expanded="showDropdown"
      aria-haspopup="dialog"
      :aria-label="currentProject ? `Switch project (current: ${currentProject.name})` : 'Select project'"
      :title="currentProject ? `${currentProject.name} — click to switch project` : 'Select project'"
      class="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-sm text-accent-hover transition-colors hover:bg-surface-elevated cursor-pointer"
      @click="toggleDropdown"
    >
      <Folder class="h-4 w-4 shrink-0" aria-hidden="true" />
    </button>

    <button
      v-else
      type="button"
      :aria-expanded="showDropdown"
      aria-haspopup="listbox"
      class="selector-title inline-flex max-w-[260px] items-center gap-2 rounded-sm border border-transparent px-2.5 py-1.5 text-sm font-semibold text-text-primary transition-colors hover:border-border-default hover:bg-surface-elevated cursor-pointer"
      @click="toggleDropdown"
    >
      <Folder class="h-4 w-4 shrink-0 text-accent-hover" aria-hidden="true" />
      <span v-if="currentProject" class="truncate">{{ currentProject.name }}</span>
      <span v-else class="truncate font-normal text-text-muted">No Project Selected</span>
      <ChevronDown
        :class="[
          'h-3.5 w-3.5 shrink-0 text-text-secondary transition-transform',
          showDropdown && 'rotate-180',
        ]"
        aria-hidden="true"
      />
    </button>

    <UiModal
      v-if="mode === 'modal'"
      :open="showDropdown"
      title="Select Project"
      description="Switch the active project or view all projects."
      size="sm"
      @update:open="showDropdown = $event"
    >
      <div v-if="loading && projects.length === 0" class="flex items-center gap-2 px-1 py-4 text-xs text-text-secondary">
        <UiSpinner size="xs" />
        <span>Loading projects...</span>
      </div>

      <div v-else class="flex max-h-80 flex-col overflow-y-auto">
        <button
          type="button"
          class="flex w-full items-center gap-2 rounded-sm px-2.5 py-2 text-left text-xs font-medium text-accent-hover transition-colors hover:bg-accent-subtle cursor-pointer"
          @click="handleViewAll"
        >
          <FolderKanban class="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
          <span>View All Projects</span>
        </button>

        <div v-if="projects.length > 0" class="my-1.5 border-t border-border-subtle" />

        <div v-if="projects.length === 0" class="px-2.5 py-3 text-xs text-text-muted">
          No projects found. Click "View All Projects" to create one.
        </div>

        <button
          v-for="project in projects"
          :key="project.id"
          type="button"
          :class="[
            'flex w-full items-center justify-between gap-2 rounded-sm px-2.5 py-2 text-left text-xs transition-colors cursor-pointer',
            currentProject?.id === project.id
              ? 'bg-accent-subtle font-medium text-text-primary'
              : 'text-text-secondary hover:bg-surface-elevated hover:text-text-primary',
          ]"
          @click="handleSelectProject(project)"
        >
          <span class="flex min-w-0 items-center gap-2">
            <Folder class="h-3.5 w-3.5 shrink-0 text-text-muted" aria-hidden="true" />
            <span class="truncate">{{ project.name }}</span>
          </span>
          <Check
            v-if="currentProject?.id === project.id"
            class="h-3.5 w-3.5 shrink-0 text-accent-hover"
            aria-hidden="true"
          />
        </button>
      </div>
    </UiModal>

    <div
      v-else-if="showDropdown"
      role="listbox"
      class="dropdown-menu absolute left-0 top-full z-[var(--z-dropdown)] mt-1.5 w-64 overflow-hidden rounded-md border border-border-default bg-surface-elevated shadow-lg"
    >
      <div v-if="loading && projects.length === 0" class="flex items-center gap-2 px-3 py-3 text-xs text-text-secondary">
        <UiSpinner size="xs" />
        <span>Loading projects...</span>
      </div>

      <div v-else class="flex max-h-72 flex-col overflow-y-auto p-1">
        <button
          type="button"
          class="dropdown-item flex w-full items-center gap-2 rounded-xs px-2.5 py-2 text-left text-xs font-medium text-accent-hover transition-colors hover:bg-accent-subtle cursor-pointer"
          @click="handleViewAll"
        >
          <FolderKanban class="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
          <span>View All Projects</span>
        </button>

        <div v-if="projects.length > 0" class="my-1 border-t border-border-subtle" />

        <div v-if="projects.length === 0" class="px-2.5 py-3 text-xs text-text-muted">
          No projects found. Click "View All Projects" to create one.
        </div>

        <button
          v-for="project in projects"
          :key="project.id"
          type="button"
          role="option"
          :aria-selected="currentProject?.id === project.id"
          :class="[
            'dropdown-item flex w-full items-center justify-between gap-2 rounded-xs px-2.5 py-2 text-left text-xs transition-colors cursor-pointer',
            currentProject?.id === project.id
              ? 'bg-accent-subtle font-medium text-text-primary'
              : 'text-text-secondary hover:bg-surface-subtle hover:text-text-primary',
          ]"
          @click="handleSelectProject(project)"
        >
          <span class="flex min-w-0 items-center gap-2">
            <Folder class="h-3.5 w-3.5 shrink-0 text-text-muted" aria-hidden="true" />
            <span class="truncate">{{ project.name }}</span>
          </span>
          <Check
            v-if="currentProject?.id === project.id"
            class="h-3.5 w-3.5 shrink-0 text-accent-hover"
            aria-hidden="true"
          />
        </button>
      </div>
    </div>
  </div>
</template>
