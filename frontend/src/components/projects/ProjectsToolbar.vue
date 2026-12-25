<script setup lang="ts">
import { LayoutGrid, List, Plus, RefreshCw, Settings } from '@lucide/vue';
import { UiButton } from '../ui';

defineProps<{
  isLoading: boolean;
}>();

const viewMode = defineModel<'grid' | 'table'>('viewMode', { required: true });

const emit = defineEmits<{
  create: [];
  refresh: [];
  openSettings: [];
}>();
</script>

<template>
  <div class="flex flex-wrap items-center justify-between gap-3">
    <div class="flex flex-wrap items-center gap-2">
      <UiButton variant="primary" data-testid="create-project-btn" @click="emit('create')">
        <Plus class="h-4 w-4" aria-hidden="true" />
        <span>Create New Project</span>
      </UiButton>
      <UiButton variant="secondary" :disabled="isLoading" @click="emit('refresh')">
        <RefreshCw :class="['h-4 w-4', isLoading && 'animate-spin']" aria-hidden="true" />
        <span>{{ isLoading ? 'Refreshing…' : 'Refresh' }}</span>
      </UiButton>
      <UiButton variant="secondary" @click="emit('openSettings')">
        <Settings class="h-4 w-4" aria-hidden="true" />
        <span>Settings</span>
      </UiButton>
    </div>

    <div class="inline-flex items-center rounded-sm border border-border-default bg-surface-sidebar p-0.5">
      <button
        type="button"
        title="Grid view"
        aria-label="Grid view"
        :class="[
          'toggle-btn inline-flex h-7 w-7 items-center justify-center rounded-xs transition-colors cursor-pointer',
          viewMode === 'grid'
            ? 'bg-surface-elevated text-text-primary'
            : 'text-text-muted hover:text-text-primary',
        ]"
        @click="viewMode = 'grid'"
      >
        <LayoutGrid class="h-3.5 w-3.5" aria-hidden="true" />
      </button>
      <button
        type="button"
        title="Table view"
        aria-label="Table view"
        :class="[
          'toggle-btn inline-flex h-7 w-7 items-center justify-center rounded-xs transition-colors cursor-pointer',
          viewMode === 'table'
            ? 'bg-surface-elevated text-text-primary'
            : 'text-text-muted hover:text-text-primary',
        ]"
        @click="viewMode = 'table'"
      >
        <List class="h-3.5 w-3.5" aria-hidden="true" />
      </button>
    </div>
  </div>
</template>
