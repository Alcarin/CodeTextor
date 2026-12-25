<script setup lang="ts">
import { Check, Copy } from '@lucide/vue';
import { useClipboard } from '@vueuse/core';
import { computed, ref } from 'vue';
import { toast } from 'vue-sonner';
import { UiBadge, UiButton, UiCard, UiTabs, type TabItem } from '../ui';

const props = defineProps<{
  projectId: string;
  projectServerUrl: string;
  projectLabel: string;
  hasProject: boolean;
}>();

const { copy } = useClipboard();
const copiedKey = ref('');

const copySnippet = async (key: string, text: string, label: string) => {
  await copy(text);
  copiedKey.value = key;
  toast.success(`${label} copied to clipboard`);
  setTimeout(() => {
    if (copiedKey.value === key) copiedKey.value = '';
  }, 1500);
};

const tabs: TabItem[] = [
  { value: 'claude', label: 'Claude Code' },
  { value: 'gemini', label: 'Gemini / Antigravity' },
  { value: 'ide', label: 'VS Code / Cursor' },
  { value: 'codex', label: 'Codex CLI' },
];

const snippets = computed(() => ({
  claudeCli: `claude mcp add --transport http codetextor-${props.projectId} ${props.projectServerUrl}`,
  claudeJson: JSON.stringify(
    { mcpServers: { [`codetextor-${props.projectId}`]: { type: 'http', url: props.projectServerUrl } } },
    null,
    2
  ),
  geminiCli: `gemini mcp add --transport http codetextor-${props.projectId} ${props.projectServerUrl}`,
  antigravityJson: JSON.stringify(
    { mcpServers: { [`codetextor-${props.projectId}`]: { serverURL: props.projectServerUrl } } },
    null,
    2
  ),
  ideJson: JSON.stringify(
    { mcpServers: { [`codetextor-${props.projectId}`]: { type: 'http', url: props.projectServerUrl } } },
    null,
    2
  ),
  codexToml: `[mcp_servers.codetextor-${props.projectId}]\nurl = "${props.projectServerUrl}"\ntransport = "http"\nenabled = true\n\n[features]\nrmcp_client = true`,
}));
</script>

