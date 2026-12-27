<script setup lang="ts">
import { Pause, Play, RefreshCw, Square } from '@lucide/vue';
import type { IndexingProgress } from '../../types';
import { UiAlert, UiBadge, UiButton, UiCard, UiProgressBar } from '../ui';

defineProps<{
  projectName: string;
  progress: IndexingProgress;
  progressPercentage: number;
  isIndexing: boolean;
  isPaused: boolean;
  isReindexing: boolean;
  isActionPending?: boolean;
  continuousIndexingEnabled: boolean;
  statsError: string;
}>();

const emit = defineEmits<{
  start: [];
  pause: [];
  resume: [];
  stop: [];
  reindex: [];
}>();
</script>

<template>
  <UiCard>
    <div class="space-y-3.5">
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div class="space-y-1">
          <span class="text-[11px] font-semibold uppercase tracking-wider text-text-muted">
            Indexing
          </span>
          <div class="flex flex-wrap items-center gap-2.5">
            <h2 class="text-base font-semibold text-text-primary">{{ projectName }}</h2>
            <UiBadge
              :variant="
                progress.status === 'error'
                  ? 'danger'
                  : progress.status === 'linking' || progress.status === 'completed'
                    ? 'success'
                    : isIndexing || isPaused
                      ? 'warning'
                      : 'neutral'
              "
              size="sm"
            >
              <span class="status-line">Status: {{ progress.status.toUpperCase() }}</span>
            </UiBadge>
            <UiBadge
              :variant="continuousIndexingEnabled ? 'accent' : 'neutral'"
              size="sm"
              :title="
                continuousIndexingEnabled
                  ? 'Continuous indexing is enabled in Project Settings'
                  : 'Manual indexing only — change in Project Settings'
              "
            >
              {{ continuousIndexingEnabled ? 'Auto-watch: On' : 'Manual only' }}
            </UiBadge>
          </div>
        </div>

        <div class="indexing-controls flex items-center gap-1.5" role="group" aria-label="Indexing controls">
          <UiButton
            v-if="isIndexing"
            variant="secondary"
            size="sm"
            class="h-8 w-8 px-0"
            :disabled="isActionPending"
            title="Pause indexing"
            aria-label="Pause indexing"
            @click="emit('pause')"
          >
            <Pause class="h-3.5 w-3.5" aria-hidden="true" />
          </UiButton>
          <UiButton
            v-else
            variant="secondary"
            size="sm"
            class="h-8 w-8 px-0"
            :disabled="isActionPending || isReindexing"
            :title="isPaused ? 'Resume indexing' : 'Start indexing'"
            :aria-label="isPaused ? 'Resume indexing' : 'Start indexing'"
            @click="isPaused ? emit('resume') : emit('start')"
          >
            <Play class="h-3.5 w-3.5" aria-hidden="true" />
          </UiButton>

          <UiButton
            variant="secondary"
            size="sm"
            class="h-8 w-8 px-0"
            :disabled="isActionPending || (!isIndexing && !isPaused)"
            title="Stop indexing"
            aria-label="Stop indexing"
            @click="emit('stop')"
          >
            <Square class="h-3.5 w-3.5" aria-hidden="true" />
          </UiButton>

          <UiButton
            variant="secondary"
            size="sm"
            class="h-8 w-8 px-0"
            :disabled="isIndexing || isPaused || isReindexing || isActionPending"
            title="Reindex project from scratch"
            aria-label="Reindex project"
            @click="emit('reindex')"
          >
            <RefreshCw :class="['h-3.5 w-3.5', isReindexing && 'animate-spin']" aria-hidden="true" />
          </UiButton>
        </div>
      </div>

      <UiProgressBar
        :value="progressPercentage"
        :indeterminate="progress.status === 'linking' && (progress.linkingTotal ?? 0) === 0"
        :variant="
          progress.status === 'error'
            ? 'danger'
            : progress.status === 'linking'
              ? 'success'
              : isIndexing
                ? 'warning'
                : 'accent'
        "
      />

      <div class="global-progress-meta flex flex-wrap items-center justify-between gap-2 text-xs text-text-secondary">
        <div
          v-if="progress.status === 'linking' && (progress.linkingTotal ?? 0) > 0"
          class="flex items-center gap-3 font-mono"
        >
          <span class="text-text-primary">{{ progressPercentage }}% complete</span>
          <span>{{ progress.linkingProcessed ?? 0 }} / {{ progress.linkingTotal }} symbols</span>
        </div>
        <div v-else-if="progress.totalFiles > 0" class="flex items-center gap-3 font-mono">
          <span class="text-text-primary">{{ progressPercentage }}% complete</span>
          <span>{{ progress.processedFiles }} / {{ progress.totalFiles }} files</span>
        </div>
        <span v-else class="text-text-muted">Awaiting first indexing run</span>

        <span
          v-if="progress.status === 'linking'"
          class="truncate font-mono text-text-muted"
        >
          Resolving symbol references...
        </span>
        <span v-else-if="isIndexing && progress.currentFile" class="truncate font-mono text-text-muted">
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
