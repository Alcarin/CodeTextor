<script setup lang="ts">
import { ArrowRight, Folder, Pencil, Trash2 } from '@lucide/vue';
import { cn } from '../lib/cn';
import {
  cleanModelDisplayName,
  getEmbeddingEngineMeta,
} from '../lib/embeddingEngine';
import { formatRelativeDate } from '../lib/formatters';
import type { Project } from '../types';
import EngineIcon from './embedding/EngineIcon.vue';
import { UiBadge, UiButton, UiCard, UiProgressBar } from './ui';

defineProps<{
  project: Project;
  isActive: boolean;
}>();

const emit = defineEmits<{
  'go-to-indexing': [project: Project];
  edit: [project: Project];
  delete: [project: Project];
}>();
</script>

<template>
  <UiCard
    :class="
      cn(
        'project-card flex flex-col justify-between transition-colors',
        isActive && 'border-accent-border ring-1 ring-accent-subtle',
        project.isIndexing && 'border-warning/40'
      )
    "
  >
    <div class="space-y-3.5">
      <div class="flex items-start justify-between gap-2">
        <div class="flex min-w-0 items-start gap-2.5">
          <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-sm bg-accent-subtle text-accent-hover">
            <Folder class="h-4 w-4" aria-hidden="true" />
          </div>
          <div class="min-w-0">
            <h3 class="truncate text-sm font-semibold text-text-primary">{{ project.name }}</h3>
            <p v-if="project.description" class="mt-0.5 line-clamp-2 text-xs text-text-secondary">
              {{ project.description }}
            </p>
          </div>
        </div>

        <div class="flex shrink-0 items-center gap-1.5">
          <UiBadge v-if="project.isIndexing" variant="warning" size="sm">Indexing</UiBadge>
          <UiBadge v-else-if="isActive" variant="accent" size="sm">Selected</UiBadge>
          <UiBadge
            :variant="project.config?.continuousIndexing ? 'success' : 'neutral'"
            size="sm"
            :title="
              project.config?.continuousIndexing
                ? 'Continuous indexing enabled — watching files automatically'
                : 'Manual indexing only'
            "
          >
            {{ project.config?.continuousIndexing ? 'Watching' : 'Manual' }}
          </UiBadge>
        </div>
      </div>

      <UiProgressBar
        :value="(project.stats?.indexingProgress || 0) * 100"
        :label="project.isIndexing ? 'Indexing progress' : 'Indexed'"
        :variant="project.isIndexing ? 'warning' : 'accent'"
        show-percent
      />

      <dl class="space-y-1.5 text-xs">
        <div class="flex items-center justify-between gap-3">
          <dt class="shrink-0 text-text-muted">Model</dt>
          <dd
            class="flex min-w-0 items-center gap-1.5 font-mono text-text-secondary"
            :title="
              project.config?.embeddingModelInfo
                ? `${getEmbeddingEngineMeta(project.config.embeddingModelInfo.backend, project.config.embeddingModelInfo.sourceType).label} · ${project.config.embeddingModelInfo.displayName || project.config.embeddingModel}`
                : project.config?.embeddingModel
            "
          >
            <EngineIcon
              v-if="project.config?.embeddingModelInfo"
              :backend="project.config.embeddingModelInfo.backend"
              :source-type="project.config.embeddingModelInfo.sourceType"
              class="h-4 w-4 shrink-0 text-text-muted"
            />
            <span class="truncate">
              {{
                cleanModelDisplayName(
                  project.config?.embeddingModelInfo?.displayName,
                  project.config?.embeddingModel
                ) || '—'
              }}
            </span>
          </dd>
        </div>
        <div class="flex items-center justify-between gap-3">
          <dt class="shrink-0 text-text-muted">Root</dt>
          <dd class="truncate font-mono text-text-secondary" :title="project.config?.rootPath">
            {{ project.config?.rootPath || '—' }}
          </dd>
        </div>
        <div class="flex items-center justify-between gap-3">
          <dt class="shrink-0 text-text-muted">Created</dt>
          <dd class="text-text-secondary">{{ formatRelativeDate(project.createdAt) }}</dd>
        </div>
        <div v-if="project.stats?.lastIndexedAtUnix" class="flex items-center justify-between gap-3">
          <dt class="shrink-0 text-text-muted">Last indexed</dt>
          <dd class="text-text-secondary">
            {{ formatRelativeDate(project.stats.lastIndexedAtUnix) }}
          </dd>
        </div>
      </dl>
    </div>

    <template #footer>
      <UiButton
        variant="primary"
        size="sm"
        class="mr-auto"
        @click="emit('go-to-indexing', project)"
      >
        <span>Open</span>
        <ArrowRight class="h-3.5 w-3.5" aria-hidden="true" />
      </UiButton>
      <UiButton
        variant="secondary"
        size="sm"
        data-testid="edit-project-button"
        @click="emit('edit', project)"
      >
        <Pencil class="h-3.5 w-3.5" aria-hidden="true" />
        <span>Edit</span>
      </UiButton>
      <UiButton
        variant="ghost"
        size="sm"
        aria-label="Delete project"
        title="Delete project"
        class="text-text-muted hover:bg-danger-subtle hover:text-danger-text"
        @click="emit('delete', project)"
      >
        <Trash2 class="h-3.5 w-3.5" aria-hidden="true" />
      </UiButton>
    </template>
  </UiCard>
</template>