<template>
  <UiCard>
    <template #header>
      <div class="space-y-0.5">
        <h3 class="text-sm font-semibold text-text-primary">Connection Information</h3>
        <p class="text-xs text-text-secondary">
          Project endpoint:
          <span :class="hasProject ? 'text-text-primary' : 'text-text-muted'">
            {{ projectLabel }}
          </span>
        </p>
      </div>
      <UiBadge :variant="hasProject ? 'accent' : 'neutral'" size="sm">HTTP</UiBadge>
    </template>

    <div class="space-y-4">
      <div class="flex items-center justify-between gap-2 rounded-sm border border-border-default bg-surface-input px-3 py-2">
        <code class="truncate font-mono text-xs text-accent-hover">{{ projectServerUrl }}</code>
        <UiButton
          variant="ghost"
          size="xs"
          @click="copySnippet('url', projectServerUrl, 'Server URL')"
        >
          <Check v-if="copiedKey === 'url'" class="h-3.5 w-3.5 text-success-text" />
          <Copy v-else class="h-3.5 w-3.5" />
          <span>{{ copiedKey === 'url' ? 'Copied' : 'Copy URL' }}</span>
        </UiButton>
      </div>

      <UiTabs :tabs="tabs" default-value="claude">
        <template #claude>
          <div class="grid grid-cols-1 gap-3 lg:grid-cols-2">
            <div class="space-y-1.5 rounded-sm border border-border-subtle bg-surface-sidebar/60 p-3">
              <div class="flex items-center justify-between">
                <span class="text-xs font-medium text-text-secondary">Claude Code CLI</span>
                <UiButton variant="ghost" size="xs" @click="copySnippet('claudeCli', snippets.claudeCli, 'CLI command')">
                  <Check v-if="copiedKey === 'claudeCli'" class="h-3.5 w-3.5 text-success-text" />
                  <Copy v-else class="h-3.5 w-3.5" />
                </UiButton>
              </div>
              <pre class="overflow-x-auto rounded-xs bg-surface-input p-2.5 font-mono text-[11px] text-text-primary"><code>{{ snippets.claudeCli }}</code></pre>
            </div>

            <div class="space-y-1.5 rounded-sm border border-border-subtle bg-surface-sidebar/60 p-3">
              <div class="flex items-center justify-between">
                <span class="text-xs font-medium text-text-secondary">Claude Code (.mcp.json)</span>
                <UiButton variant="ghost" size="xs" @click="copySnippet('claudeJson', snippets.claudeJson, '.mcp.json')">
                  <Check v-if="copiedKey === 'claudeJson'" class="h-3.5 w-3.5 text-success-text" />
                  <Copy v-else class="h-3.5 w-3.5" />
                </UiButton>
              </div>
              <pre class="overflow-x-auto rounded-xs bg-surface-input p-2.5 font-mono text-[11px] text-text-primary"><code>{{ snippets.claudeJson }}</code></pre>
            </div>
          </div>
        </template>

        <template #gemini>
          <div class="grid grid-cols-1 gap-3 lg:grid-cols-2">
            <div class="space-y-1.5 rounded-sm border border-border-subtle bg-surface-sidebar/60 p-3">
              <div class="flex items-center justify-between">
                <span class="text-xs font-medium text-text-secondary">Gemini CLI</span>
                <UiButton variant="ghost" size="xs" @click="copySnippet('geminiCli', snippets.geminiCli, 'Gemini CLI command')">
                  <Check v-if="copiedKey === 'geminiCli'" class="h-3.5 w-3.5 text-success-text" />
                  <Copy v-else class="h-3.5 w-3.5" />
                </UiButton>
              </div>
              <pre class="overflow-x-auto rounded-xs bg-surface-input p-2.5 font-mono text-[11px] text-text-primary"><code>{{ snippets.geminiCli }}</code></pre>
            </div>

            <div class="space-y-1.5 rounded-sm border border-border-subtle bg-surface-sidebar/60 p-3">
              <div class="flex items-center justify-between">
                <span class="text-xs font-medium text-text-secondary">Antigravity / Gemini (mcp_config.json)</span>
                <UiButton variant="ghost" size="xs" @click="copySnippet('antigravity', snippets.antigravityJson, 'mcp_config.json')">
                  <Check v-if="copiedKey === 'antigravity'" class="h-3.5 w-3.5 text-success-text" />
                  <Copy v-else class="h-3.5 w-3.5" />
                </UiButton>
              </div>
              <pre class="overflow-x-auto rounded-xs bg-surface-input p-2.5 font-mono text-[11px] text-text-primary"><code>{{ snippets.antigravityJson }}</code></pre>
            </div>
          </div>
        </template>

        <template #ide>
          <div class="space-y-1.5 rounded-sm border border-border-subtle bg-surface-sidebar/60 p-3">
            <div class="flex items-center justify-between">
              <span class="text-xs font-medium text-text-secondary">VS Code / Cursor / Windsurf</span>
              <UiButton variant="ghost" size="xs" @click="copySnippet('ideJson', snippets.ideJson, 'IDE config')">
                <Check v-if="copiedKey === 'ideJson'" class="h-3.5 w-3.5 text-success-text" />
                <Copy v-else class="h-3.5 w-3.5" />
              </UiButton>
            </div>
            <pre class="overflow-x-auto rounded-xs bg-surface-input p-2.5 font-mono text-[11px] text-text-primary"><code>{{ snippets.ideJson }}</code></pre>
          </div>
        </template>

        <template #codex>
          <div class="space-y-1.5 rounded-sm border border-border-subtle bg-surface-sidebar/60 p-3">
            <div class="flex items-center justify-between">
              <span class="text-xs font-medium text-text-secondary">Codex CLI (~/.codex/config.toml)</span>
              <UiButton variant="ghost" size="xs" @click="copySnippet('codex', snippets.codexToml, 'Codex config')">
                <Check v-if="copiedKey === 'codex'" class="h-3.5 w-3.5 text-success-text" />
                <Copy v-else class="h-3.5 w-3.5" />
              </UiButton>
            </div>
            <pre class="overflow-x-auto rounded-xs bg-surface-input p-2.5 font-mono text-[11px] text-text-primary"><code>{{ snippets.codexToml }}</code></pre>
          </div>
        </template>
      </UiTabs>
    </div>
  </UiCard>
</template>
