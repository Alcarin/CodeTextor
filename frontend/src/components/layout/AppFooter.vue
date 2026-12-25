<script setup lang="ts">
import { Blocks, Code2, FileCode2 } from '@lucide/vue';
import type { MCPServerStatus, Project, ProjectStats } from '../../types';

defineProps<{
  appVersion: string;
  currentProject: Project | null;
  projectStats: ProjectStats | null;
  mcpStatus: MCPServerStatus | null;
}>();

function formatNumber(num: number): string {
  if (num >= 1_000_000) return `${(num / 1_000_000).toFixed(1)}M`;
  if (num >= 1_000) return `${(num / 1_000).toFixed(1)}K`;
  return num.toString();
}
</script>

<template>
  <footer
    class="app-footer flex h-8 shrink-0 items-center justify-between gap-4 border-t border-border-subtle bg-surface-sidebar px-4 text-xs text-text-secondary"
  >
    <div class="flex min-w-0 items-center gap-2.5">
      <span class="font-semibold text-text-primary">CodeTextor v{{ appVersion }}</span>
      <span class="text-border-strong" aria-hidden="true">·</span>
      <span v-if="currentProject" class="truncate text-text-secondary">
        Project: <span class="text-text-primary">{{ currentProject.name }}</span>
      </span>
      <span v-else class="text-text-muted">No project selected</span>
    </div>

    <div v-if="projectStats" class="flex shrink-0 items-center gap-4">
      <div class="flex items-center gap-1.5">
        <FileCode2 class="h-3.5 w-3.5 text-text-muted" aria-hidden="true" />
        <span class="font-mono text-text-primary">{{ formatNumber(projectStats.totalFiles) }}</span>
        <span class="hidden text-text-muted sm:inline">Files</span>
      </div>

      <div class="flex items-center gap-1.5">
        <Blocks class="h-3.5 w-3.5 text-text-muted" aria-hidden="true" />
        <span class="font-mono text-text-primary">{{ formatNumber(projectStats.totalChunks) }}</span>
        <span class="hidden text-text-muted sm:inline">Chunks</span>
      </div>

      <div class="flex items-center gap-1.5">
        <Code2 class="h-3.5 w-3.5 text-text-muted" aria-hidden="true" />
        <span class="font-mono text-text-primary">{{ formatNumber(projectStats.totalSymbols) }}</span>
        <span class="hidden text-text-muted sm:inline">Symbols</span>
      </div>

      <div v-if="mcpStatus" class="flex items-center gap-1.5">
        <span
          :class="[
            'h-2 w-2 rounded-full',
            mcpStatus.isRunning ? 'bg-success-text' : 'bg-text-muted',
          ]"
          aria-hidden="true"
        />
        <span class="font-medium text-text-primary">MCP</span>
        <span :class="mcpStatus.isRunning ? 'text-success-text' : 'text-text-muted'">
          {{ mcpStatus.isRunning ? 'Running' : 'Stopped' }}
        </span>
      </div>
    </div>
  </footer>
</template>
