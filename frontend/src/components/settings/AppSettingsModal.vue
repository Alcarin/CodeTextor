<script setup lang="ts">
import EmbeddingModelsSettings from '../EmbeddingModelsSettings.vue';
import { UiButton, UiModal } from '../ui';
import LlamaCppRuntimeSettingsCard from './LlamaCppRuntimeSettingsCard.vue';
import McpServerSettingsCard from './McpServerSettingsCard.vue';
import OnnxRuntimeSettingsCard from './OnnxRuntimeSettingsCard.vue';

defineProps<{
  open: boolean;
}>();

const emit = defineEmits<{
  close: [];
}>();
</script>

<template>
  <UiModal
    :open="open"
    title="Application Settings"
    eyebrow="Global Configuration"
    size="xl"
    @close="emit('close')"
  >
    <div class="space-y-4">
      <LlamaCppRuntimeSettingsCard />
      <OnnxRuntimeSettingsCard />
      <McpServerSettingsCard />
      <EmbeddingModelsSettings />
    </div>

    <template #footer>
      <span class="mr-auto text-xs text-text-muted">
        Save individual sections above before closing.
      </span>
      <UiButton variant="secondary" @click="emit('close')">Close</UiButton>
    </template>
  </UiModal>
</template>
