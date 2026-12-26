<script setup lang="ts">
import { Check, Copy, FilePlus2, Loader2 } from '@lucide/vue';
import { useClipboard } from '@vueuse/core';
import { computed, ref, watch } from 'vue';
import { toast } from 'vue-sonner';
import { backend, type models } from '../../api/backend';
import { UiAlert, UiButton } from '../ui';

const props = defineProps<{
  projectId: string;
  client: 'claude' | 'gemini' | 'cursor' | 'vscode' | 'codex';
  targetFile: string;
  host: string;
  hasProject: boolean;
  label?: string;
}>();

const { copy } = useClipboard();
const isInstalling = ref(false);
const copiedGitignore = ref(false);
const installResult = ref<models.AntigravityPluginInstallResult | null>(null);
const installError = ref<string | null>(null);

watch(
  () => [props.projectId, props.client],
  () => {
    installResult.value = null;
    installError.value = null;
  }
);

const isLocalHost = (rawHost: string): boolean => {
  const trimmed = rawHost.trim().toLowerCase().replace(/^\[|\]$/g, '');
  if (!trimmed) return true;
  return (
    trimmed === 'localhost' ||
    trimmed.endsWith('.localhost') ||
    trimmed.endsWith('.local') ||
    trimmed === '::1' ||
    trimmed === '0.0.0.0' ||
    trimmed.startsWith('127.')
  );
};

const isLocal = computed(() => installResult.value?.isLocal ?? isLocalHost(props.host));

const copyGitignore = async () => {
  await copy(props.targetFile);
  copiedGitignore.value = true;
  toast.success('.gitignore entry copied to clipboard');
  setTimeout(() => {
    copiedGitignore.value = false;
  }, 1500);
};

const installConfig = async () => {
  if (!props.hasProject || isInstalling.value) return;
  isInstalling.value = true;
  installError.value = null;
  try {
    const result = await backend.installProjectMCPConfig(props.projectId, props.client);
    installResult.value = result;
    toast.success(`Updated ${result.relativePath}`);
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err);
    installError.value = message;
    toast.error(`Failed to update ${props.targetFile}: ${message}`);
  } finally {
    isInstalling.value = false;
  }
};
</script>

<template>
  <div class="space-y-2.5 rounded-sm border border-border-subtle bg-surface-sidebar/60 p-3">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div class="space-y-0.5">
        <span class="text-xs font-medium text-text-primary">
          {{ label ?? `Configure ${targetFile}` }}
        </span>
        <p class="text-[11px] text-text-muted">
          Safely merges into <code class="font-mono text-accent-hover">{{ targetFile }}</code> without overwriting existing servers.
        </p>
      </div>
      <UiButton
        variant="primary"
        size="xs"
        :disabled="!hasProject || isInstalling"
        @click="installConfig"
      >
        <Loader2 v-if="isInstalling" class="h-3.5 w-3.5 animate-spin" aria-hidden="true" />
        <FilePlus2 v-else class="h-3.5 w-3.5" aria-hidden="true" />
        <span>{{ installResult ? 'Update Config' : 'Add to Project' }}</span>
      </UiButton>
    </div>

    <UiAlert v-if="isLocal" variant="warning" title="Add this file to .gitignore">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <span>
          The MCP host/port is local (<code class="font-mono text-[11px]">{{ host }}</code>),
          so avoid committing <code class="font-mono text-[11px]">{{ targetFile }}</code>.
        </span>
        <UiButton variant="secondary" size="xs" @click="copyGitignore">
          <Check v-if="copiedGitignore" class="h-3.5 w-3.5 text-success-text" aria-hidden="true" />
          <Copy v-else class="h-3.5 w-3.5" aria-hidden="true" />
          <span>{{ copiedGitignore ? 'Copied' : 'Copy .gitignore entry' }}</span>
        </UiButton>
      </div>
    </UiAlert>

    <UiAlert v-if="installError" variant="danger" title="Could not update config">
      <span>{{ installError }}</span>
    </UiAlert>

    <UiAlert v-if="installResult" variant="success" title="Project config updated">
      <span>
        Merged <code class="font-mono text-[11px]">{{ installResult.pluginName }}</code> into
        <code class="font-mono text-[11px]">{{ installResult.relativePath }}</code>.
      </span>
    </UiAlert>
  </div>
</template>
