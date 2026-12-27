<script setup lang="ts">
import type { EChartsCoreOption } from 'echarts/core';
import { computed } from 'vue';
import { getChartThemeColors } from '../../lib/chartTheme';
import { formatBytes } from '../../lib/formatters';
import type { ProjectDetailedStats } from '../../types';
import { UiCard, UiEmptyState } from '../ui';
import EChartBox from './EChartBox.vue';

const props = defineProps<{
  detailed: ProjectDetailedStats;
}>();

const theme = computed(() => getChartThemeColors());

const baseTooltip = computed(() => ({
  backgroundColor: theme.value.surfaceElevated,
  borderColor: theme.value.borderDefault,
  borderWidth: 1,
  textStyle: { color: theme.value.textPrimary, fontSize: 12, fontFamily: theme.value.fontSans },
}));

const scatterOption = computed<EChartsCoreOption>(() => {
  const pts = props.detailed.fileScatter ?? [];
  const maxBytes = Math.max(1, ...pts.map((p) => p.sizeBytes));
  return {
    tooltip: {
      ...baseTooltip.value,
      trigger: 'item',
      formatter: (p: any) => {
        const d = p?.data;
        if (!d) return '';
        return `<b>${d.path}</b><br/>Lines: ${d.value[0].toLocaleString()}<br/>Symbols: ${d.value[1]}<br/>Chunks: ${d.chunks}<br/>Size: ${formatBytes(d.sizeBytes)}`;
      },
    },
    grid: { left: 54, right: 20, top: 14, bottom: 38 },
    xAxis: {
      type: 'value',
      name: 'Lines',
      nameLocation: 'middle',
      nameGap: 24,
      nameTextStyle: { color: theme.value.textMuted, fontSize: 10 },
      axisLabel: { color: theme.value.textMuted, fontSize: 10 },
      splitLine: { lineStyle: { color: theme.value.borderSubtle, type: 'dashed' } },
    },
    yAxis: {
      type: 'value',
      name: 'Symbols',
      nameTextStyle: { color: theme.value.textMuted, fontSize: 10 },
      axisLabel: { color: theme.value.textMuted, fontSize: 10 },
      splitLine: { lineStyle: { color: theme.value.borderSubtle, type: 'dashed' } },
    },
    series: [
      {
        type: 'scatter',
        symbolSize: (val: number[], params: any) => {
          const bytes = params?.data?.sizeBytes ?? val[0];
          return Math.max(6, Math.min(26, 6 + Math.sqrt(bytes / maxBytes) * 20));
        },
        itemStyle: { color: theme.value.accent, opacity: 0.72 },
        emphasis: { itemStyle: { color: theme.value.warning, opacity: 1 } },
        data: pts.map((pt) => ({
          value: [pt.lines, pt.symbols],
          path: pt.path,
          chunks: pt.chunks,
          sizeBytes: pt.sizeBytes,
        })),
      },
    ],
  };
});

const buildHistogramOption = (buckets: { name: string; count: number }[], barColor: string, unit: string): EChartsCoreOption => ({
  tooltip: {
    ...baseTooltip.value,
    trigger: 'axis',
    axisPointer: { type: 'shadow' },
    formatter: (params: any) => {
      const p = Array.isArray(params) ? params[0] : params;
      return `${p?.name} ${unit}: <b>${p?.value}</b>`;
    },
  },
  grid: { left: 42, right: 14, top: 12, bottom: 28 },
  xAxis: {
    type: 'category',
    data: buckets.map((b) => b.name),
    axisLabel: { color: theme.value.textSecondary, fontSize: 10, fontFamily: theme.value.fontMono },
    axisLine: { lineStyle: { color: theme.value.borderSubtle } },
    axisTick: { show: false },
  },
  yAxis: {
    type: 'value',
    axisLabel: { color: theme.value.textMuted, fontSize: 10 },
    splitLine: { lineStyle: { color: theme.value.borderSubtle, type: 'dashed' } },
  },
  series: [
    {
      type: 'bar',
      barMaxWidth: 34,
      data: buckets.map((b) => b.count),
      itemStyle: { color: barColor, borderRadius: [4, 4, 0, 0] },
    },
  ],
});

const lineBucketsOption = computed(() =>
  buildHistogramOption(props.detailed.fileLineBuckets ?? [], theme.value.info, 'lines')
);

