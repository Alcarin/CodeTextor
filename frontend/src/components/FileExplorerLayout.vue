<script setup lang="ts">
import { Search, X } from '@lucide/vue';
import { nextTick, ref, watch } from 'vue';
import { UiAlert, UiEmptyState, UiSpinner, UiSplitPane } from './ui';

const props = withDefaults(
  defineProps<{
    title: string;
    autoSaveId: string;
    isLoading: boolean;
    error: string;
    isEmpty: boolean;
    emptyTitle?: string;
    emptyDescription?: string;
    defaultLeftSize?: number;
    minLeftSize?: number;
    activeFilePath?: string;
    activeItemId?: string;
  }>(),
  {
    emptyTitle: 'No files found',
    emptyDescription: '',
    defaultLeftSize: 28,
    minLeftSize: 16,
    activeFilePath: '',
    activeItemId: '',
  }
);

const filterQuery = defineModel<string>('filter');
const treeContainerRef = ref<HTMLElement | null>(null);

watch(
  () => [props.activeItemId, props.activeFilePath, props.isLoading],
  ([itemId, path, loading]) => {
    if (loading || (!itemId && !path)) return;
    nextTick(() => {
      const container = treeContainerRef.value;
      if (!container) return;
      if (itemId) {
        const nodeEl = Array.from(
          container.querySelectorAll<HTMLElement>('[data-outline-node-id]')
        ).find((el) => el.dataset.outlineNodeId === itemId);
        if (nodeEl) {
          nodeEl.scrollIntoView?.({ block: 'center' });
          return;
        }
      }
      if (path) {
        const fileEl = Array.from(
          container.querySelectorAll<HTMLElement>('[data-file-path]')
        ).find((el) => el.dataset.filePath === path);
        fileEl?.scrollIntoView?.({ block: 'center' });
      }
    });
  },
  { flush: 'post', immediate: true }
);
</script>

<template>
  <div class="h-full w-full overflow-hidden">
    <UiSplitPane
      :auto-save-id="autoSaveId"
      :default-left-size="defaultLeftSize"
      :min-left-size="minLeftSize"
    >
      <template #left>
        <div class="flex h-full flex-col bg-surface-sidebar">
          <div class="border-b border-border-subtle px-3.5 py-2.5">
            <h2 class="text-xs font-semibold uppercase tracking-wider text-text-muted">
              {{ title }}
            </h2>
            <div v-if="filterQuery !== undefined" class="relative mt-2">
              <Search
                class="pointer-events-none absolute left-2 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-text-muted"
                aria-hidden="true"
              />
              <input
                v-model="filterQuery"
                type="text"
                placeholder="Filter files…"
                aria-label="Filter files"
                data-testid="file-tree-filter"
                class="h-7 w-full rounded-sm border border-border-default bg-surface-input pl-7 pr-6 text-xs text-text-primary placeholder:text-text-muted focus:border-accent focus:outline-none"
              />
              <button
                v-if="filterQuery"
                type="button"
                aria-label="Clear filter"
                class="absolute right-1.5 top-1/2 -translate-y-1/2 text-text-muted hover:text-text-primary"
                @click="filterQuery = ''"
              >
                <X class="h-3 w-3" aria-hidden="true" />
              </button>
            </div>
          </div>

          <div ref="treeContainerRef" class="flex-1 overflow-y-auto p-2">
            <div v-if="isLoading" class="flex items-center gap-2 p-3 text-xs text-text-secondary">
              <UiSpinner size="xs" label="Loading file tree" />
              <span>Loading file tree…</span>
            </div>

            <UiAlert v-else-if="error" variant="danger">{{ error }}</UiAlert>

            <UiEmptyState
              v-else-if="isEmpty"
              :title="filterQuery ? 'No matching files' : emptyTitle"
              :description="filterQuery ? 'Try a different path or filename.' : emptyDescription"
              compact
            >
              <template #icon>
                <slot name="empty-icon" />
              </template>
            </UiEmptyState>

            <div v-else class="space-y-0.5">
              <slot name="tree" />
            </div>
          </div>
        </div>
      </template>

      <template #right>
        <div class="h-full overflow-hidden bg-surface-panel">
          <slot name="content" />
        </div>
      </template>
    </UiSplitPane>
  </div>
</template>
