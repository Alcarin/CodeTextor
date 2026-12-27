<script setup lang="ts">
import { ArrowDown, ArrowUp, Blocks, FolderSearch, FolderTree, Search } from '@lucide/vue';
import type { IndexedFileSortKey } from '../../composables/useIndexingView';
import type { IndexedFile } from '../../types';
import { UiBadge, UiCard, UiEmptyState, UiInput, UiSpinner } from '../ui';

defineProps<{
  files: IndexedFile[];
  isLoading: boolean;
  availableLanguages: string[];
  supportedExtensions: string[];
  sortKey: IndexedFileSortKey;
  sortOrder: 1 | -1;
}>();

const searchText = defineModel<string>('search', { required: true });
const languageFilter = defineModel<string>('language', { required: true });

const emit = defineEmits<{
  sort: [key: IndexedFileSortKey];
  openOutline: [filePath: string];
  openChunks: [filePath: string];
}>();

const getFileName = (relativePath: string) => {
  const parts = (relativePath || '').split(/[\\/]/);
  return parts[parts.length - 1] || relativePath;
};

// Keep each folder segment attached to its trailing slash so <wbr> wraps cleanly between folders.
const splitPathSegments = (relativePath: string): string[] =>
  (relativePath || '').match(/[^\\/]+[\\/]?|[\\/]+/g) ?? [relativePath];

const formatTimestamp = (timestamp: number) =>
  timestamp ? new Date(timestamp * 1000).toLocaleString() : '—';
</script>