const tokenBucketsOption = computed(() =>
  buildHistogramOption(props.detailed.chunkTokenBuckets ?? [], theme.value.success, 'tokens')
);

const sankeyOption = computed<EChartsCoreOption>(() => {
  const deps = props.detailed.moduleDependencies ?? [];
  const nodeSet = new Set<string>();
  const links = deps.map((d) => {
    const src = `caller:${d.source}`;
    const dst = `target:${d.target}`;
    nodeSet.add(src);
    nodeSet.add(dst);
    return { source: src, target: dst, value: d.count };
  });
  const nodes = Array.from(nodeSet).map((id) => ({
    name: id,
    displayName: id.replace(/^(caller|target):/, ''),
    itemStyle: {
      color: id.startsWith('caller:') ? theme.value.accent : theme.value.info,
      borderColor: theme.value.surfacePanel,
    },
  }));

  return {
    tooltip: {
      ...baseTooltip.value,
      trigger: 'item',
      formatter: (p: any) => {
        if (p?.dataType === 'edge') {
          const s = String(p.data.source).replace(/^caller:/, '');
          const t = String(p.data.target).replace(/^target:/, '');
          return `<b>${s}</b> -> <b>${t}</b><br/>Calls: ${p.data.value}`;
        }
        const raw = String(p?.name ?? '').replace(/^(caller|target):/, '');
        return `<b>${raw}</b>`;
      },
    },
    series: [
      {
        type: 'sankey',
        left: 10,
        right: 90,
        top: 10,
        bottom: 10,
        nodeGap: 10,
        emphasis: { focus: 'adjacency' },
        lineStyle: { color: 'source', curveness: 0.5, opacity: 0.35 },
        label: {
          color: theme.value.textPrimary,
          fontSize: 11,
          fontFamily: theme.value.fontMono,
          formatter: (p: any) => String(p?.name ?? '').replace(/^(caller|target):/, ''),
        },
        data: nodes,
        links,
      },
    ],
  };
});
</script>

<template>
  <div class="grid grid-cols-1 gap-4 @[820px]:grid-cols-2">
    <UiCard>
      <template #header>
        <h3 class="text-sm font-semibold text-text-primary">Complexity Hotspots</h3>
        <span class="font-mono text-[11px] text-text-muted">Lines vs Symbols</span>
      </template>
      <EChartBox
        v-if="(detailed.fileScatter?.length ?? 0) > 0"
        :option="scatterOption"
        height="240px"
        aria-label="File complexity scatter plot"
      />
      <UiEmptyState v-else title="No file metrics" description="Index files to plot complexity hotspots." compact />
    </UiCard>

    <UiCard>
      <template #header>
        <h3 class="text-sm font-semibold text-text-primary">Module Dependencies</h3>
        <span class="font-mono text-[11px] text-text-muted">Caller -> Target</span>
      </template>
      <EChartBox
        v-if="(detailed.moduleDependencies?.length ?? 0) > 0"
        :option="sankeyOption"
        height="240px"
        aria-label="Module dependencies Sankey diagram"
      />
      <UiEmptyState v-else title="No cross-module calls" description="Not enough resolved cross-directory calls yet." compact />
    </UiCard>

    <UiCard>
      <template #header>
        <h3 class="text-sm font-semibold text-text-primary">File Size Distribution</h3>
        <span class="font-mono text-[11px] text-text-muted">Adaptive line buckets</span>
      </template>
      <EChartBox
        v-if="(detailed.fileLineBuckets?.length ?? 0) > 0"
        :option="lineBucketsOption"
        height="210px"
        aria-label="Adaptive file lines histogram"
      />
      <UiEmptyState v-else title="No line data" description="Index source files to view size distribution." compact />
    </UiCard>

    <UiCard>
      <template #header>
        <h3 class="text-sm font-semibold text-text-primary">Chunk Token Distribution</h3>
        <span class="font-mono text-[11px] text-text-muted">Adaptive token buckets</span>
      </template>
      <EChartBox
        v-if="(detailed.chunkTokenBuckets?.length ?? 0) > 0"
        :option="tokenBucketsOption"
        height="210px"
        aria-label="Adaptive chunk tokens histogram"
      />
      <UiEmptyState v-else title="No token data" description="Index chunks with token counts to view distribution." compact />
    </UiCard>
  </div>
</template>
