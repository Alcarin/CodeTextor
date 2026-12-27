<script setup lang="ts">
import type { EChartsCoreOption } from 'echarts/core';
import { computed, ref } from 'vue';
import { getChartThemeColors } from '../../lib/chartTheme';
import { formatBytes } from '../../lib/formatters';
import type { ProjectDetailedStats } from '../../types';
import { UiCard, UiEmptyState } from '../ui';
import EChartBox from './EChartBox.vue';
import StatsDirectoriesCard from './StatsDirectoriesCard.vue';

const props = defineProps<{
  projectId: string;
  detailed: ProjectDetailedStats;
}>();

const langMetric = ref<'symbols' | 'files' | 'chunks'>('symbols');
const theme = computed(() => getChartThemeColors());

const baseTooltip = computed(() => ({
  backgroundColor: theme.value.surfaceElevated,
  borderColor: theme.value.borderDefault,
  borderWidth: 1,
  textStyle: { color: theme.value.textPrimary, fontSize: 12, fontFamily: theme.value.fontSans },
}));

const languagesOption = computed<EChartsCoreOption>(() => {
  const data = (props.detailed.languages ?? [])
    .map((l) => ({
      name: l.language,
      value: langMetric.value === 'files' ? l.files : langMetric.value === 'chunks' ? l.chunks : l.symbols,
    }))
    .filter((d) => d.value > 0)
    .slice(0, 8);

  return {
    color: theme.value.palette,
    tooltip: { ...baseTooltip.value, trigger: 'item', formatter: '{b}: <b>{c}</b> ({d}%)' },
    legend: {
      type: 'scroll',
      orient: 'vertical',
      right: 4,
      top: 'middle',
      textStyle: { color: theme.value.textSecondary, fontSize: 11 },
      pageTextStyle: { color: theme.value.textMuted },
      itemWidth: 10,
      itemHeight: 10,
    },
    series: [
      {
        name: 'Languages',
        type: 'pie',
        radius: ['52%', '78%'],
        center: ['36%', '50%'],
        avoidLabelOverlap: true,
        itemStyle: { borderColor: theme.value.surfacePanel, borderWidth: 2, borderRadius: 4 },
        label: { show: false },
        emphasis: { scale: true, scaleSize: 5 },
        data,
      },
    ],
  };
});

const symbolKindsOption = computed<EChartsCoreOption>(() => {
  const items = [...(props.detailed.symbolKinds ?? [])].reverse();
  return {
    tooltip: { ...baseTooltip.value, trigger: 'axis', axisPointer: { type: 'shadow' } },
    grid: { left: 96, right: 20, top: 8, bottom: 24 },
    xAxis: {
      type: 'value',
      axisLabel: { color: theme.value.textMuted, fontSize: 10 },
      splitLine: { lineStyle: { color: theme.value.borderSubtle, type: 'dashed' } },
    },
    yAxis: {
      type: 'category',
      data: items.map((i) => i.name),
      axisLabel: { color: theme.value.textSecondary, fontSize: 11 },
      axisLine: { lineStyle: { color: theme.value.borderSubtle } },
      axisTick: { show: false },
    },
    series: [
      {
        name: 'Symbols',
        type: 'bar',
        barMaxWidth: 16,
        data: items.map((i, idx) => ({
          value: i.count,
          itemStyle: {
            color: theme.value.palette[idx % theme.value.palette.length],
            borderRadius: [0, 4, 4, 0],
          },
        })),
      },
    ],
  };
});

const fileTypesOption = computed<EChartsCoreOption>(() => {
  const items = [...(props.detailed.fileTypes ?? [])].reverse();
  return {
    tooltip: {
      ...baseTooltip.value,
      trigger: 'axis',
      axisPointer: { type: 'shadow' },
      formatter: (params: any) => {
        const p = Array.isArray(params) ? params[0] : params;
        const item = items[p?.dataIndex ?? 0];
        if (!item) return '';
        return `${item.extension}: <b>${item.files}</b> files (${formatBytes(item.sizeBytes)})`;
      },
    },
    grid: { left: 96, right: 20, top: 8, bottom: 24 },
    xAxis: {
      type: 'value',
      axisLabel: { color: theme.value.textMuted, fontSize: 10 },
      splitLine: { lineStyle: { color: theme.value.borderSubtle, type: 'dashed' } },
    },
    yAxis: {
      type: 'category',
      data: items.map((i) => i.extension),
      axisLabel: { color: theme.value.textSecondary, fontSize: 11, fontFamily: theme.value.fontMono },
      axisLine: { lineStyle: { color: theme.value.borderSubtle } },
      axisTick: { show: false },
    },
    series: [
      {
        name: 'Files',
        type: 'bar',
        barMaxWidth: 16,
        data: items.map((i) => i.files),
        itemStyle: { color: theme.value.info, borderRadius: [0, 4, 4, 0] },
      },
    ],
  };
});
</script>

<template>
  <div class="grid grid-cols-1 gap-4 @[820px]:grid-cols-2">
    <UiCard>
      <template #header>
        <h3 class="text-sm font-semibold text-text-primary">Languages Distribution</h3>
        <div class="flex items-center gap-1 rounded-sm border border-border-subtle bg-surface-sidebar p-0.5 text-[11px]">
          <button
            v-for="mode in (['symbols', 'files', 'chunks'] as const)"
            :key="mode"
            type="button"
            class="rounded-xs px-2 py-0.5 capitalize transition-colors"
            :class="langMetric === mode ? 'bg-accent-subtle text-accent-hover font-medium' : 'text-text-muted hover:text-text-primary'"
            @click="langMetric = mode"
          >
            {{ mode }}
          </button>
        </div>
      </template>
      <EChartBox
        v-if="(detailed.languages?.length ?? 0) > 0"
        :option="languagesOption"
        height="240px"
        aria-label="Languages distribution chart"
      />
      <UiEmptyState v-else title="No language data" description="Index files to see language breakdown." compact />
    </UiCard>

    <UiCard>
      <template #header>
        <h3 class="text-sm font-semibold text-text-primary">Symbol Kinds</h3>
        <span class="font-mono text-[11px] text-text-muted">Top 10</span>
      </template>
      <EChartBox
        v-if="(detailed.symbolKinds?.length ?? 0) > 0"
        :option="symbolKindsOption"
        height="240px"
        aria-label="Symbol kinds bar chart"
      />
      <UiEmptyState v-else title="No symbol data" description="Index source code to inspect symbols." compact />
    </UiCard>

    <UiCard>
      <template #header>
        <h3 class="text-sm font-semibold text-text-primary">File Types</h3>
        <span class="font-mono text-[11px] text-text-muted">By extension</span>
      </template>
      <EChartBox
        v-if="(detailed.fileTypes?.length ?? 0) > 0"
        :option="fileTypesOption"
        height="240px"
        aria-label="File types distribution chart"
      />
      <UiEmptyState v-else title="No file types" description="No indexed files available yet." compact />
    </UiCard>

    <StatsDirectoriesCard :project-id="projectId" :detailed="detailed" />
  </div>
</template>
