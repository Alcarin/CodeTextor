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
  <div class="overflow-x-auto rounded-md border border-border-subtle bg-surface-panel shadow-sm">
    <table class="w-full border-collapse text-left text-xs">
      <thead>
        <tr class="border-b border-border-subtle bg-surface-sidebar/70 text-[11px] font-semibold uppercase tracking-wider text-text-muted">
          <th class="px-4 py-3">Status</th>
          <th class="px-4 py-3">Name</th>
          <th class="px-4 py-3">Model</th>
          <th class="w-40 px-4 py-3">Progress</th>
          <th class="px-4 py-3">Created</th>
          <th class="px-4 py-3">Last Indexed</th>
          <th class="px-4 py-3 text-right">Actions</th>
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
          <td class="px-4 py-3">
            <UiBadge v-if="project.isIndexing" variant="warning" size="sm">Indexing</UiBadge>
            <UiBadge v-else-if="currentProjectId === project.id" variant="accent" size="sm">
              Active
            </UiBadge>
            <UiBadge v-else variant="neutral" size="sm">Idle</UiBadge>
          </td>
          <td class="px-4 py-3">
            <div class="flex items-center gap-2">
              <Folder class="h-4 w-4 shrink-0 text-accent-hover" aria-hidden="true" />
              <span class="font-medium text-text-primary">{{ project.name }}</span>
            </div>
          </td>
          <td
            class="max-w-[180px] px-4 py-3 font-mono text-text-secondary"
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
          <td class="px-4 py-3">
            <UiProgressBar
              :value="(project.stats?.indexingProgress || 0) * 100"
              :variant="project.isIndexing ? 'warning' : 'accent'"
            />
          </td>
          <td class="px-4 py-3 text-text-secondary">
            {{ formatRelativeDate(project.createdAt) }}
          </td>
          <td class="px-4 py-3 text-text-secondary">
            {{
              project.stats?.lastIndexedAtUnix
                ? formatRelativeDate(project.stats.lastIndexedAtUnix)
                : 'Never'
            }}
          </td>
          <td class="px-4 py-3">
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