<template>
  <UiCard padding="none">
    <template #header>
      <div class="space-y-0.5">
        <h3 class="text-sm font-semibold text-text-primary">Indexed Files Dashboard</h3>
        <p class="text-xs text-text-secondary">
          Monitor and explore all code files in the semantic index.
          <span v-if="supportedExtensions.length > 0" class="text-text-muted">
            Supported: {{ supportedExtensions.join(', ') }}
          </span>
        </p>
      </div>
    </template>

    <div class="flex flex-wrap items-center gap-2.5 border-b border-border-subtle px-4 py-3">
      <div class="relative min-w-[220px] flex-1">
        <Search
          class="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-text-muted"
          aria-hidden="true"
        />
        <UiInput
          v-model="searchText"
          placeholder="Search files by path..."
          class="pl-8 text-xs"
        />
      </div>

      <select
        v-model="languageFilter"
        aria-label="Filter by language"
        class="h-9 rounded-sm border border-border-default bg-surface-input px-3 text-xs text-text-primary focus:border-accent focus:outline-none"
      >
        <option value="">All Languages</option>
        <option v-for="lang in availableLanguages" :key="lang" :value="lang">
          {{ lang.charAt(0).toUpperCase() + lang.slice(1) }}
        </option>
      </select>
    </div>

    <div v-if="isLoading" class="flex items-center justify-center gap-2 py-12 text-xs text-text-secondary">
      <UiSpinner size="sm" label="Loading file metadata" />
      <span>Loading file metadata…</span>
    </div>

    <div
      v-else-if="files.length > 0"
      tabindex="0"
      role="region"
      aria-label="Indexed files"
      class="@container overflow-x-auto"
    >
      <table class="w-full border-collapse text-left text-xs">
        <thead>
          <tr class="border-b border-border-subtle bg-surface-sidebar/60 text-[11px] font-semibold uppercase tracking-wider text-text-muted">
            <th :aria-sort="sortKey === 'path' ? (sortOrder === 1 ? 'ascending' : 'descending') : 'none'" class="px-3 py-2.5 select-none @[820px]:px-4">
              <button type="button" class="inline-flex cursor-pointer items-center gap-1 uppercase tracking-wider hover:text-text-primary focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent" @click="emit('sort', 'path')">
                File Path
                <component :is="sortOrder === 1 ? ArrowUp : ArrowDown" v-if="sortKey === 'path'" class="h-3 w-3" aria-hidden="true" />
              </button>
            </th>
            <th class="hidden px-3 py-2.5 @[640px]:table-cell @[820px]:px-4">Languages</th>
            <th :aria-sort="sortKey === 'symbols' ? (sortOrder === 1 ? 'ascending' : 'descending') : 'none'" class="px-3 py-2.5 text-right select-none @[820px]:px-4">
              <button type="button" class="inline-flex cursor-pointer items-center gap-1 uppercase tracking-wider hover:text-text-primary focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent" @click="emit('sort', 'symbols')">
                Symbols
                <component :is="sortOrder === 1 ? ArrowUp : ArrowDown" v-if="sortKey === 'symbols'" class="h-3 w-3" aria-hidden="true" />
              </button>
            </th>
            <th :aria-sort="sortKey === 'lines' ? (sortOrder === 1 ? 'ascending' : 'descending') : 'none'" class="px-3 py-2.5 text-right select-none @[820px]:px-4">
              <button type="button" class="inline-flex cursor-pointer items-center gap-1 uppercase tracking-wider hover:text-text-primary focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent" @click="emit('sort', 'lines')">
                Lines
                <component :is="sortOrder === 1 ? ArrowUp : ArrowDown" v-if="sortKey === 'lines'" class="h-3 w-3" aria-hidden="true" />
              </button>
            </th>
            <th :aria-sort="sortKey === 'size' ? (sortOrder === 1 ? 'ascending' : 'descending') : 'none'" class="hidden px-3 py-2.5 text-right select-none @[780px]:table-cell @[820px]:px-4">
              <button type="button" class="inline-flex cursor-pointer items-center gap-1 uppercase tracking-wider hover:text-text-primary focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent" @click="emit('sort', 'size')">
                Size
                <component :is="sortOrder === 1 ? ArrowUp : ArrowDown" v-if="sortKey === 'size'" class="h-3 w-3" aria-hidden="true" />
              </button>
            </th>
            <th :aria-sort="sortKey === 'lastModified' ? (sortOrder === 1 ? 'ascending' : 'descending') : 'none'" class="hidden px-3 py-2.5 select-none @[920px]:table-cell @[820px]:px-4">
              <button type="button" class="inline-flex cursor-pointer items-center gap-1 uppercase tracking-wider hover:text-text-primary focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent" @click="emit('sort', 'lastModified')">
                Last Modified
                <component :is="sortOrder === 1 ? ArrowUp : ArrowDown" v-if="sortKey === 'lastModified'" class="h-3 w-3" aria-hidden="true" />
              </button>
            </th>
            <th class="px-3 py-2.5 text-right @[820px]:px-4">Inspect</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-border-subtle">
          <tr v-for="file in files" :key="file.path" class="transition-colors hover:bg-surface-elevated/60">
            <td class="min-w-[160px] px-3 py-2.5 @[820px]:px-4">
              <div class="font-medium text-text-primary break-words">{{ getFileName(file.path) }}</div>
              <div class="font-mono text-[11px] leading-snug text-text-muted break-words">
                <template v-for="(segment, idx) in splitPathSegments(file.path)" :key="idx">
                  {{ segment }}<wbr v-if="idx < splitPathSegments(file.path).length - 1" />
                </template>
              </div>
            </td>
            <td class="hidden px-3 py-2.5 @[640px]:table-cell @[820px]:px-4">
              <div class="flex flex-wrap gap-1">
                <UiBadge v-for="lang in file.languages" :key="lang" variant="info" size="sm">
                  {{ lang }}
                </UiBadge>
                <span v-if="!file.languages?.length" class="text-text-muted">text</span>
              </div>
            </td>
            <td class="px-3 py-2.5 text-right font-mono text-text-primary whitespace-nowrap @[820px]:px-4">{{ file.symbols }}</td>
            <td class="px-3 py-2.5 text-right font-mono text-text-primary whitespace-nowrap @[820px]:px-4">{{ file.lines }}</td>
            <td class="hidden px-3 py-2.5 text-right font-mono text-text-secondary whitespace-nowrap @[780px]:table-cell @[820px]:px-4">{{ file.size }}</td>
            <td class="hidden px-3 py-2.5 text-text-secondary whitespace-nowrap @[920px]:table-cell @[820px]:px-4">{{ formatTimestamp(file.lastModified) }}</td>
            <td class="px-3 py-2.5 text-right whitespace-nowrap @[820px]:px-4">
              <div class="inline-flex items-center gap-1">
                <button
                  type="button"
                  :class="[
                    'inline-flex items-center gap-1 rounded-sm border border-border-subtle px-2 py-1 text-[11px] font-medium transition-colors hover:border-border-default hover:bg-surface-panel hover:text-text-primary focus:outline-none focus:ring-1 focus:ring-accent',
                    file.symbols === 0 ? 'text-text-muted opacity-70' : 'text-text-secondary',
                  ]"
                  :aria-label="`Open ${file.path} in Outline`"
                  :title="
                    file.symbols === 0
                      ? `No symbols indexed — view ${file.path} source in Outline`
                      : `Open ${file.path} in Outline`
                  "
                  data-testid="open-outline-btn"
                  @click="emit('openOutline', file.path)"
                >
                  <FolderTree class="h-3 w-3" aria-hidden="true" />
                  <span class="hidden @[820px]:inline">Outline</span>
                </button>
                <button
                  type="button"
                  class="inline-flex items-center gap-1 rounded-sm border border-border-subtle px-2 py-1 text-[11px] font-medium text-text-secondary transition-colors hover:border-border-default hover:bg-surface-panel hover:text-text-primary focus:outline-none focus:ring-1 focus:ring-accent"
                  :aria-label="`Open ${file.path} in Chunks`"
                  :title="`Open ${file.path} in Chunks`"
                  data-testid="open-chunks-btn"
                  @click="emit('openChunks', file.path)"
                >
                  <Blocks class="h-3 w-3" aria-hidden="true" />
                  <span class="hidden @[820px]:inline">Chunks</span>
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <UiEmptyState
      v-else
      :title="searchText || languageFilter ? 'No files match your filters' : 'No files indexed yet'"
      :description="
        searchText || languageFilter
          ? 'Try adjusting your search query or language filter.'
          : 'Enable indexing above to populate the semantic index.'
      "
      compact
    >
      <template #icon>
        <FolderSearch class="h-5 w-5" aria-hidden="true" />
      </template>
    </UiEmptyState>
  </UiCard>
</template>
