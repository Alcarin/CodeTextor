<script setup lang="ts">
import { Menu } from '@lucide/vue';
import { computed } from 'vue';
import appLogo from '../../assets/images/app-icon.png';
import type { ViewName } from '../../composables/useNavigation';
import type { Project } from '../../types';
import WindowControls from './WindowControls.vue';

const viewLabels: Record<ViewName, string> = {
  projects: 'Projects',
  indexing: 'Indexing',
  search: 'Search',
  outline: 'Outline',
  chunks: 'Chunks',
  stats: 'Stats',
  mcp: 'MCP Connect',
  settings: 'Settings',
  'project-form': 'Project Settings',
};

const globalViews = new Set<ViewName>(['projects', 'settings']);

const props = defineProps<{
  currentProject: Project | null;
  currentView: ViewName;
  projectFormTarget?: Project | null;
}>();

const emit = defineEmits<{
  toggleMobileMenu: [];
}>();

const breadcrumbSegments = computed<string[]>(() => {
  if (props.currentView === 'project-form') {
    if (props.projectFormTarget) {
      return [props.projectFormTarget.name, 'Project Settings'];
    }
    return ['Projects', 'New Project'];
  }

  const label = viewLabels[props.currentView] ?? 'Projects';
  if (globalViews.has(props.currentView) || !props.currentProject) {
    return [label];
  }

  return [props.currentProject.name, label];
});
</script>

<template>
  <header
    aria-label="Window titlebar"
    class="app-nav titlebar-drag flex h-10 shrink-0 items-center justify-between gap-2 border-b border-border-subtle bg-surface-sidebar pl-3 pr-0"
  >
    <div class="flex min-w-0 items-center gap-2">
      <button
        type="button"
        aria-label="Toggle navigation menu"
        class="titlebar-no-drag inline-flex h-7 w-7 items-center justify-center rounded-sm text-text-secondary transition-colors hover:bg-surface-elevated hover:text-text-primary cursor-pointer md:hidden"
        @click="emit('toggleMobileMenu')"
      >
        <Menu class="h-4 w-4" aria-hidden="true" />
      </button>

      <div class="flex shrink-0 items-center gap-2 text-xs font-semibold text-text-primary">
        <img
          :src="appLogo"
          alt=""
          class="h-4 w-4 shrink-0 rounded-xs object-contain"
        />
        <span>CodeTextor</span>
      </div>

      <template v-for="(segment, index) in breadcrumbSegments" :key="`${segment}-${index}`">
        <span class="text-xs text-border-strong" aria-hidden="true">/</span>
        <span
          :class="[
            'truncate text-xs',
            index === breadcrumbSegments.length - 1
              ? 'font-medium text-text-secondary'
              : 'max-w-[160px] text-text-muted',
          ]"
        >
          {{ segment }}
        </span>
      </template>
    </div>

    <div class="flex h-full shrink-0 items-center">
      <WindowControls />
    </div>
  </header>
</template>
