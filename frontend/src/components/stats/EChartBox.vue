<script setup lang="ts">
import { BarChart, PieChart, SankeyChart, ScatterChart, TreemapChart } from 'echarts/charts';
import {
  GridComponent,
  LegendComponent,
  TooltipComponent,
} from 'echarts/components';
import * as echarts from 'echarts/core';
import type { EChartsCoreOption } from 'echarts/core';
import { CanvasRenderer } from 'echarts/renderers';
import { onBeforeUnmount, onMounted, ref, watch } from 'vue';

echarts.use([
  CanvasRenderer,
  BarChart,
  PieChart,
  SankeyChart,
  ScatterChart,
  TreemapChart,
  GridComponent,
  LegendComponent,
  TooltipComponent,
]);

const props = withDefaults(
  defineProps<{
    option: EChartsCoreOption;
    height?: string;
    ariaLabel?: string;
  }>(),
  {
    height: '260px',
    ariaLabel: 'Interactive chart',
  }
);

const emit = defineEmits<{
  (e: 'node-click', params: any): void;
}>();

const containerRef = ref<HTMLDivElement | null>(null);
let chart: echarts.ECharts | null = null;
let resizeObserver: ResizeObserver | null = null;

const mountChartInstance = () => {
  if (!containerRef.value || chart) return;
  if (containerRef.value.clientWidth === 0 || containerRef.value.clientHeight === 0) return;
  try {
    chart = echarts.init(containerRef.value, undefined, { renderer: 'canvas' });
    chart.setOption(props.option, { notMerge: true });
    chart.on('click', (params: any) => emit('node-click', params));
  } catch {
    chart = null;
  }
};

const initChart = () => {
  if (!containerRef.value || typeof ResizeObserver === 'undefined') return;
  mountChartInstance();
  resizeObserver = new ResizeObserver(() => {
    if (!chart) {
      mountChartInstance();
    } else {
      chart.resize();
    }
  });
  resizeObserver.observe(containerRef.value);
};

watch(
  () => props.option,
  (next) => {
    if (chart) {
      chart.setOption(next, { notMerge: true });
    }
  },
  { deep: true }
);

onMounted(initChart);

onBeforeUnmount(() => {
  resizeObserver?.disconnect();
  resizeObserver = null;
  chart?.dispose();
  chart = null;
});
</script>

<template>
  <div
    ref="containerRef"
    role="img"
    :aria-label="ariaLabel"
    class="w-full"
    :style="{ height }"
  />
</template>
