<script setup lang="ts">
import { ArrowLeft, Plug } from '@lucide/vue';
import type { Component } from 'vue';
import EngineIcon from '../components/embedding/EngineIcon.vue';
import EmbeddingModelsSettings from '../components/EmbeddingModelsSettings.vue';
import LlamaCppRuntimeSettingsCard from '../components/settings/LlamaCppRuntimeSettingsCard.vue';
import McpAvailableToolsCard from '../components/settings/McpAvailableToolsCard.vue';
import McpServerSettingsCard from '../components/settings/McpServerSettingsCard.vue';
import McpServerStatusCard from '../components/settings/McpServerStatusCard.vue';
import OnnxRuntimeSettingsCard from '../components/settings/OnnxRuntimeSettingsCard.vue';
import { UiButton } from '../components/ui';
import { useNavigation, type SettingsSectionId } from '../composables/useNavigation';
import type { EmbeddingEngineKey } from '../lib/embeddingEngine';

interface SettingsSection {
  id: SettingsSectionId;
  label: string;
  description: string;
  icon?: Component;
  engine?: EmbeddingEngineKey;
}

interface SettingsGroup {
  label: string;
  items: SettingsSection[];
}

const sectionGroups: SettingsGroup[] = [
  {
    label: 'Embeddings',
    items: [
      {
        id: 'llamacpp',
        label: 'llama.cpp',
        description: 'GGUF runtime and models',
        engine: 'llamacpp',
      },
      {
        id: 'onnx',
        label: 'ONNX Runtime',
        description: 'ONNX and FastEmbed models',
        engine: 'onnx',
      },
    ],
  },
  {
    label: 'Server',
    items: [
      {
        id: 'mcp',
        label: 'MCP Server',
        description: 'Enable server, binding, and tools',
        icon: Plug,
      },
    ],
  },
];

const { settingsSection, goBack } = useNavigation();
</script>

<template>
  <div class="@container w-full space-y-6 p-6">
    <div class="flex flex-wrap items-center justify-between gap-4 border-b border-border-subtle pb-4">
      <div class="flex items-center gap-3">
        <UiButton variant="ghost" size="sm" aria-label="Go back" @click="goBack">
          <ArrowLeft class="h-4 w-4" aria-hidden="true" />
          <span>Back</span>
        </UiButton>
        <div class="h-6 w-px bg-border-subtle" aria-hidden="true" />
        <h1 class="text-lg font-semibold text-text-primary">Application Settings</h1>
      </div>

      <p class="text-xs text-text-muted">
        Save individual configuration changes before leaving.
      </p>
    </div>

    <div class="flex flex-col gap-6 @[1400px]:flex-row">
      <aside aria-label="Settings sections" class="shrink-0 @[1400px]:w-64">
        <nav class="flex flex-row gap-4 overflow-x-auto @[1400px]:flex-col @[1400px]:gap-5">
          <div
            v-for="group in sectionGroups"
            :key="group.label"
            class="flex flex-row gap-1 @[1400px]:flex-col"
          >
            <p class="hidden px-3 pb-1 text-[10px] font-semibold uppercase tracking-wider text-text-muted @[1400px]:block">
              {{ group.label }}
            </p>
            <button
              v-for="section in group.items"
              :key="section.id"
              type="button"
              :aria-current="settingsSection === section.id ? 'true' : undefined"
              :class="[
                'flex shrink-0 items-center gap-3 rounded-md border px-2.5 py-2 text-left transition-colors cursor-pointer',
                settingsSection === section.id
                  ? 'border-accent-border bg-accent-subtle text-text-primary'
                  : 'border-transparent text-text-secondary hover:bg-surface-panel hover:text-text-primary',
              ]"
              @click="settingsSection = section.id"
            >
              <span
                :class="[
                  'flex h-8 w-8 shrink-0 items-center justify-center rounded-md border transition-colors',
                  settingsSection === section.id
                    ? 'border-accent-border/60 bg-accent-subtle text-accent-hover'
                    : 'border-border-subtle bg-surface-sidebar text-text-muted',
                ]"
                aria-hidden="true"
              >
                <EngineIcon
                  v-if="section.engine"
                  :engine="section.engine"
                  class="h-4 w-4"
                />
                <component
                  v-else
                  :is="section.icon"
                  class="h-4 w-4"
                />
              </span>
              <span class="min-w-0">
                <span class="block text-sm font-medium">{{ section.label }}</span>
                <span class="hidden text-[11px] text-text-muted @[1400px]:block">
                  {{ section.description }}
                </span>
              </span>
            </button>
          </div>
        </nav>
      </aside>

      <section class="min-w-0 flex-1 space-y-4">
        <template v-if="settingsSection === 'llamacpp'">
          <LlamaCppRuntimeSettingsCard />
          <EmbeddingModelsSettings :key="'llamacpp'" backend-filter="llamacpp" />
        </template>

        <template v-else-if="settingsSection === 'onnx'">
          <OnnxRuntimeSettingsCard />
          <EmbeddingModelsSettings :key="'onnx'" backend-filter="onnx" />
        </template>

        <template v-else-if="settingsSection === 'mcp'">
          <McpServerStatusCard />
          <McpServerSettingsCard />
          <McpAvailableToolsCard />
        </template>
      </section>
    </div>
  </div>
</template>
