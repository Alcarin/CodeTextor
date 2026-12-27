<script setup lang="ts">
import {
  BarChart3,
  Blocks,
  FolderKanban,
  ListTree,
  PanelLeftClose,
  PanelLeftOpen,
  Plug,
  Search,
  Settings,
  SlidersHorizontal,
  X,
  Zap,
} from '@lucide/vue';
import { onKeyStroke } from '@vueuse/core';
import type { Component } from 'vue';
import type { ViewName } from '../../composables/useNavigation';
import type { Project } from '../../types';
import ProjectSelector from '../ProjectSelector.vue';
import SidebarNavButton from './SidebarNavButton.vue';

interface NavItem {
  view: ViewName;
  label: string;
  icon: Component;
}

const globalItems: NavItem[] = [
  { view: 'projects', label: 'Projects', icon: FolderKanban },
];

const projectItems: NavItem[] = [
  { view: 'indexing', label: 'Indexing', icon: Zap },
  { view: 'search', label: 'Search', icon: Search },
  { view: 'outline', label: 'Outline', icon: ListTree },
  { view: 'chunks', label: 'Chunks', icon: Blocks },
  { view: 'stats', label: 'Stats', icon: BarChart3 },
  { view: 'mcp', label: 'MCP Connect', icon: Plug },
  { view: 'project-form', label: 'Project Settings', icon: SlidersHorizontal },
];

const props = defineProps<{
  currentProject: Project | null;
  currentView: ViewName;
  projectFormTarget?: Project | null;
  mobileOpen: boolean;
  collapsed?: boolean;
}>();

const emit = defineEmits<{
  navigate: [view: ViewName];
  closeMobile: [];
  toggleCollapse: [];
}>();

onKeyStroke('Escape', () => {
  if (props.mobileOpen) {
    emit('closeMobile');
  }
});

const isActive = (view: ViewName) => {
  const editingActiveProject =
    props.currentView === 'project-form' &&
    Boolean(props.currentProject && props.projectFormTarget?.id === props.currentProject.id);

  if (view === 'project-form') return editingActiveProject;
  if (view === 'projects') return props.currentView === 'projects' || (props.currentView === 'project-form' && !editingActiveProject);
  return props.currentView === view;
};

function handleNavigate(view: ViewName) {
  emit('navigate', view);
  emit('closeMobile');
}
</script>

<template>
  <aside
    aria-label="Primary navigation"
    :class="[
      'app-sidebar hidden shrink-0 flex-col overflow-x-hidden border-r border-border-subtle bg-surface-sidebar md:flex',
      collapsed ? 'w-12' : 'w-56',
    ]"
  >
    <div :class="collapsed ? 'flex flex-col items-center gap-1 p-2' : 'space-y-1 p-2.5'">
      <SidebarNavButton
        v-for="item in globalItems"
        :key="item.view"
        :icon="item.icon"
        :label="item.label"
        :active="isActive(item.view)"
        :collapsed="collapsed"
        @click="handleNavigate(item.view)"
      />
    </div>

    <div
      :class="[
        'flex flex-1 flex-col overflow-y-auto overflow-x-hidden border-t border-border-subtle',
        collapsed ? 'items-center gap-1 p-2' : 'p-2.5',
      ]"
    >
      <template v-if="!collapsed">
        <p class="mb-1.5 px-2 text-[10px] font-semibold uppercase tracking-wider text-text-muted">
          Active Project
        </p>

        <ProjectSelector class="mb-2.5 w-full" />
      </template>

      <ProjectSelector v-else mode="modal" class="mb-1" />

      <div v-if="currentProject" :class="collapsed ? 'flex flex-col items-center gap-1' : 'space-y-1'">
        <SidebarNavButton
          v-for="item in projectItems"
          :key="item.view"
          :icon="item.icon"
          :label="item.label"
          :active="isActive(item.view)"
          :collapsed="collapsed"
          @click="handleNavigate(item.view)"
        />
      </div>

      <p v-else-if="!collapsed" class="px-2 py-2 text-[11px] leading-relaxed text-text-muted">
        Select a project to inspect files, search, outline, and stats.
      </p>
    </div>

    <div
      :class="[
        'border-t border-border-subtle',
        collapsed ? 'flex flex-col items-center gap-1 p-2' : 'flex items-center gap-1 p-2.5',
      ]"
    >
      <div :class="collapsed ? '' : 'min-w-0 flex-1'">
        <SidebarNavButton
          :icon="Settings"
          label="Settings"
          aria-label="Application settings"
          :active="currentView === 'settings'"
          :collapsed="collapsed"
          @click="handleNavigate('settings')"
        />
      </div>
      <button
        type="button"
        :aria-label="collapsed ? 'Expand sidebar' : 'Collapse sidebar'"
        :title="collapsed ? 'Expand sidebar' : 'Collapse sidebar'"
        class="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-sm text-text-muted transition-colors hover:bg-surface-elevated hover:text-text-primary cursor-pointer"
        @click="emit('toggleCollapse')"
      >
        <PanelLeftOpen v-if="collapsed" class="h-3.5 w-3.5" aria-hidden="true" />
        <PanelLeftClose v-else class="h-3.5 w-3.5" aria-hidden="true" />
      </button>
    </div>
  </aside>

  <div
    v-if="mobileOpen"
    class="fixed inset-0 z-[var(--z-modal)] flex bg-black/60 md:hidden"
    @click="emit('closeMobile')"
  >
    <aside
      aria-label="Mobile navigation"
      class="flex h-full w-64 flex-col border-r border-border-default bg-surface-sidebar shadow-lg"
      @click.stop
    >
      <div class="flex items-center justify-between border-b border-border-subtle px-3 py-2.5">
        <span class="text-xs font-semibold text-text-primary">Navigation</span>
        <button
          type="button"
          aria-label="Close navigation menu"
          class="inline-flex h-7 w-7 items-center justify-center rounded-sm text-text-secondary hover:bg-surface-elevated hover:text-text-primary cursor-pointer"
          @click="emit('closeMobile')"
        >
          <X class="h-4 w-4" aria-hidden="true" />
        </button>
      </div>

      <div class="space-y-1 p-2.5">
        <SidebarNavButton
          v-for="item in globalItems"
          :key="item.view"
          :icon="item.icon"
          :label="item.label"
          :active="isActive(item.view)"
          mobile
          @click="handleNavigate(item.view)"
        />
      </div>

      <div class="flex flex-1 flex-col overflow-y-auto border-t border-border-subtle p-2.5">
        <p class="mb-1.5 px-2 text-[10px] font-semibold uppercase tracking-wider text-text-muted">
          Active Project
        </p>

        <ProjectSelector class="mb-2.5 w-full" />

        <div v-if="currentProject" class="space-y-1">
          <SidebarNavButton
            v-for="item in projectItems"
            :key="item.view"
            :icon="item.icon"
            :label="item.label"
            :active="isActive(item.view)"
            mobile
            @click="handleNavigate(item.view)"
          />
        </div>

        <p v-else class="px-2 py-2 text-xs leading-relaxed text-text-muted">
          Select a project to inspect files, search, outline, and stats.
        </p>
      </div>

      <div class="border-t border-border-subtle p-2.5">
        <SidebarNavButton
          :icon="Settings"
          label="Settings"
          :active="currentView === 'settings'"
          mobile
          @click="handleNavigate('settings')"
        />
      </div>
    </aside>
  </div>
</template>
