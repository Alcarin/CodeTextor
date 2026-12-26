<script setup lang="ts">
import { Blocks, Code2, FileCode2 } from '@lucide/vue';
import { computed } from 'vue';
import type { ViewName } from '../../composables/useNavigation';
import type { MCPServerStatus, Project, ProjectStats } from '../../types';

const props = defineProps<{
  appVersion: string;
  currentProject: Project | null;
  projectStats: ProjectStats | null;
  mcpStatus: MCPServerStatus | null;
}>();

const emit = defineEmits<{
  navigate: [view: ViewName];
  openMcpSettings: [];
}>();

const displayVersion = computed(() => {
  if (!props.appVersion || props.appVersion === 'unknown') return '';
  return `v${props.appVersion}`;
});

function formatNumber(num: number): string {
  if (num >= 1_000_000) return `${(num / 1_000_000).toFixed(1)}M`;
  if (num >= 1_000) return `${(num / 1_000).toFixed(1)}K`;
  return num.toString();
}
</script>

<template>
  <footer
    class="app-footer flex h-7 shrink-0 items-center justify-between gap-4 border-t border-border-subtle bg-surface-sidebar px-3 text-[11px] text-text-secondary"
  >
    <div class="flex min-w-0 items-center gap-3">
      <button
        v-if="mcpStatus"
        type="button"
        class="inline-flex items-center gap-1.5 rounded-xs px-1.5 py-0.5 transition-colors hover:bg-surface-elevated cursor-pointer"
        :title="mcpStatus.isRunning ? 'Manage MCP Server in Settings' : 'MCP Server is stopped — click to enable'"
        @click="emit('openMcpSettings')"
      >
        <span
          :class="[
            'h-1.5 w-1.5 rounded-full',
            mcpStatus.isRunning ? 'bg-success-text' : 'bg-text-muted',
          ]"
          aria-hidden="true"
        />
        <span class="font-medium text-text-primary">MCP</span>
        <span :class="mcpStatus.isRunning ? 'text-success-text' : 'text-text-muted'">
          {{ mcpStatus.isRunning ? 'Running' : 'Stopped' }}
        </span>
      </button>

      <button
        v-if="projectStats?.isIndexing"
        type="button"
        class="inline-flex items-center gap-1.5 rounded-xs px-1.5 py-0.5 text-warning-text transition-colors hover:bg-surface-elevated cursor-pointer"
        title="View indexing progress"
        @click="emit('navigate', 'indexing')"
      >
        <span class="h-1.5 w-1.5 animate-pulse rounded-full bg-warning" aria-hidden="true" />
        <span>Indexing…</span>
      </button>
    </div>

    <div class="flex shrink-0 items-center gap-3">
      <button
        v-if="projectStats"
        type="button"
        :disabled="!currentProject"
        title="Global totals across all projects"
        class="flex items-center gap-3 rounded-xs px-1.5 py-0.5 transition-colors enabled:cursor-pointer enabled:hover:bg-surface-elevated"
        @click="currentProject && emit('navigate', 'stats')"
      >
        <span class="hidden text-text-muted sm:inline">All projects:</span>
        <span class="flex items-center gap-1">
          <FileCode2 class="h-3 w-3 text-text-muted" aria-hidden="true" />
          <span class="font-mono text-text-primary">{{ formatNumber(projectStats.totalFiles) }}</span>
          <span class="hidden text-text-muted sm:inline">Files</span>
        </span>
        <span class="flex items-center gap-1">
          <Blocks class="h-3 w-3 text-text-muted" aria-hidden="true" />
          <span class="font-mono text-text-primary">{{ formatNumber(projectStats.totalChunks) }}</span>
          <span class="hidden text-text-muted sm:inline">Chunks</span>
        </span>
        <span class="flex items-center gap-1">
          <Code2 class="h-3 w-3 text-text-muted" aria-hidden="true" />
          <span class="font-mono text-text-primary">{{ formatNumber(projectStats.totalSymbols) }}</span>
          <span class="hidden text-text-muted sm:inline">Symbols</span>
        </span>
      </button>

      <span v-if="displayVersion" class="font-mono text-text-muted">
        {{ displayVersion }}
      </span>
    </div>
  </footer>
</template>
