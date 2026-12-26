<script setup lang="ts">
import { Download } from '@lucide/vue';
import { computed } from 'vue';
import { formatBytes } from '../../lib/formatters';
import type { EmbeddingModelInfo } from '../../types';
import { UiBadge, UiButton, UiProgressBar } from '../ui';

const props = defineProps<{
  model: EmbeddingModelInfo;
  isDownloading: boolean;
  anyDownloading: boolean;
  downloadStage: string;
  downloadPercent: number;
  downloadHasTotal: boolean;
}>();

const emit = defineEmits<{
  download: [modelId: string];
}>();

const cleanDisplayName = computed(() => {
  const raw = props.model.displayName || props.model.id;
  return raw.replace(/^llama\.cpp\s*[-–·]\s*/i, '').replace(/^FastEmbed\s*[-–·]\s*/i, '');
});

const formattedDisk = computed(() =>
  props.model.diskSizeBytes ? formatBytes(props.model.diskSizeBytes) : '—'
);

const formattedRam = computed(() =>
  props.model.ramRequirementBytes ? formatBytes(props.model.ramRequirementBytes) : '—'
);

const formattedLatency = computed(() =>
  props.model.cpuLatencyMs ? `${props.model.cpuLatencyMs} ms` : '—'
);

const formattedContext = computed(() =>
  props.model.maxSequenceLength ? props.model.maxSequenceLength.toLocaleString() : '—'
);

const qualityVariant = computed(() => {
  const q = (props.model.codeQuality || '').toLowerCase();
  if (q.includes('excellent') || q.includes('best') || q.includes('very')) return 'success';
  if (q.includes('great') || q.includes('high') || q.includes('strong')) return 'accent';
  return 'neutral';
});
</script>

<template>
  <tr class="model-item border-b border-border-subtle transition-colors last:border-b-0 hover:bg-surface-sidebar/60">
    <td class="px-3 py-3 align-middle">
      <div class="flex flex-wrap items-center gap-1.5" :title="model.id">
        <strong class="whitespace-nowrap text-xs font-semibold text-text-primary">
          {{ cleanDisplayName }}
        </strong>
        <UiBadge v-if="model.backend === 'fastembed'" variant="neutral" size="sm">FastEmbed</UiBadge>
      </div>
      <UiProgressBar
        v-if="isDownloading"
        :value="downloadPercent"
        :label="downloadStage || 'Downloading…'"
        :show-percent="downloadHasTotal"
        :indeterminate="!downloadHasTotal"
        class="mt-2"
      />
    </td>

    <td class="max-w-[280px] px-3 py-3 align-middle text-[11px] leading-snug text-text-secondary">
      {{ model.description || '—' }}
    </td>

    <td class="whitespace-nowrap px-3 py-3 align-middle text-xs text-text-secondary">
      <UiBadge v-if="model.isMultilingual" variant="info" size="sm">Multi</UiBadge>
      <span v-else>EN</span>
    </td>

    <td class="whitespace-nowrap px-3 py-3 align-middle font-mono text-xs text-text-primary">
      {{ model.dimension }}d
    </td>

    <td class="whitespace-nowrap px-3 py-3 align-middle font-mono text-xs text-text-secondary">
      {{ formattedContext }}
    </td>

    <td class="whitespace-nowrap px-3 py-3 align-middle font-mono text-xs text-text-secondary">
      {{ formattedDisk }}
    </td>

    <td class="whitespace-nowrap px-3 py-3 align-middle font-mono text-xs text-text-secondary">
      {{ formattedRam }}
    </td>

    <td class="whitespace-nowrap px-3 py-3 align-middle font-mono text-xs text-text-secondary">
      {{ formattedLatency }}
    </td>

    <td class="whitespace-nowrap px-3 py-3 align-middle">
      <UiBadge v-if="model.codeQuality" :variant="qualityVariant" size="sm">
        {{ model.codeQuality }}
      </UiBadge>
      <span v-else class="text-xs text-text-muted">—</span>
    </td>

    <td class="whitespace-nowrap px-3 py-3 text-right align-middle">
      <UiBadge v-if="model.downloadStatus === 'ready'" variant="success" size="sm">
        Ready
      </UiBadge>
      <div v-else class="inline-flex items-center justify-end gap-2">
        <UiBadge v-if="model.downloadStatus === 'error'" variant="danger" size="sm">
          Error
        </UiBadge>
        <UiButton
          variant="secondary"
          size="xs"
          :disabled="anyDownloading"
          @click="emit('download', model.id)"
        >
          <Download class="h-3.5 w-3.5" aria-hidden="true" />
          <span>{{ isDownloading ? 'Downloading…' : 'Download' }}</span>
        </UiButton>
      </div>
    </td>
  </tr>
</template>
