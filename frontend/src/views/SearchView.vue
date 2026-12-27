<script setup lang="ts">
import { Check, Copy, Search, X } from '@lucide/vue';
import { useClipboard } from '@vueuse/core';
import { computed, ref } from 'vue';
import { toast } from 'vue-sonner';
import { backend } from '../api/backend';
import SearchResultCard from '../components/search/SearchResultCard.vue';
import {
  UiAlert,
  UiBadge,
  UiButton,
  UiCard,
  UiEmptyState,
  UiFormField,
  UiTextarea,
} from '../components/ui';
import { useCurrentProject } from '../composables/useCurrentProject';
import type { Chunk, SearchResponse } from '../types';

const { currentProject } = useCurrentProject();
const { copy, copied } = useClipboard({ copiedDuring: 1500 });

const query = ref('');
const topK = ref(10);
const isSearching = ref(false);
const searchError = ref('');
const searchResults = ref<SearchResponse | null>(null);
const selectedChunk = ref<Chunk | null>(null);

const hasResults = computed(() => Boolean(searchResults.value?.chunks.length));

const performSearch = async () => {
  if (!currentProject.value) {
    toast.error('Please select a project first');
    return;
  }
  if (!query.value.trim()) {
    toast.error('Please enter a search query');
    return;
  }

  isSearching.value = true;
  searchError.value = '';
  try {
    searchResults.value = await backend.search(currentProject.value.id, query.value, topK.value);
    selectedChunk.value = null;
  } catch (error: any) {
    console.error('Failed to search:', error);
    const msg = `Failed to search: ${error?.message || String(error)}`;
    searchError.value = msg;
    toast.error(msg);
  } finally {
    isSearching.value = false;
  }
};

const clearSearch = () => {
  searchResults.value = null;
  selectedChunk.value = null;
  searchError.value = '';
};

const copySelectedChunk = async () => {
  if (!selectedChunk.value?.content) return;
  await copy(selectedChunk.value.content);
  toast.success('Snippet copied to clipboard');
};
</script>

<template>
  <div class="@container w-full space-y-5 p-6">
    <UiCard>
      <div class="flex flex-col gap-3 sm:flex-row sm:items-end">
        <UiFormField label="Search Query" for-id="query" class="flex-1">
          <UiTextarea
            id="query"
            v-model="query"
            :rows="1"
            placeholder="e.g., 'function that handles user authentication'"
            :disabled="isSearching"
            @keydown.enter.prevent="performSearch"
          />
        </UiFormField>

        <UiFormField label="Max Results" for-id="topK" class="w-full sm:w-28">
          <input
            id="topK"
            v-model.number="topK"
            type="number"
            min="1"
            max="50"
            :disabled="isSearching"
            class="h-9 w-full rounded-sm border border-border-default bg-surface-input px-3 text-sm text-text-primary focus:border-accent focus:outline-none focus:ring-2 focus:ring-accent-subtle"
          />
        </UiFormField>

        <div class="flex items-center gap-2">
          <UiButton
            variant="primary"
            data-testid="search-submit-btn"
            :disabled="!query.trim()"
            :loading="isSearching"
            @click="performSearch"
          >
            <Search v-if="!isSearching" class="h-4 w-4" aria-hidden="true" />
            <span>{{ isSearching ? 'Searching...' : 'Search' }}</span>
          </UiButton>
          <UiButton v-if="hasResults" variant="secondary" @click="clearSearch">
            Clear
          </UiButton>
        </div>
      </div>
    </UiCard>

    <UiAlert v-if="searchError" variant="danger" dismissible @dismiss="searchError = ''">
      {{ searchError }}
    </UiAlert>

    <div v-if="searchResults" class="space-y-3">
      <div class="flex items-center justify-between">
        <h3 class="text-sm font-semibold text-text-primary">Results</h3>
        <span class="font-mono text-xs text-text-secondary">
          Found {{ searchResults.totalResults }} results in {{ searchResults.queryTime }}ms
        </span>
      </div>

      <div v-if="hasResults" class="grid grid-cols-1 gap-4 @[960px]:grid-cols-12">
        <div :class="selectedChunk ? 'space-y-2 @[960px]:col-span-5' : 'space-y-2 @[960px]:col-span-12'">
          <SearchResultCard
            v-for="chunk in searchResults.chunks"
            :key="chunk.id"
            :chunk="chunk"
            :selected="selectedChunk?.id === chunk.id"
            @select="selectedChunk = $event"
          />
        </div>

        <UiCard v-if="selectedChunk" padding="none" class="@[960px]:col-span-7">
          <template #header>
            <div class="min-w-0">
              <h4 class="truncate text-sm font-semibold text-text-primary">
                {{ selectedChunk.symbolName || 'unnamed' }}
              </h4>
              <p class="truncate font-mono text-[11px] text-text-muted">
                {{ selectedChunk.filePath }}
              </p>
            </div>
            <div class="flex items-center gap-1.5">
              <UiBadge v-if="selectedChunk.symbolKind" variant="neutral" size="sm">
                {{ selectedChunk.symbolKind }}
              </UiBadge>
              <UiBadge variant="accent" size="sm">
                Lines {{ selectedChunk.lineStart }}–{{ selectedChunk.lineEnd }}
              </UiBadge>
              <UiButton variant="ghost" size="icon" aria-label="Copy snippet" @click="copySelectedChunk">
                <Check v-if="copied" class="h-3.5 w-3.5 text-success-text" />
                <Copy v-else class="h-3.5 w-3.5" />
              </UiButton>
              <UiButton variant="ghost" size="icon" aria-label="Close preview" @click="selectedChunk = null">
                <X class="h-4 w-4" />
              </UiButton>
            </div>
          </template>

          <pre class="max-h-[60vh] overflow-auto bg-surface-input p-4 font-mono text-xs leading-5 text-text-primary"><code>{{ selectedChunk.content }}</code></pre>
        </UiCard>
      </div>

      <UiCard v-else>
        <UiEmptyState
          title="No results found"
          description="Try different search terms or increase the max results limit."
          compact
        >
          <template #icon>
            <Search class="h-5 w-5" aria-hidden="true" />
          </template>
        </UiEmptyState>
      </UiCard>
    </div>

    <UiEmptyState
      v-else-if="!isSearching"
      title="Search your codebase semantically"
      description="Ask a question or describe a concept in natural language to find relevant code chunks."
      brand
      class="py-16"
    />
  </div>
</template>
