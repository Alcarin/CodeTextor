import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { toast } from 'vue-sonner';
import { backend } from '../api/backend';
import { onBackendEvent } from '../api/events';
import type { ProjectDetailedStats, ProjectStats } from '../types';
import { useCurrentProject } from './useCurrentProject';

const LIVE_DEBOUNCE_MS = 1200;

export function useProjectStats() {
  const { currentProject } = useCurrentProject();
  const stats = ref<ProjectStats | null>(null);
  const detailed = ref<ProjectDetailedStats | null>(null);
  const isLoading = ref(false);
  const isRefreshing = ref(false);
  const isLiveIndexing = ref(false);
  const liveProgress = ref({ processedFiles: 0, totalFiles: 0, currentFile: '' });
  const lastUpdatedAt = ref<Date | null>(null);

  let eventOff: (() => void) | null = null;
  let scheduledTimer: ReturnType<typeof setTimeout> | null = null;

  const loadStats = async (silent = false) => {
    if (!currentProject.value) {
      stats.value = null;
      detailed.value = null;
      return;
    }

    if (silent) {
      isRefreshing.value = true;
    } else {
      isLoading.value = true;
    }

    const projectId = currentProject.value.id;
    try {
      const [basicRes, detailedRes] = await Promise.all([
        backend.getProjectStats(projectId),
        backend.getProjectDetailedStats?.(projectId).catch(() => null) ?? Promise.resolve(null),
      ]);
      if (currentProject.value?.id !== projectId) return;
      stats.value = basicRes;
      detailed.value = detailedRes;
      isLiveIndexing.value = Boolean(basicRes?.isIndexing);
      lastUpdatedAt.value = new Date();
    } catch (error: any) {
      console.error('Failed to load stats:', error);
      if (!silent) {
        toast.error(`Failed to load stats: ${error?.message || String(error)}`);
      }
    } finally {
      isLoading.value = false;
      isRefreshing.value = false;
    }
  };

  const scheduleLiveRefresh = () => {
    if (scheduledTimer) {
      clearTimeout(scheduledTimer);
    }
    scheduledTimer = setTimeout(() => {
      scheduledTimer = null;
      loadStats(true);
    }, LIVE_DEBOUNCE_MS);
  };

  const formattedLastIndexed = computed(() => {
    const raw = (stats.value as any)?.lastIndexedAt ?? (stats.value as any)?.lastIndexed;
    if (!raw) return 'Never';
    const parsed = raw instanceof Date ? raw : new Date(raw);
    return Number.isNaN(parsed.getTime()) ? 'Invalid date' : parsed.toLocaleString();
  });

  const liveProgressPct = computed(() => {
    if (liveProgress.value.totalFiles <= 0) return 0;
    return Math.min(100, Math.round((liveProgress.value.processedFiles / liveProgress.value.totalFiles) * 100));
  });

  watch(currentProject, () => loadStats(false));

  onMounted(() => {
    loadStats(false);
    eventOff = onBackendEvent('project:status', (payload: any) => {
      if (!payload?.projectId || !currentProject.value) return;
      if (payload.projectId !== currentProject.value.id) return;

      const isActive = payload.status === 'indexing' || payload.status === 'linking';
      isLiveIndexing.value = isActive;
      liveProgress.value = {
        processedFiles: payload.processedFiles ?? 0,
        totalFiles: payload.totalFiles ?? 0,
        currentFile: payload.currentFile ?? '',
      };

      if (isActive) {
        scheduleLiveRefresh();
      } else if (payload.status === 'completed') {
        if (scheduledTimer) {
          clearTimeout(scheduledTimer);
          scheduledTimer = null;
        }
        loadStats(true);
      }
    });
  });

  onBeforeUnmount(() => {
    eventOff?.();
    eventOff = null;
    if (scheduledTimer) {
      clearTimeout(scheduledTimer);
      scheduledTimer = null;
    }
  });

  return {
    currentProject,
    stats,
    detailed,
    isLoading,
    isRefreshing,
    isLiveIndexing,
    liveProgress,
    liveProgressPct,
    lastUpdatedAt,
    formattedLastIndexed,
    loadStats,
  };
}
