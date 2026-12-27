<script setup lang="ts">
import { AlertCircle, Share2 } from '@lucide/vue';
import type { ProjectDetailedStats } from '../../types';
import { UiBadge, UiCard, UiEmptyState } from '../ui';

defineProps<{
  detailed: ProjectDetailedStats;
}>();
</script>

<template>
  <div class="grid grid-cols-1 gap-4 @[820px]:grid-cols-2">
    <UiCard>
      <template #header>
        <div class="flex items-center gap-2">
          <Share2 class="h-4 w-4 text-accent-hover" aria-hidden="true" />
          <h3 class="text-sm font-semibold text-text-primary">Highest Fan-Out</h3>
        </div>
        <span class="font-mono text-[11px] text-text-muted">Most distinct calls</span>
      </template>

      <div v-if="(detailed.topFanOutSymbols?.length ?? 0) > 0" class="divide-y divide-border-subtle">
        <div
          v-for="(sym, idx) in detailed.topFanOutSymbols"
          :key="`${sym.filePath}-${sym.name}-${idx}`"
          class="flex items-center justify-between gap-3 py-2 text-xs"
        >
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-2">
              <span class="truncate font-mono font-semibold text-text-primary">{{ sym.name }}</span>
              <UiBadge variant="neutral" size="sm">{{ sym.kind || 'symbol' }}</UiBadge>
            </div>
            <p class="truncate font-mono text-[11px] text-text-muted" :title="sym.filePath">
              {{ sym.filePath }}<span v-if="sym.line > 0">:{{ sym.line }}</span>
            </p>
          </div>
          <div class="shrink-0 text-right">
            <span class="font-mono text-sm font-semibold text-info-text">{{ sym.calls }}</span>
            <span class="block text-[10px] text-text-muted">targets</span>
          </div>
        </div>
      </div>
      <UiEmptyState v-else title="No fan-out data" description="Run indexing to inspect caller coupling." compact />
    </UiCard>

    <UiCard>
      <template #header>
        <div class="flex items-center gap-2">
          <AlertCircle class="h-4 w-4 text-warning-text" aria-hidden="true" />
          <h3 class="text-sm font-semibold text-text-primary">Unreferenced Candidates</h3>
        </div>
        <UiBadge variant="warning" size="sm">
          {{ (detailed.unreferencedCount ?? 0).toLocaleString() }} total
        </UiBadge>
      </template>

      <div v-if="(detailed.unreferencedSymbols?.length ?? 0) > 0" class="divide-y divide-border-subtle">
        <div
          v-for="(sym, idx) in detailed.unreferencedSymbols"
          :key="`${sym.filePath}-${sym.name}-${idx}`"
          class="flex items-center justify-between gap-3 py-2 text-xs"
        >
          <div class="min-w-0 flex-1">
            <span class="truncate font-mono font-semibold text-text-primary">{{ sym.name }}</span>
            <p class="truncate font-mono text-[11px] text-text-muted" :title="sym.filePath">
              {{ sym.filePath }}<span v-if="sym.line > 0">:{{ sym.line }}</span>
            </p>
          </div>
          <UiBadge variant="neutral" size="sm">{{ sym.kind || 'fn' }}</UiBadge>
        </div>
      </div>
      <UiEmptyState
        v-else
        title="No unreferenced candidates"
        description="Every non-test function has at least one recorded caller."
        compact
      />
    </UiCard>
  </div>
</template>
