<script setup lang="ts">
import { ArrowRight, Folder, Pencil, Trash2 } from '@lucide/vue';
import {
  cleanModelDisplayName,
  getEmbeddingEngineMeta,
} from '../lib/embeddingEngine';
import { formatRelativeDate } from '../lib/formatters';
import type { Project } from '../types';
import EngineIcon from './embedding/EngineIcon.vue';
import { UiBadge, UiButton, UiProgressBar } from './ui';

defineProps<{
  projects: Project[];
  currentProjectId?: string;
}>();

const emit = defineEmits<{
  'go-to-indexing': [project: Project];
  edit: [project: Project];
  delete: [project: Project];
}>();
</script>

<template>
  <div
    tabindex="0"
    role="region"
    aria-label="Projects list"
    class="@container overflow-x-auto rounded-md border border-border-subtle bg-surface-panel shadow-sm"
  >
    <table class="w-full border-collapse text-left text-xs">
      <thead>
        <tr class="border-b border-border-subtle bg-surface-sidebar/70 text-[11px] font-semibold uppercase tracking-wider text-text-muted">
          <th class="px-3 py-3 @[760px]:px-4">Status</th>
          <th class="px-3 py-3 @[760px]:px-4">Name</th>
          <th class="hidden px-3 py-3 @[800px]:table-cell @[760px]:px-4">Model</th>
          <th class="w-28 px-3 py-3 @[700px]:w-40 @[760px]:px-4">Progress</th>
          <th class="hidden px-3 py-3 @[960px]:table-cell @[760px]:px-4">Created</th>
          <th class="hidden px-3 py-3 @[640px]:table-cell @[760px]:px-4">Last Indexed</th>
          <th class="px-3 py-3 text-right @[760px]:px-4">Actions</th>
        </tr>
      </thead>
      <tbody class="divide-y divide-border-subtle">
        <tr
          v-for="project in projects"
          :key="project.id"
          :class="[
            'transition-colors hover:bg-surface-elevated/60',
            currentProjectId === project.id && 'bg-accent-subtle/40',
          ]"
        >
          <td class="px-3 py-3 @[760px]:px-4">
            <div class="flex flex-wrap items-center gap-1.5">
              <UiBadge v-if="project.isIndexing" variant="warning" size="sm">Indexing</UiBadge>
              <UiBadge v-else-if="currentProjectId === project.id" variant="accent" size="sm">
                Selected
              </UiBadge>
              <UiBadge v-else variant="neutral" size="sm">Idle</UiBadge>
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
          </td>
          <td class="px-3 py-3 @[760px]:px-4">
            <div class="flex items-center gap-2">
              <Folder class="h-4 w-4 shrink-0 text-accent-hover" aria-hidden="true" />
              <span class="font-medium text-text-primary">{{ project.name }}</span>
            </div>
          </td>
          <td
            class="hidden max-w-[180px] px-3 py-3 font-mono text-text-secondary @[800px]:table-cell @[760px]:px-4"
            :title="
              project.config?.embeddingModelInfo
                ? `${getEmbeddingEngineMeta(project.config.embeddingModelInfo.backend, project.config.embeddingModelInfo.sourceType).label} · ${project.config.embeddingModelInfo.displayName || project.config.embeddingModel}`
                : project.config?.embeddingModel
            "
          >
            <div class="flex min-w-0 items-center gap-1.5">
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
            </div>
          </td>
          <td class="px-3 py-3 @[760px]:px-4">
            <UiProgressBar
              :value="(project.stats?.indexingProgress || 0) * 100"
              :variant="project.isIndexing ? 'warning' : 'accent'"
            />
          </td>
          <td class="hidden px-3 py-3 whitespace-nowrap text-text-secondary @[960px]:table-cell @[760px]:px-4">
            {{ formatRelativeDate(project.createdAt) }}
          </td>
          <td class="hidden px-3 py-3 whitespace-nowrap text-text-secondary @[640px]:table-cell @[760px]:px-4">
            {{
              project.stats?.lastIndexedAtUnix
                ? formatRelativeDate(project.stats.lastIndexedAtUnix)
                : 'Never'
            }}
          </td>
          <td class="px-3 py-3 @[760px]:px-4">
            <div class="flex items-center justify-end gap-1.5">
              <UiButton
                variant="primary"
                size="icon"
                title="Go to Indexing"
                aria-label="Go to Indexing"
                @click="emit('go-to-indexing', project)"
              >
                <ArrowRight class="h-3.5 w-3.5" aria-hidden="true" />
              </UiButton>
              <UiButton
                variant="secondary"
                size="icon"
                title="Edit"
                aria-label="Edit project"
                @click="emit('edit', project)"
              >
                <Pencil class="h-3.5 w-3.5" aria-hidden="true" />
              </UiButton>
              <UiButton
                variant="danger"
                size="icon"
                title="Delete"
                aria-label="Delete project"
                @click="emit('delete', project)"
              >
                <Trash2 class="h-3.5 w-3.5" aria-hidden="true" />
              </UiButton>
            </div>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
