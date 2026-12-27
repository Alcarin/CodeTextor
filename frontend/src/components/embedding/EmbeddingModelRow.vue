<script setup lang="ts">
import { Download, Trash2 } from '@lucide/vue';
import { computed } from 'vue';
import {
  cleanModelDisplayName,
  isFastEmbedModel,
} from '../../lib/embeddingEngine';
import { formatBytes } from '../../lib/formatters';
import type { EmbeddingModelInfo } from '../../types';
import { UiBadge, UiButton, UiProgressBar } from '../ui';

const props = defineProps<{
  model: EmbeddingModelInfo;
  isDownloading: boolean;
  isDeleting?: boolean;
  anyDownloading: boolean;
  downloadStage: string;
  downloadPercent: number;
  downloadHasTotal: boolean;
}>();

const emit = defineEmits<{
  download: [modelId: string];
  delete: [modelId: string];
}>();

const cleanDisplayName = computed(() =>
  cleanModelDisplayName(props.model.displayName, props.model.id)
);

const isFastEmbed = computed(() =>
  isFastEmbedModel(props.model.backend, props.model.sourceType)
);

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
    <td class="px-2.5 py-3 align-middle @[760px]:px-3">
      <div
        class="flex flex-wrap items-center gap-1.5"
        :title="model.description ? `${model.id} — ${model.description}` : model.id"
      >
        <strong class="whitespace-nowrap text-xs font-semibold text-text-primary">
          {{ cleanDisplayName }}
        </strong>
        <UiBadge v-if="isFastEmbed" variant="neutral" size="sm">FastEmbed</UiBadge>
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

    <td class="hidden min-w-[180px] max-w-[300px] px-2.5 py-3 align-middle text-[11px] leading-snug text-text-secondary @[1020px]:table-cell @[760px]:px-3">
      {{ model.description || '—' }}
    </td>

    <td class="whitespace-nowrap px-2.5 py-3 align-middle text-xs text-text-secondary @[760px]:px-3">
      <UiBadge v-if="model.isMultilingual" variant="info" size="sm">Multi</UiBadge>
      <span v-else>EN</span>
    </td>

    <td class="whitespace-nowrap px-2.5 py-3 align-middle font-mono text-xs text-text-primary @[760px]:px-3">
      {{ model.dimension }}d
    </td>

    <td class="hidden whitespace-nowrap px-2.5 py-3 align-middle font-mono text-xs text-text-secondary @[780px]:table-cell @[760px]:px-3">
      {{ formattedContext }}
    </td>

    <td class="hidden whitespace-nowrap px-2.5 py-3 align-middle font-mono text-xs text-text-secondary @[700px]:table-cell @[760px]:px-3">
      {{ formattedDisk }}
    </td>

    <td class="whitespace-nowrap px-2.5 py-3 align-middle font-mono text-xs text-text-secondary @[760px]:px-3">
      {{ formattedRam }}
    </td>

    <td class="hidden whitespace-nowrap px-2.5 py-3 align-middle font-mono text-xs text-text-secondary @[940px]:table-cell @[760px]:px-3">
      {{ formattedLatency }}
    </td>

    <td class="hidden whitespace-nowrap px-2.5 py-3 align-middle @[860px]:table-cell @[760px]:px-3">
      <UiBadge v-if="model.codeQuality" :variant="qualityVariant" size="sm">
        {{ model.codeQuality }}
      </UiBadge>
      <span v-else class="text-xs text-text-muted">—</span>
    </td>

    <td class="whitespace-nowrap px-2.5 py-3 text-right align-middle @[760px]:px-3">
      <div v-if="model.downloadStatus === 'ready'" class="inline-flex items-center justify-end gap-1.5">
        <UiBadge variant="success" size="sm">
          Ready
        </UiBadge>
        <UiButton
          variant="ghost"
          size="xs"
          :disabled="anyDownloading || isDeleting"
          :loading="isDeleting"
          :title="`Delete downloaded files for ${cleanDisplayName}`"
          :aria-label="`Delete downloaded files for ${cleanDisplayName}`"
          class="text-text-muted hover:bg-danger-subtle hover:text-danger-text"
          @click="emit('delete', model.id)"
        >
          <Trash2 v-if="!isDeleting" class="h-3.5 w-3.5" aria-hidden="true" />
        </UiButton>
      </div>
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
