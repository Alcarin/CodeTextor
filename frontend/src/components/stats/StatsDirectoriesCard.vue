<script setup lang="ts">
import { ArrowLeft, Folder } from '@lucide/vue';
import type { EChartsCoreOption } from 'echarts/core';
import { computed, ref, watch } from 'vue';
import { backend, type models } from '../../api/backend';
import { getChartThemeColors } from '../../lib/chartTheme';
import { formatBytes } from '../../lib/formatters';
import type { ProjectDetailedStats } from '../../types';
import { UiCard, UiEmptyState } from '../ui';
import EChartBox from './EChartBox.vue';

type DirectoryEntry = models.DirectoryStat;

const props = defineProps<{
  projectId: string;
  detailed: ProjectDetailedStats;
}>();

const metric = ref<'symbols' | 'files' | 'size'>('symbols');
const currentPrefix = ref('');
const entries = ref<DirectoryEntry[]>(props.detailed.directories ?? []);
const isLoading = ref(false);
const theme = computed(() => getChartThemeColors());

const breadcrumbs = computed(() => {
  if (!currentPrefix.value) return [];
  return currentPrefix.value.split('/').filter(Boolean);
});

const fetchLevel = async (prefix: string) => {
  if (!prefix) {
    currentPrefix.value = '';
    entries.value = props.detailed.directories ?? [];
    return;
  }
  isLoading.value = true;
  try {
    const next = await backend.getDirectoryBreakdown(props.projectId, prefix);
    currentPrefix.value = prefix;
    entries.value = next;
  } catch (err) {
    console.error('Failed to load directory breakdown:', err);
  } finally {
    isLoading.value = false;
  }
};

const goUp = () => {
  const parts = breadcrumbs.value;
  if (parts.length <= 1) {
    fetchLevel('');
  } else {
    fetchLevel(parts.slice(0, -1).join('/'));
  }
};

const goToCrumb = (index: number) => {
  if (index < 0) {
    fetchLevel('');
  } else {
    fetchLevel(breadcrumbs.value.slice(0, index + 1).join('/'));
  }
};

const handleNodeClick = (params: any) => {
  const d = params?.data;
  if (!d || !d.isDir || !d.path) return;
  fetchLevel(d.path);
};

watch(
  () => props.projectId,
  () => {
    currentPrefix.value = '';
    entries.value = props.detailed.directories ?? [];
  }
);

watch(
  () => props.detailed,
  (next) => {
    if (!currentPrefix.value) {
      entries.value = next.directories ?? [];
    } else {
      fetchLevel(currentPrefix.value);
    }
  }
);

const metricValue = (d: DirectoryEntry): number => {
  if (metric.value === 'files') return d.files;
  if (metric.value === 'size') return d.sizeBytes;
  return d.symbols > 0 ? d.symbols : d.files;
};

const metricLabel = (d: DirectoryEntry): string => {
  if (metric.value === 'files') return `${d.files} files`;
  if (metric.value === 'size') return formatBytes(d.sizeBytes);
  return `${d.symbols.toLocaleString()} sym`;
};

const treemapOption = computed<EChartsCoreOption>(() => {
  const sorted = [...entries.value].sort((a, b) => metricValue(b) - metricValue(a));
  const data = sorted.map((d, idx) => ({
    name: d.isDir ? `${d.name}/` : d.name,
    rawName: d.name,
    path: d.path || d.name,
    isDir: Boolean(d.isDir),
    value: Math.max(1, metricValue(d)),
    files: d.files,
    symbols: d.symbols,
    chunks: d.chunks,
    sizeBytes: d.sizeBytes,
    displayMetric: metricLabel(d),
    itemStyle: {
      color: theme.value.palette[idx % theme.value.palette.length],
      borderColor: theme.value.surfacePanel,
      borderWidth: 2,
    },
  }));

  return {
    tooltip: {
      backgroundColor: theme.value.surfaceElevated,
      borderColor: theme.value.borderDefault,
      borderWidth: 1,
      textStyle: { color: theme.value.textPrimary, fontSize: 12, fontFamily: theme.value.fontSans },
      formatter: (info: any) => {
        const d = info?.data;
        if (!d) return '';
        const hint = d.isDir ? '<br/><span style="opacity:.75">Click to expand</span>' : '';
        return `<b>${d.name}</b><br/>Files: ${d.files}<br/>Symbols: ${d.symbols.toLocaleString()}<br/>Chunks: ${d.chunks}<br/>Size: ${formatBytes(d.sizeBytes)}${hint}`;
      },
    },
    series: [
      {
        type: 'treemap',
        roam: false,
        breadcrumb: { show: false },
        nodeClick: false,
        width: '100%',
        height: '100%',
        label: {
          show: true,
          formatter: (p: any) => `${p.data?.name ?? ''}\n${p.data?.displayMetric ?? ''}`,
          color: theme.value.textPrimary,
          fontSize: 11,
          fontWeight: 600,
          lineHeight: 15,
        },
        data,
      },
    ],
  };
});
</script>

<template>
  <UiCard>
    <template #header>
      <div class="flex min-w-0 items-center gap-2">
        <Folder class="h-4 w-4 shrink-0 text-accent-hover" aria-hidden="true" />
        <h3 class="text-sm font-semibold text-text-primary">Top Directories</h3>
        <button
          v-if="currentPrefix"
          type="button"
          class="inline-flex items-center gap-1 rounded-xs border border-border-subtle bg-surface-sidebar px-1.5 py-0.5 text-[11px] text-text-secondary hover:border-border-default hover:text-text-primary"
          @click="goUp"
        >
          <ArrowLeft class="h-3 w-3" aria-hidden="true" />
          <span>Up</span>
        </button>
      </div>

      <div class="flex items-center gap-1 rounded-sm border border-border-subtle bg-surface-sidebar p-0.5 text-[11px]">
        <button
          v-for="mode in (['symbols', 'files', 'size'] as const)"
          :key="mode"
          type="button"
          class="rounded-xs px-2 py-0.5 capitalize transition-colors"
          :class="metric === mode ? 'bg-accent-subtle text-accent-hover font-medium' : 'text-text-muted hover:text-text-primary'"
          @click="metric = mode"
        >
          {{ mode }}
        </button>
      </div>
    </template>

    <div v-if="currentPrefix" class="mb-2 flex flex-wrap items-center gap-1 font-mono text-[11px] text-text-muted">
      <button type="button" class="hover:text-accent-hover" @click="goToCrumb(-1)">root</button>
      <template v-for="(part, idx) in breadcrumbs" :key="`${part}-${idx}`">
        <span>/</span>
        <button
          type="button"
          class="hover:text-accent-hover"
          :class="idx === breadcrumbs.length - 1 ? 'font-semibold text-text-primary' : ''"
          @click="goToCrumb(idx)"
        >
          {{ part }}
        </button>
      </template>
    </div>

    <div class="relative" :class="isLoading ? 'opacity-60' : ''">
      <EChartBox
        v-if="entries.length > 0"
        :option="treemapOption"
        height="240px"
        aria-label="Interactive directories treemap"
        @node-click="handleNodeClick"
      />
      <UiEmptyState
        v-else
        title="No directory data"
        description="Index repository directories to view footprint."
        compact
      />
    </div>
  </UiCard>
</template>
