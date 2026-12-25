<script setup lang="ts">
import { ClipboardList, FolderOpen } from '@lucide/vue';
import { UiButton, UiFormField, UiInput, UiTextarea } from '../ui';

defineProps<{
  isEditMode: boolean;
  isSaving: boolean;
}>();

const projectName = defineModel<string>('name', { required: true });
const projectSlug = defineModel<string>('slug', { required: true });
const projectRootFolder = defineModel<string>('rootFolder', { required: true });
const projectDescription = defineModel<string>('description', { required: true });

const emit = defineEmits<{
  browseRoot: [];
}>();
</script>

<template>
  <section class="rounded-md border border-border-subtle bg-surface-sidebar/50 p-4">
    <div class="mb-3 flex items-center gap-2 border-b border-border-subtle pb-2.5">
      <ClipboardList class="h-4 w-4 text-accent-hover" aria-hidden="true" />
      <h4 class="text-sm font-semibold text-text-primary">General Information</h4>
    </div>

    <div class="space-y-3.5">
      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
        <UiFormField label="Project Name" for-id="project-name" required>
          <UiInput
            id="project-name"
            v-model="projectName"
            placeholder="My Awesome Project"
            :disabled="isSaving"
          />
        </UiFormField>

        <UiFormField
          :label="isEditMode ? 'ID (immutable)' : 'ID / Slug'"
          for-id="project-slug"
        >
          <UiInput
            id="project-slug"
            v-model="projectSlug"
            :placeholder="isEditMode ? '' : 'Auto-generated'"
            :disabled="isSaving || isEditMode"
          />
        </UiFormField>
      </div>

      <UiFormField
        label="Project Root Folder"
        for-id="project-root"
        required
        hint="This directory becomes the project's root. Include paths are stored relative to it."
      >
        <div class="flex items-center gap-2">
          <UiInput
            id="project-root"
            v-model="projectRootFolder"
            placeholder="/path/to/project"
            class="flex-1 font-mono text-xs"
            readonly
          />
          <UiButton
            variant="secondary"
            size="md"
            :disabled="isSaving"
            @click.stop="emit('browseRoot')"
          >
            <FolderOpen class="h-4 w-4" aria-hidden="true" />
            <span>Browse…</span>
          </UiButton>
        </div>
      </UiFormField>

      <UiFormField label="Description (optional)" for-id="project-description">
        <UiTextarea
          id="project-description"
          v-model="projectDescription"
          placeholder="A brief description of this project..."
          :rows="2"
          :disabled="isSaving"
        />
      </UiFormField>
    </div>
  </section>
</template>
