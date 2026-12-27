<script setup lang="ts">
import { AlignLeft, ChevronLeft, ChevronRight, Clock, FileCode2, Flame, ShieldCheck } from '@lucide/vue';
import { computed, ref, watch } from 'vue';
import { backend, type models } from '../../api/backend';
import { formatBytes } from '../../lib/formatters';
import type { ProjectDetailedStats, ProjectStats } from '../../types';
import { UiBadge, UiCard, UiEmptyState, UiProgressBar } from '../ui';

const PAGE_SIZE = 10;

const props = defineProps<{
  projectId: string;
  stats: ProjectStats;
  detailed: ProjectDetailedStats;
}>();

const callScope = ref<'all' | 'internal' | 'external'>('all');
const callPage = ref(1);
const callTotal = ref(0);
const pagedCalls = ref<models.TopSymbolStat[]>([]);

const linesPage = ref(1);
const linesTotal = ref(0);
const pagedLines = ref<models.TopFileStat[]>([]);

const symPage = ref(1);
const symTotal = ref(0);
const pagedSym = ref<models.TopFileStat[]>([]);

const loadCalls = async () => {
  try {
    const res = await backend.getTopSymbolsPage(props.projectId, callScope.value, (callPage.value - 1) * PAGE_SIZE, PAGE_SIZE);
    pagedCalls.value = res.items ?? [];
    callTotal.value = res.total ?? 0;
  } catch {
    pagedCalls.value =
      callScope.value === 'internal'
        ? props.detailed.topCalledInternal ?? []
        : callScope.value === 'external'
          ? props.detailed.topCalledExternal ?? []
          : props.detailed.topCalledSymbols ?? [];
    callTotal.value = pagedCalls.value.length;
  }
};

const loadLines = async () => {
  try {
    const res = await backend.getTopFilesPage(props.projectId, 'lines', (linesPage.value - 1) * PAGE_SIZE, PAGE_SIZE);
    pagedLines.value = res.items ?? [];
    linesTotal.value = res.total ?? 0;
  } catch {
    pagedLines.value = props.detailed.topFilesByLines ?? [];
    linesTotal.value = pagedLines.value.length;
  }
};

const loadSym = async () => {
  try {
    const res = await backend.getTopFilesPage(props.projectId, 'symbols', (symPage.value - 1) * PAGE_SIZE, PAGE_SIZE);
    pagedSym.value = res.items ?? [];
    symTotal.value = res.total ?? 0;
  } catch {
    pagedSym.value = props.detailed.topFilesBySymbols ?? [];
    symTotal.value = pagedSym.value.length;
  }
};

watch(callScope, () => {
  callPage.value = 1;
  loadCalls();
});
watch(() => props.projectId, () => {
  callPage.value = 1;
  linesPage.value = 1;
  symPage.value = 1;
  loadCalls();
  loadLines();
  loadSym();
}, { immediate: true });
watch(() => props.detailed.computedAtUnix, () => {
  loadCalls();
  loadLines();
  loadSym();
});

const totalPages = (total: number) => Math.max(1, Math.ceil(total / PAGE_SIZE));
const resolutionPct = computed(() =>
  props.detailed.totalReferences > 0 ? Math.round((props.detailed.resolvedReferences / props.detailed.totalReferences) * 100) : 0
);
const docCoveragePct = computed(() =>
  props.detailed.totalChunks > 0 ? Math.round((props.detailed.documentedChunks / props.detailed.totalChunks) * 100) : 0
);
const embeddingCoverage = computed(() => {
  const list = props.stats.embeddingModels ?? [];
  const total = list.reduce((sum, item) => sum + item.chunkCount, 0);
  return list.map((item) => ({
    label: item.modelInfo?.displayName || item.modelId || 'unknown',
    pct: total > 0 ? Math.round((item.chunkCount / total) * 100) : 0,
  }));
});
const formatRelative = (unixSeconds: number): string => {
  if (!unixSeconds) return 'Unknown';
  const diff = Math.max(0, Math.floor(Date.now() / 1000 - unixSeconds));
  if (diff < 60) return `${diff}s ago`;
  if (diff < 3600) return `${Math.floor(diff / 60)}m ago`;
  if (diff < 86400) return `${Math.floor(diff / 3600)}h ago`;
  return new Date(unixSeconds * 1000).toLocaleDateString();
};
</script>

