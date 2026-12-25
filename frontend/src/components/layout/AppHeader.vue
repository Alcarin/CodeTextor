<script setup lang="ts">
import {
  BarChart3,
  Blocks,
  ListTree,
  Menu,
  Plug,
  Search,
  X,
  Zap,
} from '@lucide/vue';
import { onKeyStroke } from '@vueuse/core';
import { ref, type Component } from 'vue';
import type { ViewName } from '../../composables/useNavigation';
import type { Project } from '../../types';
import ProjectSelector from '../ProjectSelector.vue';

interface NavItem {
  view: ViewName;
  label: string;
  icon: Component;
}

const navItems: NavItem[] = [
  { view: 'indexing', label: 'Indexing', icon: Zap },
  { view: 'search', label: 'Search', icon: Search },
  { view: 'outline', label: 'Outline', icon: ListTree },
  { view: 'chunks', label: 'Chunks', icon: Blocks },
  { view: 'stats', label: 'Stats', icon: BarChart3 },
  { view: 'mcp', label: 'MCP', icon: Plug },
];

defineProps<{
  currentProject: Project | null;
  currentView: ViewName;
}>();

const emit = defineEmits<{
  navigate: [view: ViewName];
}>();

const showMobileMenu = ref(false);

onKeyStroke('Escape', () => {
  showMobileMenu.value = false;
});

function handleMobileNavigate(view: ViewName) {
  emit('navigate', view);
  showMobileMenu.value = false;
}
</script>

<template>
  <nav
    aria-label="Primary navigation"
    class="app-nav flex h-13 shrink-0 items-center justify-between gap-4 border-b border-border-subtle bg-surface-sidebar px-4"
  >
    <div class="flex min-w-0 items-center">
      <ProjectSelector />
    </div>

    <div v-if="currentProject" class="nav-tabs hidden items-center gap-1 md:flex">
      <button
        v-for="item in navItems"
        :key="item.view"
        type="button"
        :aria-current="currentView === item.view ? 'page' : undefined"
        :class="[
          'inline-flex items-center gap-1.5 rounded-sm px-3 py-1.5 text-xs font-medium transition-colors cursor-pointer',
          currentView === item.view
            ? 'bg-accent-subtle text-accent-hover'
            : 'text-text-secondary hover:bg-surface-elevated hover:text-text-primary',
        ]"
        @click="emit('navigate', item.view)"
      >
        <component :is="item.icon" class="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
        <span>{{ item.label }}</span>
      </button>
    </div>

    <button
      v-if="currentProject"
      type="button"
      aria-label="Toggle navigation menu"
      class="inline-flex h-8 w-8 items-center justify-center rounded-sm text-text-secondary transition-colors hover:bg-surface-elevated hover:text-text-primary cursor-pointer md:hidden"
      @click="showMobileMenu = !showMobileMenu"
    >
      <Menu class="h-4 w-4" aria-hidden="true" />
    </button>

    <div
      v-if="showMobileMenu"
      class="fixed inset-0 z-[var(--z-modal)] flex justify-end bg-black/60 md:hidden"
      @click="showMobileMenu = false"
    >
      <div
        class="flex h-full w-64 flex-col border-l border-border-default bg-surface-panel shadow-lg"
        @click.stop
      >
        <div class="flex items-center justify-between border-b border-border-subtle px-4 py-3">
          <h3 class="text-sm font-semibold text-text-primary">Navigation</h3>
          <button
            type="button"
            aria-label="Close navigation menu"
            class="inline-flex h-7 w-7 items-center justify-center rounded-sm text-text-secondary hover:bg-surface-elevated hover:text-text-primary cursor-pointer"
            @click="showMobileMenu = false"
          >
            <X class="h-4 w-4" aria-hidden="true" />
          </button>
        </div>

        <div class="flex flex-col gap-1 p-2">
          <button
            v-for="item in navItems"
            :key="item.view"
            type="button"
            :class="[
              'flex items-center gap-2.5 rounded-sm px-3 py-2 text-sm font-medium transition-colors cursor-pointer',
              currentView === item.view
                ? 'bg-accent-subtle text-accent-hover'
                : 'text-text-secondary hover:bg-surface-elevated hover:text-text-primary',
            ]"
            @click="handleMobileNavigate(item.view)"
          >
            <component :is="item.icon" class="h-4 w-4 shrink-0" aria-hidden="true" />
            <span>{{ item.label }}</span>
          </button>
        </div>
      </div>
    </div>
  </nav>
</template>
