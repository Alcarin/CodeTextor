<script setup lang="ts">
import type { Project } from '../types';
import { UiAlert, UiConfirmDialog } from './ui';

defineProps<{
  project: Project;
}>();

const emit = defineEmits<{
  confirm: [];
  cancel: [];
}>();
</script>

<template>
  <UiConfirmDialog
    :open="true"
    title="Delete Project?"
    confirm-label="Delete Project"
    cancel-label="Cancel"
    variant="danger"
    @confirm="emit('confirm')"
    @cancel="emit('cancel')"
  >
    <UiAlert variant="danger" :title="`Are you sure you want to delete &quot;${project.name}&quot;?`">
      <p class="mb-2">This will permanently remove:</p>
      <ul class="list-disc space-y-1 pl-4">
        <li>
          Database file:
          <code class="rounded-xs bg-surface-input px-1.5 py-0.5 font-mono text-[11px] text-text-primary">
            indexes/{{ project.id }}.db
          </code>
        </li>
        <li>All indexed chunks and embeddings</li>
        <li>Project configuration</li>
      </ul>
      <p class="mt-2 font-semibold">This action cannot be undone.</p>
    </UiAlert>
  </UiConfirmDialog>
</template>
