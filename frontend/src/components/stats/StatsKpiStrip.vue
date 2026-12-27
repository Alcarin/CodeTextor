<script setup lang="ts">
import {
  Blocks,
  Code2,
  FileCode2,
  GitBranch,
  HardDrive,
  Sparkles,
} from '@lucide/vue';
import { computed } from 'vue';
import { UiCard } from '../ui';
import { formatBytes } from '../../lib/formatters';
import type { ProjectDetailedStats, ProjectStats } from '../../types';

const props = defineProps<{
  stats: ProjectStats;
  detailed: ProjectDetailedStats | null;
}>();

const formatCompact = (value: number): string => {
  if (value >= 1_000_000) return `${(value / 1_000_000).toFixed(2)}M`;
  if (value >= 10_000) return `${(value / 1_000).toFixed(1)}k`;
  return value.toLocaleString();
};

const metrics = computed(() => {
  const realFiles = props.detailed?.realFiles ?? props.stats.totalFiles;
  const virtualFiles = props.detailed?.virtualFiles ?? 0;
  const totalRefs = props.detailed?.totalReferences ?? 0;
  const resolvedRefs = props.detailed?.resolvedReferences ?? 0;
  const resolvedPct = totalRefs > 0 ? Math.round((resolvedRefs / totalRefs) * 100) : 0;
  const totalTokens = props.detailed?.totalTokens ?? 0;
  const sourceBytes = props.detailed?.totalSourceBytes ?? 0;
  const dbSize = props.stats.databaseSize ?? 0;

  return [
    {
      label: 'Total Files',
      value: props.stats.totalFiles.toLocaleString(),
      hint: virtualFiles > 0 ? `${realFiles} source · ${virtualFiles} virtual` : `${formatBytes(sourceBytes)} indexed`,
      icon: FileCode2,
    },
    {
      label: 'Total Symbols',
      value: props.stats.totalSymbols.toLocaleString(),
      hint: props.stats.totalFiles > 0 ? `${(props.stats.totalSymbols / props.stats.totalFiles).toFixed(1)} / file` : 'No files',
      icon: Code2,
    },
    {
      label: 'Total Chunks',
      value: props.stats.totalChunks.toLocaleString(),
      hint: props.stats.totalFiles > 0 ? `${(props.stats.totalChunks / props.stats.totalFiles).toFixed(1)} / file` : 'No files',
      icon: Blocks,
    },
    {
      label: 'Call References',
      value: totalRefs.toLocaleString(),
      hint: totalRefs > 0 ? `${resolvedPct}% resolved (${resolvedRefs.toLocaleString()})` : 'Static analysis pending',
      icon: GitBranch,
    },
    {
      label: 'Indexed Tokens',
      value: formatCompact(totalTokens),
      hint: `${(props.detailed?.totalOutlineNodes ?? 0).toLocaleString()} outline nodes`,
      icon: Sparkles,
    },
    {
      label: 'Index Size',
      value: formatBytes(Math.max(0, dbSize)),
      hint: 'SQLite vector database',
      icon: HardDrive,
    },
  ];
});
</script>

<template>
  <div class="grid grid-cols-1 gap-3 @[420px]:grid-cols-2 @[720px]:grid-cols-3 @[1120px]:grid-cols-6">
    <UiCard v-for="metric in metrics" :key="metric.label" class="transition-colors hover:border-border-default">
      <div class="flex items-start gap-3">
        <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-accent-subtle text-accent-hover">
          <component :is="metric.icon" class="h-4 w-4" aria-hidden="true" />
        </div>
        <div class="min-w-0 flex-1">
          <p class="truncate text-[11px] font-medium uppercase tracking-wide text-text-muted">
            {{ metric.label }}
          </p>
          <p class="mt-0.5 truncate font-mono text-lg font-semibold leading-tight text-text-primary">
            {{ metric.value }}
          </p>
          <p class="mt-1 truncate text-[11px] text-text-secondary">
            {{ metric.hint }}
          </p>
        </div>
      </div>
    </UiCard>
  </div>
</template>