<template>
  <div class="space-y-4">
    <UiCard>
      <template #header>
        <div class="flex items-center gap-2">
          <ShieldCheck class="h-4 w-4 text-success-text" aria-hidden="true" />
          <h3 class="text-sm font-semibold text-text-primary">Static & Semantic Analysis Coverage</h3>
        </div>
        <span class="font-mono text-[11px] text-text-muted">{{ detailed.totalImplements.toLocaleString() }} interface implementations</span>
      </template>
      <div class="grid grid-cols-1 gap-5 md:grid-cols-3">
        <div class="space-y-1.5">
          <div class="flex items-center justify-between text-xs"><span class="text-text-secondary">Call Graph Resolution</span><span class="font-mono font-semibold text-text-primary">{{ resolutionPct }}%</span></div>
          <UiProgressBar :value="resolutionPct" size="sm" />
          <p class="text-[11px] text-text-muted">{{ detailed.resolvedReferences.toLocaleString() }} / {{ detailed.totalReferences.toLocaleString() }} references linked</p>
        </div>
        <div class="space-y-1.5">
          <div class="flex items-center justify-between text-xs"><span class="text-text-secondary">Documented Chunks</span><span class="font-mono font-semibold text-text-primary">{{ docCoveragePct }}%</span></div>
          <UiProgressBar :value="docCoveragePct" size="sm" />
          <p class="text-[11px] text-text-muted">{{ detailed.documentedChunks.toLocaleString() }} / {{ detailed.totalChunks.toLocaleString() }} chunks include docstrings</p>
        </div>
        <div class="space-y-1.5">
          <div class="flex items-center justify-between text-xs"><span class="text-text-secondary">Embedding Models</span><span class="font-mono font-semibold text-text-primary">{{ embeddingCoverage.length }}</span></div>
          <div v-if="embeddingCoverage.length > 0" class="space-y-1">
            <div v-for="model in embeddingCoverage.slice(0, 2)" :key="model.label" class="flex items-center justify-between gap-2 text-[11px]">
              <span class="truncate text-text-secondary">{{ model.label }}</span><span class="shrink-0 font-mono text-text-muted">{{ model.pct }}%</span>
            </div>
          </div>
          <p v-else class="text-[11px] text-text-muted">No embedding chunks recorded yet.</p>
        </div>
      </div>
    </UiCard>

    <div class="grid grid-cols-1 gap-4 @[980px]:grid-cols-3">
      <UiCard>
        <template #header>
          <div class="flex items-center gap-2"><Flame class="h-4 w-4 text-warning-text" aria-hidden="true" /><h3 class="text-sm font-semibold text-text-primary">Most-Called Symbols</h3></div>
          <div class="flex items-center gap-1 rounded-sm border border-border-subtle bg-surface-sidebar p-0.5 text-[11px]">
            <button v-for="mode in (['all', 'internal', 'external'] as const)" :key="mode" type="button" class="rounded-xs px-2 py-0.5 capitalize transition-colors" :class="callScope === mode ? 'bg-accent-subtle text-accent-hover font-medium' : 'text-text-muted hover:text-text-primary'" @click="callScope = mode">{{ mode }}</button>
          </div>
        </template>
        <div v-if="pagedCalls.length > 0" class="divide-y divide-border-subtle">
          <div v-for="(sym, idx) in pagedCalls" :key="`${sym.name}-${sym.filePath}-${idx}`" class="flex items-center justify-between gap-3 py-2 text-xs">
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-2"><span class="truncate font-mono font-semibold text-text-primary">{{ sym.name }}</span><UiBadge :variant="sym.isExternal ? 'warning' : sym.resolved ? 'info' : 'neutral'" size="sm">{{ sym.kind || 'symbol' }}</UiBadge></div>
              <p v-if="sym.filePath" class="truncate font-mono text-[11px] text-text-muted">{{ sym.filePath }}<span v-if="sym.line > 0">:{{ sym.line }}</span></p>
            </div>
            <div class="shrink-0 text-right"><span class="font-mono text-sm font-semibold text-accent-hover">{{ sym.callers }}</span><span class="block text-[10px] text-text-muted">calls</span></div>
          </div>
        </div>
        <UiEmptyState v-else title="No call references" description="No calls recorded for this scope yet." compact />
        <div v-if="totalPages(callTotal) > 1" class="mt-2 flex items-center justify-between border-t border-border-subtle pt-2 text-[11px] text-text-muted">
          <button type="button" class="inline-flex items-center gap-0.5 disabled:opacity-40 hover:text-text-primary" :disabled="callPage <= 1" @click="callPage--; loadCalls()"><ChevronLeft class="h-3.5 w-3.5" aria-hidden="true" /><span>Prev</span></button>
          <span class="font-mono">{{ callPage }} / {{ totalPages(callTotal) }}</span>
          <button type="button" class="inline-flex items-center gap-0.5 disabled:opacity-40 hover:text-text-primary" :disabled="callPage >= totalPages(callTotal)" @click="callPage++; loadCalls()"><span>Next</span><ChevronRight class="h-3.5 w-3.5" aria-hidden="true" /></button>
        </div>
      </UiCard>

      <UiCard>
        <template #header>
          <div class="flex items-center gap-2"><AlignLeft class="h-4 w-4 text-accent-hover" aria-hidden="true" /><h3 class="text-sm font-semibold text-text-primary">Largest Files</h3></div>
          <span class="font-mono text-[11px] text-text-muted">By lines</span>
        </template>
        <div v-if="pagedLines.length > 0" class="divide-y divide-border-subtle">
          <div v-for="file in pagedLines" :key="file.path" class="flex items-center justify-between gap-3 py-2 text-xs">
            <div class="min-w-0 flex-1"><p class="truncate font-mono text-text-primary" :title="file.path">{{ file.path }}</p><p class="text-[11px] text-text-muted">{{ file.symbols }} sym · {{ file.chunks }} chunks · {{ formatBytes(file.sizeBytes) }}</p></div>
            <div class="shrink-0 text-right"><span class="font-mono text-sm font-semibold text-text-primary">{{ file.lines.toLocaleString() }}</span><span class="block text-[10px] text-text-muted">lines</span></div>
          </div>
        </div>
        <UiEmptyState v-else title="No files indexed" description="Index the repository to rank files by size." compact />
        <div v-if="totalPages(linesTotal) > 1" class="mt-2 flex items-center justify-between border-t border-border-subtle pt-2 text-[11px] text-text-muted">
          <button type="button" class="inline-flex items-center gap-0.5 disabled:opacity-40 hover:text-text-primary" :disabled="linesPage <= 1" @click="linesPage--; loadLines()"><ChevronLeft class="h-3.5 w-3.5" aria-hidden="true" /><span>Prev</span></button>
          <span class="font-mono">{{ linesPage }} / {{ totalPages(linesTotal) }}</span>
          <button type="button" class="inline-flex items-center gap-0.5 disabled:opacity-40 hover:text-text-primary" :disabled="linesPage >= totalPages(linesTotal)" @click="linesPage++; loadLines()"><span>Next</span><ChevronRight class="h-3.5 w-3.5" aria-hidden="true" /></button>
        </div>
      </UiCard>

      <UiCard>
        <template #header>
          <div class="flex items-center gap-2"><FileCode2 class="h-4 w-4 text-info-text" aria-hidden="true" /><h3 class="text-sm font-semibold text-text-primary">Densest Files</h3></div>
          <span class="font-mono text-[11px] text-text-muted">By symbols</span>
        </template>
        <div v-if="pagedSym.length > 0" class="divide-y divide-border-subtle">
          <div v-for="file in pagedSym" :key="file.path" class="flex items-center justify-between gap-3 py-2 text-xs">
            <div class="min-w-0 flex-1"><p class="truncate font-mono text-text-primary" :title="file.path">{{ file.path }}</p><p class="text-[11px] text-text-muted">{{ file.chunks }} chunks · {{ file.lines.toLocaleString() }} lines · {{ formatBytes(file.sizeBytes) }}</p></div>
            <div class="shrink-0 text-right"><span class="font-mono text-sm font-semibold text-text-primary">{{ file.symbols }}</span><span class="block text-[10px] text-text-muted">symbols</span></div>
          </div>
        </div>
        <UiEmptyState v-else title="No files indexed" description="Index the repository to identify complex files." compact />
        <div v-if="totalPages(symTotal) > 1" class="mt-2 flex items-center justify-between border-t border-border-subtle pt-2 text-[11px] text-text-muted">
          <button type="button" class="inline-flex items-center gap-0.5 disabled:opacity-40 hover:text-text-primary" :disabled="symPage <= 1" @click="symPage--; loadSym()"><ChevronLeft class="h-3.5 w-3.5" aria-hidden="true" /><span>Prev</span></button>
          <span class="font-mono">{{ symPage }} / {{ totalPages(symTotal) }}</span>
          <button type="button" class="inline-flex items-center gap-0.5 disabled:opacity-40 hover:text-text-primary" :disabled="symPage >= totalPages(symTotal)" @click="symPage++; loadSym()"><span>Next</span><ChevronRight class="h-3.5 w-3.5" aria-hidden="true" /></button>
        </div>
      </UiCard>
    </div>

    <UiCard v-if="(detailed.recentFiles?.length ?? 0) > 0">
      <template #header>
        <div class="flex items-center gap-2"><Clock class="h-4 w-4 text-accent-hover" aria-hidden="true" /><h3 class="text-sm font-semibold text-text-primary">Recently Analyzed Files</h3></div>
        <span class="font-mono text-[11px] text-text-muted">Live SQLite updates</span>
      </template>
      <div class="grid grid-cols-1 gap-2 @[420px]:grid-cols-2 @[760px]:grid-cols-4">
        <div v-for="file in detailed.recentFiles" :key="file.path" class="rounded-sm border border-border-subtle bg-surface-sidebar/60 px-3 py-2 text-xs">
          <p class="truncate font-mono font-medium text-text-primary" :title="file.path">{{ file.path.split('/').pop() || file.path }}</p>
          <p class="truncate text-[10px] text-text-muted">{{ file.path }}</p>
          <div class="mt-1.5 flex items-center justify-between text-[10px] text-text-secondary">
            <span>{{ file.symbols }} sym · {{ file.chunks }} chk</span><span class="font-mono text-accent-hover">{{ formatRelative(file.updatedAt) }}</span>
          </div>
        </div>
      </div>
    </UiCard>
  </div>
</template>
