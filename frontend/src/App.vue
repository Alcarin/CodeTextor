<script setup lang="ts">
import { useIntervalFn, useLocalStorage } from '@vueuse/core';
import { computed, onMounted, onUnmounted, ref, watch } from 'vue';
import { Toaster } from 'vue-sonner';
import { onBackendEvent } from './api/events';
import { backend } from './api/backend';
import AppFooter from './components/layout/AppFooter.vue';
import AppHeader from './components/layout/AppHeader.vue';
import AppSidebar from './components/layout/AppSidebar.vue';
import { useCurrentProject } from './composables/useCurrentProject';
import { useNavigation, type ViewName } from './composables/useNavigation';
import type { MCPServerStatus, ProjectStats } from './types';
import ChunksView from './views/ChunksView.vue';
import IndexingView from './views/IndexingView.vue';
import MCPView from './views/MCPView.vue';
import OutlineView from './views/OutlineView.vue';
import ProjectFormView from './views/ProjectFormView.vue';
import ProjectsView from './views/ProjectsView.vue';
import SearchView from './views/SearchView.vue';
import SettingsView from './views/SettingsView.vue';
import StatsView from './views/StatsView.vue';

const { currentView, projectFormTarget, navigateTo, openSettings, openProjectForm } = useNavigation();
const { currentProject, loadCurrentProject } = useCurrentProject();

const projectStats = ref<ProjectStats | null>(null);
const mcpStatus = ref<MCPServerStatus | null>(null);
const appVersion = ref('');
const mobileMenuOpen = ref(false);
const sidebarCollapsed = useLocalStorage('codetextor:sidebar-collapsed', false);
let statusUnsubscribe: (() => void) | null = null;

navigateTo('projects');

const viewMap = {
  projects: ProjectsView,
  indexing: IndexingView,
  search: SearchView,
  outline: OutlineView,
  chunks: ChunksView,
  stats: StatsView,
  mcp: MCPView,
  settings: SettingsView,
  'project-form': ProjectFormView,
} as const;

const currentComponent = computed(() => viewMap[currentView.value] ?? ProjectsView);

const isNavigationAllowed = (view: ViewName): boolean =>
  view === 'projects' ||
  view === 'settings' ||
  view === 'project-form' ||
  currentProject.value !== null;

const handleNavigate = (view: ViewName) => {
  if (view === 'project-form') {
    if (currentProject.value) {
      openProjectForm(currentProject.value);
    }
    return;
  }
  if (isNavigationAllowed(view)) {
    navigateTo(view);
  }
};

const updateFooterStats = async () => {
  try {
    projectStats.value = await backend.getAllProjectsStats();
    mcpStatus.value = await backend.getMCPStatus();
  } catch (error) {
    console.error('Failed to update footer stats:', error);
  }
};

const { resume: startStatsPolling } = useIntervalFn(updateFooterStats, 5000, {
  immediate: false,
});

watch(currentProject, (newProject) => {
  if (!newProject && !isNavigationAllowed(currentView.value)) {
    navigateTo('projects');
  }
});

let isUnmounted = false;

onMounted(async () => {
  statusUnsubscribe = onBackendEvent('mcp:status', (payload: MCPServerStatus) => {
    mcpStatus.value = payload;
  });

  await loadCurrentProject();
  if (isUnmounted) return;

  try {
    appVersion.value = await backend.getAppVersion();
  } catch (error) {
    console.error('Failed to load app version:', error);
    appVersion.value = 'unknown';
  }
  if (isUnmounted) return;

  if (!currentProject.value && !isNavigationAllowed(currentView.value)) {
    navigateTo('projects');
  }

  updateFooterStats();
  startStatsPolling();
});

onUnmounted(() => {
  isUnmounted = true;
  statusUnsubscribe?.();
});
</script>

<template>
  <div class="flex h-screen w-full flex-col overflow-hidden bg-surface-canvas text-text-primary">
    <AppHeader
      :current-project="currentProject"
      :current-view="currentView"
      :project-form-target="projectFormTarget"
      @toggle-mobile-menu="mobileMenuOpen = !mobileMenuOpen"
    />

    <div class="flex min-h-0 flex-1 overflow-hidden">
      <AppSidebar
        :current-project="currentProject"
        :current-view="currentView"
        :project-form-target="projectFormTarget"
        :mobile-open="mobileMenuOpen"
        :collapsed="sidebarCollapsed"
        @navigate="handleNavigate"
        @close-mobile="mobileMenuOpen = false"
        @toggle-collapse="sidebarCollapsed = !sidebarCollapsed"
      />

      <!-- Right margin keeps the vertical scrollbar clear of the frameless window resize edge on Windows -->
      <main class="app-main mr-2 min-w-0 flex-1 overflow-y-auto overflow-x-hidden [scrollbar-gutter:stable]">
        <component :is="currentComponent" />
      </main>
    </div>

    <AppFooter
      :app-version="appVersion"
      :current-project="currentProject"
      :project-stats="projectStats"
      :mcp-status="mcpStatus"
      @navigate="handleNavigate"
      @open-mcp-settings="openSettings('mcp')"
    />

    <Toaster theme="dark" position="bottom-right" :offset="{ bottom: 40 }" rich-colors />
  </div>
</template>
