<script setup lang="ts">
import { BookOpen, Loader2 } from '@lucide/vue';
import { computed, onMounted, ref, watch } from 'vue';
import { toast } from 'vue-sonner';
import { backend, type models } from '../../api/backend';
import { UiAlert, UiButton } from '../ui';

const props = defineProps<{
  projectId: string;
  client: 'claude' | 'agents';
  hasProject: boolean;
}>();

const isInstalling = ref(false);
const status = ref<models.PluginInstallStatus | null>(null);
const installResult = ref<models.AntigravityPluginInstallResult | null>(null);
const installError = ref<string | null>(null);

const refreshStatus = async () => {
  if (!props.hasProject) {
    status.value = null;
    return;
  }
  try {
    status.value = await backend.getWorkspaceSkillStatus(props.projectId, props.client);
  } catch {
    status.value = null;
  }
};

onMounted(refreshStatus);
watch(
  () => [props.projectId, props.client, props.hasProject],
  () => {
    installResult.value = null;
    installError.value = null;
    refreshStatus();
  }
);

const targetPath = computed(() =>
  props.client === 'claude'
    ? '.claude/skills/codetextor/SKILL.md'
    : '.agents/skills/codetextor/SKILL.md'
);

const isInstalled = computed(() => Boolean(installResult.value) || Boolean(status.value?.installed));
const updateAvailable = computed(() => Boolean(status.value?.updateAvailable) && !installResult.value);
const buttonLabel = computed(() => {
  if (!isInstalled.value) return 'Create Skill';
  if (updateAvailable.value) return 'Update Skill';
  return 'Reinstall';
});

const installSkill = async () => {
  if (!props.hasProject || isInstalling.value) return;
  isInstalling.value = true;
  installError.value = null;
  try {
    const result = await backend.installWorkspaceSkill(props.projectId, props.client);
    installResult.value = result;
    status.value = {
      installed: true,
      installedVersion: result.templateVersion ?? status.value?.latestVersion ?? '',
      latestVersion: result.templateVersion ?? status.value?.latestVersion ?? '',
      updateAvailable: false,
      relativePath: result.files?.[0] ?? targetPath.value,
    };
    toast.success(`Skill installed at ${result.files?.[0] ?? targetPath.value}`);
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err);
    installError.value = message;
    toast.error(`Failed to install skill: ${message}`);
  } finally {
    isInstalling.value = false;
  }
};
</script>

<template>
  <div class="space-y-3 rounded-sm border border-border-subtle bg-surface-sidebar/60 p-3">
    <div class="flex flex-wrap items-start justify-between gap-2">
      <div class="space-y-0.5">
        <span class="text-xs font-medium text-text-primary">Agent Skill</span>
        <p class="text-[11px] text-text-muted">
          Writes <code class="font-mono text-accent-hover">{{ targetPath }}</code> with no local host or port, so it is safe to commit.
        </p>
        <p v-if="status?.installed && !updateAvailable && !installResult" class="text-[11px] text-text-secondary">
          Installed · v{{ status.installedVersion || status.latestVersion }}
        </p>
      </div>
      <UiButton
        :variant="updateAvailable ? 'primary' : 'secondary'"
        size="xs"
        :disabled="!hasProject || isInstalling"
        @click="installSkill"
      >
        <Loader2 v-if="isInstalling" class="h-3.5 w-3.5 animate-spin" aria-hidden="true" />
        <BookOpen v-else class="h-3.5 w-3.5" aria-hidden="true" />
        <span>{{ buttonLabel }}</span>
      </UiButton>
    </div>

    <UiAlert v-if="updateAvailable && status" variant="warning" title="Skill update available">
      <span>
        Installed skill
        <code class="font-mono text-[11px]">{{ status.installedVersion ? `v${status.installedVersion}` : 'legacy (unversioned)' }}</code>
        can be updated to
        <code class="font-mono text-[11px]">v{{ status.latestVersion }}</code>.
      </span>
    </UiAlert>

    <UiAlert v-if="installError" variant="danger" title="Skill installation failed">
      <span>{{ installError }}</span>
    </UiAlert>

    <UiAlert v-if="installResult" variant="success" title="Skill installed">
      <span>
        Created <code class="font-mono text-[11px]">{{ installResult.files?.[0] ?? targetPath }}</code><span v-if="installResult.templateVersion"> · v{{ installResult.templateVersion }}</span>.
      </span>
    </UiAlert>
  </div>
</template>
