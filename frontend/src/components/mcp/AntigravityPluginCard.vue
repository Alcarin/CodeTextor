<script setup lang="ts">
import { Check, Copy, FolderPlus, Loader2 } from '@lucide/vue';
import { useClipboard } from '@vueuse/core';
import { computed, onMounted, ref, watch } from 'vue';
import { toast } from 'vue-sonner';
import { backend, type models } from '../../api/backend';
import { UiAlert, UiButton } from '../ui';

const props = defineProps<{
  projectId: string;
  projectServerUrl: string;
  host: string;
  hasProject: boolean;
}>();

const { copy } = useClipboard();
const isInstalling = ref(false);
const copiedGitignore = ref(false);
const status = ref<models.PluginInstallStatus | null>(null);
const installResult = ref<models.AntigravityPluginInstallResult | null>(null);
const installError = ref<string | null>(null);

const refreshStatus = async () => {
  if (!props.hasProject) {
    status.value = null;
    return;
  }
  try {
    status.value = await backend.getAntigravityPluginStatus(props.projectId);
  } catch {
    status.value = null;
  }
};

onMounted(refreshStatus);
watch(
  () => [props.projectId, props.hasProject],
  () => {
    installResult.value = null;
    installError.value = null;
    refreshStatus();
  }
);

const sanitizeSlug = (raw: string): string => {
  const cleaned = raw
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9-]+/g, '-')
    .replace(/-{2,}/g, '-')
    .replace(/^-+|-+$/g, '');
  return cleaned || 'project';
};

const isLocalHost = (rawHost: string): boolean => {
  const trimmed = rawHost.trim().toLowerCase().replace(/^\[|\]$/g, '');
  if (!trimmed) return true;
  if (
    trimmed === 'localhost' ||
    trimmed.endsWith('.localhost') ||
    trimmed.endsWith('.local') ||
    trimmed === '::1' ||
    trimmed === '0.0.0.0' ||
    trimmed.startsWith('127.')
  ) {
    return true;
  }
  return false;
};

const pluginName = computed(() => `codetextor-${sanitizeSlug(props.projectId)}`);
const pluginRelativePath = computed(() => `.agents/plugins/${pluginName.value}`);
const gitignoreEntry = computed(() => `${pluginRelativePath.value}/`);
const isLocal = computed(() => installResult.value?.isLocal ?? isLocalHost(props.host));

const isInstalled = computed(() => Boolean(installResult.value) || Boolean(status.value?.installed));
const updateAvailable = computed(() => Boolean(status.value?.updateAvailable) && !installResult.value);
const buttonLabel = computed(() => {
  if (!isInstalled.value) return 'Create Plugin & Skill';
  if (updateAvailable.value) return 'Update Plugin & Skill';
  return 'Reinstall';
});

const copyGitignore = async () => {
  await copy(gitignoreEntry.value);
  copiedGitignore.value = true;
  toast.success('.gitignore entry copied to clipboard');
  setTimeout(() => {
    copiedGitignore.value = false;
  }, 1500);
};

const installPlugin = async () => {
  if (!props.hasProject || isInstalling.value) return;
  isInstalling.value = true;
  installError.value = null;
  try {
    const result = await backend.installAntigravityPlugin(props.projectId);
    installResult.value = result;
    status.value = {
      installed: true,
      installedVersion: result.templateVersion ?? status.value?.latestVersion ?? '',
      latestVersion: result.templateVersion ?? status.value?.latestVersion ?? '',
      updateAvailable: false,
      relativePath: result.relativePath,
    };
    toast.success(`Antigravity plugin installed at ${result.relativePath}`);
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err);
    installError.value = message;
    toast.error(`Failed to install plugin: ${message}`);
  } finally {
    isInstalling.value = false;
  }
};
</script>

<template>
  <div class="space-y-3 rounded-sm border border-border-subtle bg-surface-sidebar/60 p-3">
    <div class="flex flex-wrap items-start justify-between gap-2">
      <div class="space-y-0.5">
        <span class="text-xs font-medium text-text-primary">Antigravity Workspace Plugin (MCP + Rule + Skill)</span>
        <p class="text-[11px] text-text-muted">
          Generates <code class="font-mono text-accent-hover">{{ pluginRelativePath }}/</code> with
          <code class="font-mono">plugin.json</code>,
          <code class="font-mono">assets/logo.png</code>,
          <code class="font-mono">mcp_config.json</code> (<code class="font-mono">{{ projectServerUrl }}</code>),
          <code class="font-mono">rules/AGENTS.md</code>, and
          <code class="font-mono">skills/codetextor/SKILL.md</code>.
        </p>
        <p v-if="status?.installed && !updateAvailable && !installResult" class="text-[11px] text-text-secondary">
          Installed · v{{ status.installedVersion || status.latestVersion }}
        </p>
      </div>
      <UiButton
        :variant="isInstalled && !updateAvailable ? 'secondary' : 'primary'"
        size="xs"
        :disabled="!hasProject || isInstalling"
        @click="installPlugin"
      >
        <Loader2 v-if="isInstalling" class="h-3.5 w-3.5 animate-spin" aria-hidden="true" />
        <FolderPlus v-else class="h-3.5 w-3.5" aria-hidden="true" />
        <span>{{ buttonLabel }}</span>
      </UiButton>
    </div>

    <UiAlert v-if="updateAvailable && status" variant="warning" title="Plugin update available">
      <span>
        Installed template
        <code class="font-mono text-[11px]">{{ status.installedVersion ? `v${status.installedVersion}` : 'legacy (unversioned)' }}</code>
        can be updated to
        <code class="font-mono text-[11px]">v{{ status.latestVersion }}</code>.
      </span>
    </UiAlert>

    <UiAlert v-if="isLocal" variant="warning" title="Add this plugin folder to .gitignore">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <span>
          The MCP host/port is local to this machine (<code class="font-mono text-[11px]">{{ host }}</code>),
          so you should ignore <code class="font-mono text-[11px]">{{ gitignoreEntry }}</code> in Git.
        </span>
        <UiButton variant="secondary" size="xs" @click="copyGitignore">
          <Check v-if="copiedGitignore" class="h-3.5 w-3.5 text-success-text" aria-hidden="true" />
          <Copy v-else class="h-3.5 w-3.5" aria-hidden="true" />
          <span>{{ copiedGitignore ? 'Copied' : 'Copy .gitignore entry' }}</span>
        </UiButton>
      </div>
    </UiAlert>

    <UiAlert v-if="installError" variant="danger" title="Installation failed">
      <span>{{ installError }}</span>
    </UiAlert>

    <UiAlert v-if="installResult" variant="success" title="Plugin installed in project root">
      <span>
        Created <code class="font-mono text-[11px]">{{ installResult.relativePath }}</code>
        ({{ installResult.files?.length ?? 0 }} files<span v-if="installResult.templateVersion"> · v{{ installResult.templateVersion }}</span>).
        Reload Antigravity IDE or start a new chat to pick up the MCP tools.
      </span>
    </UiAlert>
  </div>
</template>
