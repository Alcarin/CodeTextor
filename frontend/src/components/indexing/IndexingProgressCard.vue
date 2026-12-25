<script setup lang="ts">
import type { IndexingProgress } from '../../types';
import { UiAlert, UiBadge, UiCard, UiProgressBar, UiSwitch } from '../ui';

defineProps<{
  projectName: string;
  progress: IndexingProgress;
  progressPercentage: number;
  isIndexing: boolean;
  indexingEnabled: boolean;
  statsError: string;
}>();

const emit = defineEmits<{
  toggle: [enabled: boolean];
}>();
</script>

<template>
  <UiCard>
    <div class="space-y-3.5">
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div class="space-y-1">
          <span class="text-[11px] font-semibold uppercase tracking-wider text-text-muted">
            Continuous indexing
          </span>
          <div class="flex items-center gap-2.5">
            <h2 class="text-base font-semibold text-text-primary">{{ projectName }}</h2>
            <UiBadge
              :variant="
                progress.status === 'error'
                  ? 'danger'
                  : isIndexing
                    ? 'warning'
                    : progress.status === 'completed'
                      ? 'success'
                      : 'neutral'
              "
              size="sm"
            >
              <span class="status-line">Status: {{ progress.status.toUpperCase() }}</span>
            </UiBadge>
          </div>
        </div>

        <div class="flex items-center gap-2.5">
          <UiSwitch
            :model-value="indexingEnabled"
            aria-label="Toggle continuous indexing"
            @update:model-value="(val) => emit('toggle', val)"
          />
          <span class="text-xs font-medium text-text-secondary">
            {{ indexingEnabled ? 'Disable continuous indexing' : 'Enable continuous indexing' }}
          </span>
        </div>
      </div>

      <UiProgressBar
        :value="progressPercentage"
        :variant="progress.status === 'error' ? 'danger' : isIndexing ? 'warning' : 'accent'"
      />

      <div class="global-progress-meta flex flex-wrap items-center justify-between gap-2 text-xs text-text-secondary">
        <div v-if="progress.totalFiles > 0" class="flex items-center gap-3 font-mono">
          <span class="text-text-primary">{{ progressPercentage }}% complete</span>
          <span>{{ progress.processedFiles }} / {{ progress.totalFiles }} files</span>
        </div>
        <span v-else class="text-text-muted">Awaiting first indexing run</span>

        <span v-if="isIndexing && progress.currentFile" class="truncate font-mono text-text-muted">
          Last indexed: {{ progress.currentFile }}
        </span>
      </div>

      <UiAlert v-if="statsError" variant="warning">{{ statsError }}</UiAlert>
      <UiAlert v-if="progress.status === 'error' && progress.error" variant="danger" title="Error">
        {{ progress.error }}
      </UiAlert>
    </div>
  </UiCard>
</template>
