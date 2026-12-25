<script setup lang="ts">
import { Download } from '@lucide/vue';
import { computed } from 'vue';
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

const statusLabel = computed(() => {
  if (props.isDownloading) return 'Downloading…';
  switch (props.model.downloadStatus) {
    case 'ready':
      return 'Ready';
    case 'downloading':
      return 'Downloading…';
    case 'error':
      return 'Error';
    case 'missing':
      return 'Missing';
    default:
      return 'Pending';
  }
});

const statusVariant = computed(() => {
  if (props.isDownloading) return 'warning';
  switch (props.model.downloadStatus) {
    case 'ready':
      return 'success';
    case 'downloading':
      return 'warning';
    case 'error':
    case 'missing':
      return 'danger';
    default:
      return 'neutral';
  }
});
</script>

<template>
  <li class="model-item flex items-center justify-between gap-3 rounded-sm border border-border-subtle bg-surface-sidebar/60 px-3.5 py-2.5">
    <div class="min-w-0 flex-1 space-y-1">
      <div class="flex flex-wrap items-center gap-2">
        <strong class="text-xs font-semibold text-text-primary">
          {{ model.displayName || model.id }}
        </strong>
        <UiBadge variant="neutral" size="sm">{{ model.dimension }}d</UiBadge>
        <UiBadge v-if="model.backend" variant="neutral" size="sm">{{ model.backend }}</UiBadge>
        <UiBadge :variant="statusVariant" size="sm">{{ statusLabel }}</UiBadge>
      </div>

      <p class="truncate font-mono text-[11px] text-text-muted">{{ model.id }}</p>

      <UiProgressBar
        v-if="isDownloading"
        :value="downloadPercent"
        :label="downloadStage || 'Downloading…'"
        :show-percent="downloadHasTotal"
        :indeterminate="!downloadHasTotal"
        class="pt-1"
      />
    </div>

    <UiButton
      v-if="model.downloadStatus !== 'ready'"
      variant="secondary"
      size="sm"
      :disabled="anyDownloading"
      @click="emit('download', model.id)"
    >
      <Download class="h-3.5 w-3.5" aria-hidden="true" />
      <span>{{ isDownloading ? 'Downloading…' : 'Download' }}</span>
    </UiButton>
  </li>
</template>
