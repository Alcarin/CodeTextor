<script setup lang="ts">
import { Ban, CheckCircle2, Folder, FolderTree, LayoutGrid, List, Plus, Search, X } from '@lucide/vue';
import { computed, ref } from 'vue';
import { UiBadge, UiButton, UiInput } from '../ui';

const props = defineProps<{
  isSaving: boolean;
}>();

const includePaths = defineModel<string[]>('includePaths', { required: true });
const excludePatterns = defineModel<string[]>('excludePatterns', { required: true });
const autoExcludeHidden = defineModel<boolean>('autoExcludeHidden', { required: true });
const useGitIgnore = defineModel<boolean>('useGitIgnore', { required: true });

const emit = defineEmits<{
  browseInclude: [];
  removeInclude: [index: number];
  addExclude: [pattern: string];
  removeExclude: [index: number];
}>();

const newExcludePattern = ref('');
const excludeFilter = ref('');
const excludeLayout = ref<'chips' | 'list'>('chips');

const normalizedFilter = computed(() => excludeFilter.value.trim().toLowerCase());

const filteredExcludes = computed(() =>
  excludePatterns.value
    .map((pattern, index) => ({ pattern, index }))
    .filter(({ pattern }) =>
      normalizedFilter.value ? pattern.toLowerCase().includes(normalizedFilter.value) : true
    )
);

const excludeBadgeText = computed(() =>
  normalizedFilter.value
    ? `${filteredExcludes.value.length} / ${excludePatterns.value.length}`
    : String(excludePatterns.value.length)
);

function handleAddExclude() {
  const parts = newExcludePattern.value
    .split(',')
    .map((part) => part.trim())
    .filter(Boolean);
  if (parts.length === 0) return;
  for (const part of parts) {
    emit('addExclude', part);
  }
  newExcludePattern.value = '';
}
</script>

