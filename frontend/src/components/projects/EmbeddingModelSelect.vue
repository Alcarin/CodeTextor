<script setup lang="ts">
import { Check, ChevronDown } from '@lucide/vue';
import {
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectItemIndicator,
  SelectItemText,
  SelectLabel,
  SelectPortal,
  SelectRoot,
  SelectSeparator,
  SelectTrigger,
  SelectViewport,
} from 'reka-ui';
import { computed } from 'vue';
import {
  cleanModelDisplayName,
  getEmbeddingEngineMeta,
  isFastEmbedModel,
  resolveEmbeddingEngine,
  type EmbeddingEngineKey,
} from '../../lib/embeddingEngine';
import type { EmbeddingModelInfo } from '../../types';
import EngineIcon from '../embedding/EngineIcon.vue';
import { UiBadge } from '../ui';

const props = withDefaults(
  defineProps<{
    modelValue: string;
    models: EmbeddingModelInfo[];
    isLoading?: boolean;
    disabled?: boolean;
    id?: string;
  }>(),
  {
    isLoading: false,
    disabled: false,
    id: 'embedding-model',
  }
);

const emit = defineEmits<{
  'update:modelValue': [value: string];
}>();

const cleanName = (model: EmbeddingModelInfo) =>
  cleanModelDisplayName(model.displayName, model.id);

const backendMeta = (backend?: string, sourceType?: string) => {
  const meta = getEmbeddingEngineMeta(backend, sourceType);
  return { label: meta.shortLabel, variant: meta.badgeVariant };
};

const qualityVariant = (quality?: string) => {
  const q = (quality || '').toLowerCase();
  if (q.includes('excellent') || q.includes('best') || q.includes('very')) return 'success' as const;
  if (q.includes('great') || q.includes('high') || q.includes('strong')) return 'accent' as const;
  return 'neutral' as const;
};

const groups = computed(() => {
  const llamaCpp: EmbeddingModelInfo[] = [];
  const onnx: EmbeddingModelInfo[] = [];

  for (const model of props.models) {
    if (resolveEmbeddingEngine(model.backend, model.sourceType) === 'llamacpp') {
      llamaCpp.push(model);
    } else {
      onnx.push(model);
    }
  }

  return [
    { key: 'llamacpp' as EmbeddingEngineKey, label: 'llama.cpp', subtitle: 'GGUF Runtime', variant: 'accent' as const, items: llamaCpp },
    { key: 'onnx' as EmbeddingEngineKey, label: 'ONNX Runtime', subtitle: 'Local ONNX', variant: 'info' as const, items: onnx },
  ].filter((g) => g.items.length > 0);
});

const selectedModel = computed(() =>
  props.models.find((m) => m.id === props.modelValue) ?? null
);
</script>

<template>
  <SelectRoot
    :model-value="modelValue"
    :disabled="disabled || isLoading || models.length === 0"
    @update:model-value="(val) => emit('update:modelValue', String(val ?? ''))"
  >
    <SelectTrigger
      :id="id"
      aria-label="Embedding Model"
      class="inline-flex h-9 w-full items-center justify-between gap-2 rounded-sm border border-border-default bg-surface-input px-3 text-left text-sm text-text-primary transition-colors cursor-pointer hover:border-border-strong focus:border-accent focus:outline-none focus:ring-2 focus:ring-accent-subtle disabled:cursor-not-allowed disabled:opacity-50"
    >
      <span v-if="isLoading" class="truncate text-xs text-text-muted">Loading models…</span>
      <span v-else-if="selectedModel" class="flex min-w-0 items-center gap-2">
        <UiBadge :variant="backendMeta(selectedModel.backend, selectedModel.sourceType).variant" size="sm">
          <EngineIcon :backend="selectedModel.backend" :source-type="selectedModel.sourceType" class="h-3.5 w-3.5" />
          {{ backendMeta(selectedModel.backend, selectedModel.sourceType).label }}
        </UiBadge>
        <span class="truncate text-sm font-medium text-text-primary">
          {{ cleanName(selectedModel) }}
        </span>
        <UiBadge
          v-if="selectedModel.codeQuality"
          :variant="qualityVariant(selectedModel.codeQuality)"
          size="sm"
        >
          {{ selectedModel.codeQuality }}
        </UiBadge>
        <span class="shrink-0 font-mono text-xs text-text-muted">
          {{ selectedModel.dimension }}d
        </span>
      </span>
      <span v-else class="truncate text-xs text-text-muted">
        {{ models.length === 0 ? 'No downloaded models' : 'Select a model…' }}
      </span>
      <ChevronDown class="h-4 w-4 shrink-0 text-text-secondary" aria-hidden="true" />
    </SelectTrigger>

    <SelectPortal>
      <SelectContent
        position="popper"
        :side-offset="4"
        class="z-[var(--z-dropdown)] max-h-80 min-w-[var(--reka-select-trigger-width)] overflow-hidden rounded-md border border-border-default bg-surface-elevated shadow-md"
      >
        <SelectViewport class="p-1.5">
          <template v-for="(group, gIdx) in groups" :key="group.key">
            <SelectSeparator v-if="gIdx > 0" class="my-1.5 h-px bg-border-subtle" />

            <SelectGroup>
              <SelectLabel class="flex items-center justify-between gap-2 px-2 py-1 text-[11px] font-semibold uppercase tracking-wider text-text-muted">
                <span class="inline-flex items-center gap-1.5">
                  <EngineIcon :engine="group.key" class="h-4 w-4" />
                  <span>{{ group.label }}</span>
                  <span v-if="group.subtitle" class="font-normal normal-case tracking-normal text-text-muted/80">
                    · {{ group.subtitle }}
                  </span>
                </span>
                <UiBadge :variant="group.variant" size="sm">{{ group.items.length }}</UiBadge>
              </SelectLabel>

              <SelectItem
                v-for="model in group.items"
                :key="model.id"
                :value="model.id"
                class="relative flex cursor-pointer select-none items-center justify-between gap-3 rounded-xs py-1.5 pl-7 pr-2.5 text-sm text-text-primary outline-none data-[highlighted]:bg-accent-subtle data-[highlighted]:text-text-primary"
              >
                <SelectItemIndicator class="absolute left-2 inline-flex items-center justify-center">
                  <Check class="h-3.5 w-3.5 text-accent-hover" aria-hidden="true" />
                </SelectItemIndicator>

                <SelectItemText class="min-w-0 truncate text-xs font-medium">
                  {{ cleanName(model) }}
                </SelectItemText>

                <span class="flex shrink-0 items-center gap-1.5">
                  <UiBadge v-if="isFastEmbedModel(model.backend, model.sourceType)" variant="neutral" size="sm">
                    FastEmbed
                  </UiBadge>
                  <UiBadge
                    v-if="model.codeQuality"
                    :variant="qualityVariant(model.codeQuality)"
                    size="sm"
                  >
                    {{ model.codeQuality }}
                  </UiBadge>
                  <UiBadge v-if="model.isMultilingual" variant="info" size="sm">Multi</UiBadge>
                  <span class="font-mono text-[11px] text-text-muted">{{ model.dimension }}d</span>
                </span>
              </SelectItem>
            </SelectGroup>
          </template>
        </SelectViewport>
      </SelectContent>
    </SelectPortal>
  </SelectRoot>
</template>
