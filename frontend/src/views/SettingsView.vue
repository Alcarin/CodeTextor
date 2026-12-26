<script setup lang="ts">
import { ArrowLeft, Cpu, Plug } from '@lucide/vue';
import type { Component } from 'vue';
import EmbeddingModelsSettings from '../components/EmbeddingModelsSettings.vue';
import LlamaCppRuntimeSettingsCard from '../components/settings/LlamaCppRuntimeSettingsCard.vue';
import McpAvailableToolsCard from '../components/settings/McpAvailableToolsCard.vue';
import McpServerSettingsCard from '../components/settings/McpServerSettingsCard.vue';
import McpServerStatusCard from '../components/settings/McpServerStatusCard.vue';
import OnnxRuntimeSettingsCard from '../components/settings/OnnxRuntimeSettingsCard.vue';
import { UiButton } from '../components/ui';
import { useNavigation, type SettingsSectionId } from '../composables/useNavigation';

interface SettingsSection {
  id: SettingsSectionId;
  label: string;
  description: string;
  icon: Component;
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
        icon: Cpu,
      },
      {
        id: 'onnx',
        label: 'ONNX Runtime',
        description: 'FastEmbed runtime and models',
        icon: Cpu,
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
  <div class="w-full space-y-6 p-6">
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

    <div class="flex flex-col gap-6 lg:flex-row">
      <aside aria-label="Settings sections" class="shrink-0 lg:w-64">
        <nav class="flex flex-row gap-4 overflow-x-auto lg:flex-col lg:gap-5">
          <div
            v-for="group in sectionGroups"
            :key="group.label"
            class="flex flex-row gap-1 lg:flex-col"
          >
            <p class="hidden px-3 pb-1 text-[10px] font-semibold uppercase tracking-wider text-text-muted lg:block">
              {{ group.label }}
            </p>
            <button
              v-for="section in group.items"
              :key="section.id"
              type="button"
              :aria-current="settingsSection === section.id ? 'true' : undefined"
              :class="[
                'flex shrink-0 items-start gap-3 rounded-md border px-3 py-2.5 text-left transition-colors cursor-pointer',
                settingsSection === section.id
                  ? 'border-accent-border bg-accent-subtle text-text-primary'
                  : 'border-transparent text-text-secondary hover:bg-surface-panel hover:text-text-primary',
              ]"
              @click="settingsSection = section.id"
            >
              <component
                :is="section.icon"
                :class="[
                  'mt-0.5 h-4 w-4 shrink-0',
                  settingsSection === section.id ? 'text-accent-hover' : 'text-text-muted',
                ]"
                aria-hidden="true"
              />
              <span class="min-w-0">
                <span class="block text-sm font-medium">{{ section.label }}</span>
                <span class="hidden text-[11px] text-text-muted lg:block">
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
