<script setup lang="ts">
import { reactive } from 'vue';
import { UiButton, UiFormField, UiInput, UiTextarea } from '../ui';

export interface CustomModelFormData {
  id: string;
  displayName: string;
  description: string;
  dimension: number;
  diskSizeMB: number;
  ramMB: number;
  cpuLatencyMs: number;
  isMultilingual: boolean;
  codeQuality: string;
  notes: string;
  sourceType: string;
  sourceUri: string;
  license: string;
  codeFocus: string;
  maxSequenceLength: number;
  queryPrefix: string;
  passagePrefix: string;
}

defineProps<{
  isSaving: boolean;
}>();

const emit = defineEmits<{
  submit: [data: CustomModelFormData];
  cancel: [];
}>();

const form = reactive<CustomModelFormData>({
  id: '',
  displayName: '',
  description: '',
  dimension: 384,
  diskSizeMB: 0,
  ramMB: 0,
  cpuLatencyMs: 0,
  isMultilingual: false,
  codeQuality: 'good',
  notes: '',
  sourceType: 'custom',
  sourceUri: '',
  license: '',
  codeFocus: 'general',
  maxSequenceLength: 512,
  queryPrefix: '',
  passagePrefix: '',
});

const selectClass =
  'h-9 w-full rounded-sm border border-border-default bg-surface-input px-3 text-sm text-text-primary focus:border-accent focus:outline-none focus:ring-2 focus:ring-accent-subtle';
</script>

<template>
  <form
    class="custom-model-form space-y-3.5 rounded-md border border-border-default bg-surface-sidebar/60 p-4"
    @submit.prevent="emit('submit', { ...form })"
  >
    <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
      <UiFormField label="Display name" required>
        <UiInput v-model="form.displayName" placeholder="Model name" required />
      </UiFormField>
      <UiFormField label="Model ID / slug">
        <UiInput v-model="form.id" placeholder="hf-org/model" />
      </UiFormField>
      <UiFormField label="Dimension" required>
        <input
          v-model.number="form.dimension"
          type="number"
          min="1"
          required
          class="h-9 w-full rounded-sm border border-border-default bg-surface-input px-3 text-sm text-text-primary focus:border-accent focus:outline-none focus:ring-2 focus:ring-accent-subtle"
        />
      </UiFormField>
      <UiFormField label="Disk size (MB)">
        <input
          v-model.number="form.diskSizeMB"
          type="number"
          min="0"
          step="1"
          class="h-9 w-full rounded-sm border border-border-default bg-surface-input px-3 text-sm text-text-primary focus:border-accent focus:outline-none"
        />
      </UiFormField>
      <UiFormField label="RAM (MB)">
        <input
          v-model.number="form.ramMB"
          type="number"
          min="0"
          step="1"
          class="h-9 w-full rounded-sm border border-border-default bg-surface-input px-3 text-sm text-text-primary focus:border-accent focus:outline-none"
        />
      </UiFormField>
      <UiFormField label="Latency (ms @512 tok)">
        <input
          v-model.number="form.cpuLatencyMs"
          type="number"
          min="0"
          step="1"
          class="h-9 w-full rounded-sm border border-border-default bg-surface-input px-3 text-sm text-text-primary focus:border-accent focus:outline-none"
        />
      </UiFormField>
      <UiFormField label="Code quality">
        <select v-model="form.codeQuality" :class="selectClass">
          <option value="excellent">Excellent</option>
          <option value="great">Great</option>
          <option value="good">Good</option>
          <option value="fair">Fair</option>
        </select>
      </UiFormField>
      <UiFormField label="Code focus">
        <select v-model="form.codeFocus" :class="selectClass">
          <option value="general">General</option>
          <option value="code">Code</option>
          <option value="docs">Docs</option>
        </select>
      </UiFormField>
      <UiFormField label="Source type">
        <select v-model="form.sourceType" :class="selectClass">
          <option value="gguf">GGUF (llama.cpp)</option>
          <option value="huggingface">Hugging Face</option>
          <option value="onnx">ONNX</option>
          <option value="custom">Custom</option>
        </select>
      </UiFormField>
      <UiFormField label="Source URL / path">
        <UiInput v-model="form.sourceUri" placeholder="https://huggingface.co/..." />
      </UiFormField>
      <UiFormField label="License">
        <UiInput v-model="form.license" placeholder="Apache-2.0" />
      </UiFormField>
      <UiFormField label="Max sequence length">
        <input
          v-model.number="form.maxSequenceLength"
          type="number"
          min="64"
          step="64"
          class="h-9 w-full rounded-sm border border-border-default bg-surface-input px-3 text-sm text-text-primary focus:border-accent focus:outline-none"
        />
      </UiFormField>
      <UiFormField label="Query prefix">
        <UiInput v-model="form.queryPrefix" placeholder="e.g. query: " />
      </UiFormField>
      <UiFormField label="Passage prefix">
        <UiInput v-model="form.passagePrefix" placeholder="e.g. passage: " />
      </UiFormField>
      <div class="flex items-end pb-2">
        <label class="inline-flex cursor-pointer items-center gap-2 text-xs text-text-secondary">
          <input v-model="form.isMultilingual" type="checkbox" class="accent-accent" />
          <span>Multilingual</span>
        </label>
      </div>
    </div>

    <UiFormField label="Notes">
      <UiTextarea v-model="form.notes" :rows="2" placeholder="Optional notes" />
    </UiFormField>

    <div class="flex items-center justify-end gap-2 pt-1">
      <UiButton variant="ghost" size="sm" :disabled="isSaving" @click="emit('cancel')">
        Cancel
      </UiButton>
      <UiButton type="submit" variant="primary" size="sm" :loading="isSaving">
        {{ isSaving ? 'Saving…' : 'Save model' }}
      </UiButton>
    </div>
  </form>
</template>
