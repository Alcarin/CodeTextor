<script setup lang="ts">
import { Check, Copy } from '@lucide/vue';
import { useClipboard } from '@vueuse/core';
import { computed, ref } from 'vue';
import { toast } from 'vue-sonner';
import { UiBadge, UiButton, UiCard, UiTabs, type TabItem } from '../ui';
import AntigravityPluginCard from './AntigravityPluginCard.vue';
import ProjectMcpInstallCard from './ProjectMcpInstallCard.vue';
import SnippetBlock from './SnippetBlock.vue';
import WorkspaceSkillCard from './WorkspaceSkillCard.vue';

const props = defineProps<{
  projectId: string;
  projectServerUrl: string;
  projectLabel: string;
  host: string;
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
  { value: 'antigravity', label: 'Antigravity' },
  { value: 'claude', label: 'Claude Code' },
  { value: 'ide', label: 'VS Code / Cursor' },
  { value: 'codex', label: 'Codex CLI' },
];

const snippets = computed(() => {
  const serverName = `codetextor-${props.projectId}`;
  const basicServerJson = JSON.stringify(
    { mcpServers: { [serverName]: { url: props.projectServerUrl } } },
    null,
    2
  );
  return {
    agyCli: `agy mcp add ${serverName} ${props.projectServerUrl}`,
    antigravityJson: basicServerJson,
    claudeCli: `claude mcp add --transport http ${serverName} ${props.projectServerUrl}`,
    claudeJson: JSON.stringify(
      { mcpServers: { [serverName]: { type: 'http', url: props.projectServerUrl } } },
      null,
      2
    ),
    vscodeMcpJson: basicServerJson,
    cursorJson: basicServerJson,
    windsurfJson: basicServerJson,
    codexCli: `codex mcp add ${serverName} --url ${props.projectServerUrl}`,
    codexToml: `[mcp_servers.${serverName}]\nurl = "${props.projectServerUrl}"`,
  };
});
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

      <UiTabs :tabs="tabs" default-value="antigravity">
        <template #antigravity>
          <div class="grid grid-cols-1 gap-3">
            <AntigravityPluginCard
              :project-id="projectId"
              :project-server-url="projectServerUrl"
              :host="host"
              :has-project="hasProject"
            />
            <SnippetBlock
              title="Antigravity — CLI (agy)"
              :code="snippets.agyCli"
              :copied="copiedKey === 'agyCli'"
              @copy="copySnippet('agyCli', snippets.agyCli, 'agy CLI command')"
            />
            <SnippetBlock
              title="Antigravity — Global manual snippet (~/.gemini/config/mcp_config.json)"
              :code="snippets.antigravityJson"
              :copied="copiedKey === 'antigravity'"
              @copy="copySnippet('antigravity', snippets.antigravityJson, 'mcp_config.json')"
            />
          </div>
        </template>

        <template #claude>
          <div class="grid grid-cols-1 gap-3">
            <ProjectMcpInstallCard
              :project-id="projectId"
              client="claude"
              target-file=".mcp.json"
              :host="host"
              :has-project="hasProject"
              label="Claude Code (.mcp.json)"
            />
            <WorkspaceSkillCard :project-id="projectId" client="claude" :has-project="hasProject" />
            <SnippetBlock
              title="Claude Code — CLI"
              :code="snippets.claudeCli"
              :copied="copiedKey === 'claudeCli'"
              @copy="copySnippet('claudeCli', snippets.claudeCli, 'CLI command')"
            />
            <SnippetBlock
              title="Claude Code — Manual snippet (.mcp.json)"
              :code="snippets.claudeJson"
              :copied="copiedKey === 'claudeJson'"
              @copy="copySnippet('claudeJson', snippets.claudeJson, '.mcp.json')"
            />
          </div>
        </template>

        <template #ide>
          <div class="grid grid-cols-1 gap-3">
            <ProjectMcpInstallCard
              :project-id="projectId"
              client="claude"
              target-file=".mcp.json"
              :host="host"
              :has-project="hasProject"
              label="VS Code / Copilot (.mcp.json)"
            />
            <ProjectMcpInstallCard
              :project-id="projectId"
              client="cursor"
              target-file=".cursor/mcp.json"
              :host="host"
              :has-project="hasProject"
              label="Cursor (.cursor/mcp.json)"
            />
            <WorkspaceSkillCard :project-id="projectId" client="agents" :has-project="hasProject" />
            <SnippetBlock
              title="VS Code / Copilot — Manual snippet (.mcp.json)"
              :code="snippets.vscodeMcpJson"
              :copied="copiedKey === 'vscodeMcpJson'"
              @copy="copySnippet('vscodeMcpJson', snippets.vscodeMcpJson, '.mcp.json')"
            />
            <SnippetBlock
              title="Cursor — Manual snippet (.cursor/mcp.json)"
              :code="snippets.cursorJson"
              :copied="copiedKey === 'cursorJson'"
              @copy="copySnippet('cursorJson', snippets.cursorJson, '.cursor/mcp.json')"
            />
            <SnippetBlock
              title="Windsurf — Global manual snippet (~/.codeium/windsurf/mcp_config.json)"
              :code="snippets.windsurfJson"
              :copied="copiedKey === 'windsurfJson'"
              @copy="copySnippet('windsurfJson', snippets.windsurfJson, 'Windsurf mcp_config.json')"
            />
          </div>
        </template>

        <template #codex>
          <div class="grid grid-cols-1 gap-3">
            <ProjectMcpInstallCard
              :project-id="projectId"
              client="codex"
              target-file=".codex/config.toml"
              :host="host"
              :has-project="hasProject"
              label="Codex CLI (.codex/config.toml)"
            />
            <WorkspaceSkillCard :project-id="projectId" client="agents" :has-project="hasProject" />
            <SnippetBlock
              title="Codex — CLI"
              :code="snippets.codexCli"
              :copied="copiedKey === 'codexCli'"
              @copy="copySnippet('codexCli', snippets.codexCli, 'Codex CLI command')"
            />
            <SnippetBlock
              title="Codex — Manual snippet (.codex/config.toml)"
              :code="snippets.codexToml"
              :copied="copiedKey === 'codex'"
              @copy="copySnippet('codex', snippets.codexToml, 'Codex config')"
            />
          </div>
        </template>
      </UiTabs>
    </div>
  </UiCard>
</template>
