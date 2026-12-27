<script setup lang="ts">
import { Activity, BarChart3, FolderOpen } from '@lucide/vue';
import StatsCodeHealthCards from '../components/stats/StatsCodeHealthCards.vue';
import StatsKpiStrip from '../components/stats/StatsKpiStrip.vue';
import StatsOptimizationCharts from '../components/stats/StatsOptimizationCharts.vue';
import StatsOverviewCharts from '../components/stats/StatsOverviewCharts.vue';
import StatsTopTables from '../components/stats/StatsTopTables.vue';
import { UiBadge, UiCard, UiEmptyState, UiProgressBar, UiSpinner } from '../components/ui';
import { useProjectStats } from '../composables/useProjectStats';

const {
  currentProject,
  stats,
  detailed,
  isLoading,
  isRefreshing,
  isLiveIndexing,
  liveProgress,
  liveProgressPct,
  lastUpdatedAt,
  formattedLastIndexed,
} = useProjectStats();
</script>

<template>
  <div class="@container w-full space-y-5 p-6">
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
      <!-- Header & Live Analysis Status -->
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex flex-wrap items-center gap-2.5">
          <h2 class="text-base font-semibold text-text-primary">Repository Analytics</h2>
          <UiBadge :variant="isLiveIndexing ? 'info' : 'success'" size="sm">
            <Activity class="mr-1 h-3 w-3" aria-hidden="true" />
            <span>{{ isLiveIndexing ? 'Live Indexing' : 'Up to date' }}</span>
          </UiBadge>
          <span class="text-xs text-text-muted">
            Last indexed: <span class="font-medium text-text-secondary">{{ formattedLastIndexed }}</span>
          </span>
        </div>

        <div class="flex items-center gap-2 text-xs text-text-muted">
          <UiSpinner v-if="isRefreshing" size="sm" label="Updating statistics" />
          <span v-if="lastUpdatedAt">
            Updated <span class="font-mono text-text-secondary">{{ lastUpdatedAt.toLocaleTimeString() }}</span>
          </span>
        </div>
      </div>

      <!-- Live Progress Strip -->
      <UiCard v-if="isLiveIndexing" class="border-accent-border bg-accent-subtle/20">
        <div class="space-y-2">
          <div class="flex items-center justify-between gap-3 text-xs">
            <span class="truncate font-mono text-text-primary">
              {{ liveProgress.currentFile || 'Analyzing repository files...' }}
            </span>
            <span class="shrink-0 font-mono text-accent-hover">
              {{ liveProgress.processedFiles }} / {{ liveProgress.totalFiles }} ({{ liveProgressPct }}%)
            </span>
          </div>
          <UiProgressBar :value="liveProgressPct" size="sm" />
        </div>
      </UiCard>

      <!-- KPI Strip -->
      <StatsKpiStrip :stats="stats" :detailed="detailed" />

      <!-- Interactive ECharts Overview -->
      <StatsOverviewCharts v-if="detailed" :project-id="currentProject.id" :detailed="detailed" />

      <!-- Complexity, Dependencies & Adaptive Distributions -->
      <StatsOptimizationCharts v-if="detailed" :detailed="detailed" />

      <!-- Coverage, Call Graph Hotspots (Paged) & Recent Activity -->
      <StatsTopTables v-if="detailed" :project-id="currentProject.id" :stats="stats" :detailed="detailed" />

      <!-- Fan-Out & Unreferenced Candidates -->
      <StatsCodeHealthCards v-if="detailed" :detailed="detailed" />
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
