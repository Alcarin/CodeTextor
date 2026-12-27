<script setup lang="ts">
import UiButton from './UiButton.vue';
import UiModal from './UiModal.vue';

withDefaults(
  defineProps<{
    open: boolean;
    title: string;
    description?: string;
    confirmLabel?: string;
    cancelLabel?: string;
    variant?: 'danger' | 'primary';
    loading?: boolean;
  }>(),
  {
    confirmLabel: 'Confirm',
    cancelLabel: 'Cancel',
    variant: 'danger',
    loading: false,
  }
);

const emit = defineEmits<{
  'update:open': [value: boolean];
  confirm: [];
  cancel: [];
}>();

function onCancel() {
  emit('update:open', false);
  emit('cancel');
}
</script>

<template>
  <UiModal
    :open="open"
    :title="title"
    :description="description"
    :prevent-close="loading"
    size="sm"
    @update:open="(val) => { if (!val && loading) return; emit('update:open', val); if (!val) emit('cancel'); }"
  >
    <slot />

    <template #footer>
      <UiButton variant="secondary" :disabled="loading" @click="onCancel">
        {{ cancelLabel }}
      </UiButton>
      <UiButton :variant="variant" :loading="loading" @click="emit('confirm')">
        {{ confirmLabel }}
      </UiButton>
    </template>
  </UiModal>
</template>