<template>
  <section class="rounded-md border border-border-subtle bg-surface-sidebar/50 p-4 @[860px]:col-span-2">
    <div class="mb-4 border-b border-border-subtle pb-2.5">
      <div class="flex items-center gap-2">
        <FolderTree class="h-4 w-4 text-accent-hover" aria-hidden="true" />
        <h4 class="text-sm font-semibold text-text-primary">Indexing Scope</h4>
      </div>
      <p class="mt-0.5 text-xs text-text-secondary">
        Define which folders and patterns to include or exclude from the semantic index.
      </p>
    </div>

    <div class="grid grid-cols-1 gap-5 lg:grid-cols-12">
      <!-- Include Folders -->
      <div class="flex flex-col gap-2 lg:col-span-4">
        <div class="flex items-center justify-between gap-2">
          <span class="inline-flex items-center gap-1.5 text-xs font-medium text-text-secondary">
            <CheckCircle2 class="h-3.5 w-3.5 text-success-text" aria-hidden="true" />
            Include Folders
            <UiBadge variant="neutral" size="sm">{{ includePaths.length }}</UiBadge>
          </span>
          <UiButton variant="ghost" size="xs" :disabled="props.isSaving" @click="emit('browseInclude')">
            <Plus class="h-3.5 w-3.5" aria-hidden="true" /> Add Folder
          </UiButton>
        </div>

        <div class="flex max-h-72 min-h-24 flex-col gap-1.5 overflow-y-auto rounded-sm border border-border-subtle bg-surface-input p-2.5">
          <div
            v-for="(path, index) in includePaths"
            :key="`${path}-${index}`"
            class="path-item flex items-center justify-between gap-2 rounded-sm border border-border-subtle bg-surface-panel px-2.5 py-1.5 text-xs"
          >
            <span class="flex min-w-0 items-center gap-1.5 font-mono text-text-primary" :title="path === '.' ? '. (project root folder)' : path">
              <Folder class="h-3.5 w-3.5 shrink-0 text-text-muted" aria-hidden="true" />
              <span class="truncate">{{ path }}</span>
              <span v-if="path === '.'" class="shrink-0 font-sans text-[11px] text-text-muted">(project root)</span>
            </span>
            <button type="button" aria-label="Remove include path" class="shrink-0 text-text-muted transition-colors hover:text-danger-text cursor-pointer" @click="emit('removeInclude', index)">
              <X class="h-3.5 w-3.5" aria-hidden="true" />
            </button>
          </div>
          <p v-if="includePaths.length === 0" class="py-6 text-center text-xs text-text-muted">No folders included</p>
        </div>
      </div>

      <!-- Exclude Patterns -->
      <div class="flex flex-col gap-2 lg:col-span-8">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <span class="inline-flex items-center gap-1.5 text-xs font-medium text-text-secondary">
            <Ban class="h-3.5 w-3.5 text-danger-text" aria-hidden="true" />
            Exclude Patterns
            <UiBadge variant="neutral" size="sm">{{ excludeBadgeText }}</UiBadge>
          </span>

          <div class="inline-flex items-center rounded-sm border border-border-subtle bg-surface-input p-0.5" role="group" aria-label="Exclude patterns layout">
            <button
              type="button"
              :aria-pressed="excludeLayout === 'chips'"
              aria-label="Show patterns as wrapped tags"
              :class="['inline-flex items-center gap-1 rounded-xs px-2 py-0.5 text-[11px] font-medium transition-colors cursor-pointer', excludeLayout === 'chips' ? 'bg-surface-elevated text-text-primary' : 'text-text-muted hover:text-text-secondary']"
              @click="excludeLayout = 'chips'"
            >
              <LayoutGrid class="h-3 w-3" aria-hidden="true" /> Tags
            </button>
            <button
              type="button"
              :aria-pressed="excludeLayout === 'list'"
              aria-label="Show patterns as list"
              :class="['inline-flex items-center gap-1 rounded-xs px-2 py-0.5 text-[11px] font-medium transition-colors cursor-pointer', excludeLayout === 'list' ? 'bg-surface-elevated text-text-primary' : 'text-text-muted hover:text-text-secondary']"
              @click="excludeLayout = 'list'"
            >
              <List class="h-3 w-3" aria-hidden="true" /> List
            </button>
          </div>
        </div>

        <div class="flex flex-col gap-2 sm:flex-row">
          <div class="flex flex-1 items-center gap-1.5">
            <UiInput
              id="exclude-pattern-input"
              v-model="newExcludePattern"
              aria-label="New exclude pattern"
              placeholder="Add pattern(s), e.g. *.log, dist/**"
              class="h-8 flex-1 text-xs font-mono"
              @keydown.enter.prevent="handleAddExclude"
            />
            <UiButton variant="secondary" size="sm" :disabled="props.isSaving" @click="handleAddExclude">
              <Plus class="h-3.5 w-3.5" aria-hidden="true" /> Add
            </UiButton>
          </div>

          <div v-if="excludePatterns.length > 5" class="relative sm:w-52">
            <Search class="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-text-muted" aria-hidden="true" />
            <input
              v-model="excludeFilter"
              type="search"
              aria-label="Filter exclude patterns"
              placeholder="Filter patterns..."
              class="h-8 w-full rounded-sm border border-border-default bg-surface-input pl-8 pr-2.5 text-xs text-text-primary placeholder:text-text-muted focus:border-accent focus:outline-none focus:ring-2 focus:ring-accent-subtle"
            />
          </div>
        </div>

        <div class="max-h-72 min-h-24 overflow-y-auto rounded-sm border border-border-subtle bg-surface-input p-2.5">
          <div
            v-if="filteredExcludes.length > 0"
            :class="excludeLayout === 'chips' ? 'flex flex-wrap gap-1.5' : 'flex flex-col gap-1'"
          >
            <div
              v-for="item in filteredExcludes"
              :key="`${item.pattern}-${item.index}`"
              :class="[
                'path-item flex items-center gap-1.5 border text-xs transition-colors hover:border-border-strong',
                excludeLayout === 'chips'
                  ? 'max-w-full rounded-sm border-border-subtle bg-danger-subtle/40 px-2 py-1'
                  : 'justify-between rounded-xs border-border-subtle/70 bg-danger-subtle/30 px-2.5 py-1.5',
              ]"
              :title="item.pattern"
            >
              <span class="truncate font-mono text-text-primary">{{ item.pattern }}</span>
              <button
                type="button"
                aria-label="Remove exclude pattern"
                class="shrink-0 text-text-muted transition-colors hover:text-danger-text cursor-pointer"
                @click="emit('removeExclude', item.index)"
              >
                <X class="h-3 w-3" aria-hidden="true" />
              </button>
            </div>
          </div>

          <p v-else-if="excludePatterns.length === 0" class="py-6 text-center text-xs text-text-muted">No exclusions defined</p>
          <p v-else class="py-6 text-center text-xs text-text-muted">No exclude patterns match "{{ excludeFilter }}"</p>
        </div>
      </div>
    </div>

    <div class="mt-4 flex flex-wrap items-center gap-5 border-t border-border-subtle pt-3 text-xs text-text-secondary">
      <label class="inline-flex cursor-pointer items-center gap-2">
        <input v-model="autoExcludeHidden" type="checkbox" class="accent-accent" />
        <span>Exclude hidden files and folders <code class="font-mono text-text-primary">.*</code></span>
      </label>
      <label class="inline-flex cursor-pointer items-center gap-2">
        <input v-model="useGitIgnore" type="checkbox" class="accent-accent" />
        <span>Respect <code class="font-mono text-text-primary">.gitignore</code> patterns</span>
      </label>
    </div>
  </section>
</template>
