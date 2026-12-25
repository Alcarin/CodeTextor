<script setup lang="ts">
import { BarChart3, Blocks, Code2, FileCode2, FolderOpen, HardDrive, RefreshCw } from '@lucide/vue';
import { computed, onMounted, ref, watch } from 'vue';
import { toast } from 'vue-sonner';
import { backend } from '../api/backend';
import { UiButton, UiCard, UiEmptyState, UiSpinner } from '../components/ui';
import { useCurrentProject } from '../composables/useCurrentProject';
import { formatBytes } from '../lib/formatters';
import type { ProjectStats } from '../types';

type LegacyStats = ProjectStats & {
  indexSize?: number;
  lastIndexed?: Date | number | string;
};

const { currentProject } = useCurrentProject();
const stats = ref<ProjectStats | null>(null);
const isLoading = ref(false);

const loadStats = async () => {
  if (!currentProject.value) {
    stats.value = null;
    return;
  }
  isLoading.value = true;
  try {
    stats.value = await backend.getProjectStats(currentProject.value.id);
  } catch (error: any) {
    console.error('Failed to load stats:', error);
    toast.error(`Failed to load stats: ${error?.message || String(error)}`);
  } finally {
    isLoading.value = false;
  }
};

const formattedDatabaseSize = computed(() => {
  const current = stats.value as LegacyStats | null;
  return formatBytes(Math.max(0, current?.databaseSize ?? current?.indexSize ?? 0));
});

const formattedLastIndexed = computed(() => {
  const current = stats.value as LegacyStats | null;
  const raw = current?.lastIndexedAt ?? current?.lastIndexed;
  if (!raw) return 'Never';
  const parsed = raw instanceof Date ? raw : new Date(raw);
  return Number.isNaN(parsed.getTime()) ? 'Invalid date' : parsed.toLocaleString();
});

const metrics = computed(() => {
  if (!stats.value) return [];
  return [
    { label: 'Total Files', value: stats.value.totalFiles.toLocaleString(), icon: FileCode2 },
    { label: 'Total Chunks', value: stats.value.totalChunks.toLocaleString(), icon: Blocks },
    { label: 'Total Symbols', value: stats.value.totalSymbols.toLocaleString(), icon: Code2 },
    { label: 'Index Size', value: formattedDatabaseSize.value, icon: HardDrive },
  ];
});

watch(currentProject, loadStats);
onMounted(loadStats);
</script>

<template>
  <div class="mx-auto max-w-6xl space-y-5 p-6">
    <UiCard v-if="!currentProject">
      <UiEmptyState
        title="No Project Selected"
        description="Please select a project from the dropdown in the navbar to view statistics."
      >
        <template #icon>
          <FolderOpen class="h-5 w-5" aria-hidden="true" />
        </template>
      </UiEmptyState>
    </UiCard>

    <UiCard v-else-if="isLoading">
      <div class="flex flex-col items-center justify-center gap-3 py-12">
        <UiSpinner size="lg" label="Loading statistics" />
        <p class="text-xs text-text-secondary">Loading statistics...</p>
      </div>
    </UiCard>

    <template v-else-if="stats">
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <UiCard v-for="metric in metrics" :key="metric.label">
          <div class="flex items-center gap-3.5">
            <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-md bg-accent-subtle text-accent-hover">
              <component :is="metric.icon" class="h-5 w-5" aria-hidden="true" />
            </div>
            <div class="min-w-0">
              <p class="text-xs text-text-muted">{{ metric.label }}</p>
              <p class="truncate font-mono text-xl font-semibold text-text-primary">
                {{ metric.value }}
              </p>
            </div>
          </div>
        </UiCard>
      </div>

      <UiCard>
        <template #header>
          <h3 class="text-sm font-semibold text-text-primary">Indexing Information</h3>
          <UiButton variant="secondary" size="sm" @click="loadStats">
            <RefreshCw class="h-3.5 w-3.5" aria-hidden="true" />
            <span>Refresh Statistics</span>
          </UiButton>
        </template>

        <dl class="grid grid-cols-1 gap-4 text-xs sm:grid-cols-3">
          <div class="rounded-sm border border-border-subtle bg-surface-sidebar/60 p-3">
            <dt class="text-text-muted">Last Indexed</dt>
            <dd class="mt-1 font-medium text-text-primary">{{ formattedLastIndexed }}</dd>
          </div>
          <div class="rounded-sm border border-border-subtle bg-surface-sidebar/60 p-3">
            <dt class="text-text-muted">Average Chunks per File</dt>
            <dd class="mt-1 font-mono text-sm font-semibold text-text-primary">
              {{ stats.totalFiles > 0 ? (stats.totalChunks / stats.totalFiles).toFixed(1) : 'N/A' }}
            </dd>
          </div>
          <div class="rounded-sm border border-border-subtle bg-surface-sidebar/60 p-3">
            <dt class="text-text-muted">Average Symbols per File</dt>
            <dd class="mt-1 font-mono text-sm font-semibold text-text-primary">
              {{ stats.totalFiles > 0 ? (stats.totalSymbols / stats.totalFiles).toFixed(1) : 'N/A' }}
            </dd>
          </div>
        </dl>
      </UiCard>
    </template>

    <UiCard v-else>
      <UiEmptyState
        title="No statistics available"
        description="Please index a project first to generate codebase statistics."
        compact
      >
        <template #icon>
          <BarChart3 class="h-5 w-5" aria-hidden="true" />
        </template>
      </UiEmptyState>
    </UiCard>
  </div>
</template>
