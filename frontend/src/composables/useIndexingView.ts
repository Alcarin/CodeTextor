import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { toast } from 'vue-sonner';
import { onBackendEvent } from '../api/events';
import { backend } from '../api/backend';
import { parseByteSize } from '../lib/formatters';
import type { IndexedFile, IndexingProgress, ProjectStats } from '../types';
import { useCurrentProject } from './useCurrentProject';

export type IndexedFileSortKey = 'path' | 'symbols' | 'lines' | 'size' | 'lastModified';

export function useIndexingView() {
  const { currentProject, refreshCurrentProject } = useCurrentProject();

  const progress = ref<IndexingProgress>({
    totalFiles: 0,
    processedFiles: 0,
    currentFile: '',
    status: 'idle',
  });
  const projectStats = ref<ProjectStats | null>(null);
  const statsError = ref('');
  const isLoadingStats = ref(false);
  const indexedFiles = ref<IndexedFile[]>([]);
  const isLoadingFiles = ref(false);
  const searchText = ref('');
  const languageFilter = ref('');
  const supportedExtensions = ref<string[]>([]);
  const sortKey = ref<IndexedFileSortKey>('path');
  const sortOrder = ref<1 | -1>(1);
  const isInitializing = ref(false);
  const isReindexing = ref(false);
  const isActionPending = ref(false);
  let progressEventOff: (() => void) | null = null;

  const isLinking = computed(() => progress.value.status === 'linking');
  const isPaused = computed(() => progress.value.status === 'paused');
  const isIndexing = computed(
    () => progress.value.status === 'indexing' || progress.value.status === 'linking'
  );
  const continuousIndexingEnabled = computed(
    () => currentProject.value?.config.continuousIndexing ?? false
  );
  const progressPercentage = computed(() => {
    if (isLinking.value) {
      const total = progress.value.linkingTotal ?? 0;
      if (total <= 0) return 0;
      return Math.round(((progress.value.linkingProcessed ?? 0) / total) * 100);
    }
    return progress.value.totalFiles === 0
      ? 0
      : Math.round((progress.value.processedFiles / progress.value.totalFiles) * 100);
  });
  const hasCurrentProject = computed(() => currentProject.value !== null);
  const includePathsCount = computed(() => currentProject.value?.config.includePaths?.length || 0);
  const excludePathsCount = computed(() => currentProject.value?.config.excludePatterns?.length || 0);

  const availableLanguages = computed(() => {
    const dataset = new Set<string>();
    indexedFiles.value.forEach((f) => f.languages?.forEach((l) => dataset.add(l)));
    return Array.from(dataset).sort();
  });

  const displayedFiles = computed(() => {
    let filtered = [...indexedFiles.value];
    if (searchText.value) {
      const q = searchText.value.toLowerCase();
      filtered = filtered.filter((f) => f.path.toLowerCase().includes(q));
    }
    if (languageFilter.value) {
      filtered = filtered.filter((f) => f.languages?.includes(languageFilter.value));
    }
    filtered.sort((a: IndexedFile, b: IndexedFile) => {
      if (sortKey.value === 'size') {
        return (parseByteSize(a.size) - parseByteSize(b.size)) * sortOrder.value;
      }
      const valA = a[sortKey.value];
      const valB = b[sortKey.value];
      if (typeof valA === 'string' && typeof valB === 'string') {
        return valA.localeCompare(valB) * sortOrder.value;
      }
      return (((valA as number) || 0) - ((valB as number) || 0)) * sortOrder.value;
    });
    return filtered;
  });

  const toggleSort = (key: IndexedFileSortKey) => {
    if (sortKey.value === key) {
      sortOrder.value = sortOrder.value === 1 ? -1 : 1;
    } else {
      sortKey.value = key;
      sortOrder.value = 1;
    }
  };

  const loadProjectStats = async () => {
    if (!currentProject.value) {
      projectStats.value = null;
      statsError.value = '';
      return;
    }
    isLoadingStats.value = true;
    try {
      projectStats.value = (await backend.getProjectStats(currentProject.value.id)) || null;
      statsError.value = '';
    } catch (error) {
      console.error('Failed to load project stats:', error);
      statsError.value = error instanceof Error ? error.message : 'Unknown error';
      projectStats.value = null;
    } finally {
      isLoadingStats.value = false;
    }
  };

  const fetchIndexedFiles = async () => {
    if (!currentProject.value) return;
    isLoadingFiles.value = true;
    try {
      indexedFiles.value = (await backend.getIndexedFiles(currentProject.value.id)) || [];
    } catch (error) {
      console.error('Failed to fetch indexed files:', error);
    } finally {
      isLoadingFiles.value = false;
    }
  };

  const startIndexing = async () => {
    if (!currentProject.value || isActionPending.value) return;
    const projectId = currentProject.value.id;
    const previousStatus = progress.value.status;
    isActionPending.value = true;
    progress.value = { ...progress.value, status: 'indexing', error: '' };
    try {
      await backend.startIndexing(projectId);
      void loadProjectStats();
    } catch (error: any) {
      progress.value = { ...progress.value, status: previousStatus };
      console.error('Failed to start indexing:', error);
      toast.error(`Failed to start indexing: ${error?.message || String(error)}`);
    } finally {
      isActionPending.value = false;
    }
  };

  const pauseIndexing = async () => {
    if (!currentProject.value || isActionPending.value || !isIndexing.value) return;
    const projectId = currentProject.value.id;
    const previousStatus = progress.value.status;
    isActionPending.value = true;
    progress.value = { ...progress.value, status: 'paused' };
    try {
      await backend.pauseIndexing(projectId);
    } catch (error: any) {
      if (currentProject.value?.id === projectId && progress.value.status === 'paused') {
        progress.value = { ...progress.value, status: previousStatus };
      }
      toast.error(`Failed to pause indexing: ${error?.message || String(error)}`);
    } finally {
      isActionPending.value = false;
    }
  };

  const resumeIndexing = async () => {
    if (!currentProject.value || isActionPending.value || !isPaused.value) return;
    const projectId = currentProject.value.id;
    const previousStatus = progress.value.status;
    isActionPending.value = true;
    progress.value = { ...progress.value, status: 'indexing' };
    try {
      await backend.resumeIndexing(projectId);
    } catch (error: any) {
      if (currentProject.value?.id === projectId && progress.value.status === 'indexing') {
        progress.value = { ...progress.value, status: previousStatus };
      }
      toast.error(`Failed to resume indexing: ${error?.message || String(error)}`);
    } finally {
      isActionPending.value = false;
    }
  };

  const stopIndexing = async () => {
    if (!currentProject.value || isActionPending.value || (!isIndexing.value && !isPaused.value)) {
      return;
    }
    const projectId = currentProject.value.id;
    const previousProgress = { ...progress.value };
    isActionPending.value = true;
    progress.value = { ...progress.value, status: 'idle', currentFile: '', error: '' };
    try {
      await backend.stopIndexing(projectId);
      void loadProjectStats();
    } catch (error: any) {
      if (currentProject.value?.id === projectId && progress.value.status === 'idle') {
        progress.value = previousProgress;
      }
      toast.error(`Failed to stop indexing: ${error?.message || String(error)}`);
    } finally {
      isActionPending.value = false;
    }
  };

  const reindexProject = async () => {
    if (!currentProject.value || isReindexing.value) return;
    isReindexing.value = true;
    try {
      await backend.reindexProject(currentProject.value.id);
      toast.success('Full reindexing started');
      await loadProjectStats();
      await fetchIndexedFiles();
    } catch (error: any) {
      console.error('Failed to reindex project:', error);
      toast.error(`Failed to reindex: ${error?.message || String(error)}`);
    } finally {
      isReindexing.value = false;
    }
  };

  const refreshAfterSettingsSave = async () => {
    await refreshCurrentProject();
    await loadProjectStats();
    await fetchIndexedFiles();
  };

  let pendingProjectId: string | null = null;
  const initializeProjectView = async (loadExtensions = false) => {
    const targetId = currentProject.value?.id ?? null;
    if (!targetId) return;
    if (isInitializing.value) {
      pendingProjectId = targetId;
      return;
    }

    isInitializing.value = true;
    try {
      let nextId: string | null = targetId;
      while (nextId) {
        const iterationId: string = nextId;
        pendingProjectId = null;
        await refreshCurrentProject();
        await loadProjectStats();
        const activeId = currentProject.value?.id ?? null;
        if (!activeId) return;
        if (pendingProjectId || activeId !== iterationId) {
          nextId = pendingProjectId ?? activeId;
          continue;
        }
        const nextProgress = await backend.getIndexingProgress(activeId);
        if (pendingProjectId || currentProject.value?.id !== iterationId) {
          nextId = pendingProjectId ?? currentProject.value?.id ?? null;
          continue;
        }
        progress.value = nextProgress;
        await fetchIndexedFiles();
        if (loadExtensions) {
          supportedExtensions.value = (await backend.getSupportedExtensions()) || [];
          loadExtensions = false;
        }
        const latestId = currentProject.value?.id ?? null;
        nextId =
          pendingProjectId || (latestId && latestId !== iterationId)
            ? (pendingProjectId ?? latestId)
            : null;
      }
    } finally {
      isInitializing.value = false;
    }
  };

  onMounted(async () => {
    progressEventOff = onBackendEvent('project:status', (payload: any) => {
      if (!payload?.projectId || !currentProject.value) return;
      if (payload.projectId !== currentProject.value.id) return;

      const previousStatus = progress.value.status;
      progress.value = {
        totalFiles: payload.totalFiles,
        processedFiles: payload.processedFiles,
        linkingTotal: payload.linkingTotal,
        linkingProcessed: payload.linkingProcessed,
        currentFile: payload.currentFile || '',
        status: payload.status,
        error: payload.error,
      };

      if (payload.status === 'completed' && previousStatus !== 'completed') {
        loadProjectStats();
        fetchIndexedFiles();
      }
    });

    if (!currentProject.value) return;
    await initializeProjectView(true);
  });

  onBeforeUnmount(() => {
    progressEventOff?.();
    progressEventOff = null;
  });

  watch(currentProject, async (project, previous) => {
    if (project && (!previous || project.id !== previous.id)) {
      await initializeProjectView(false);
    } else if (!project) {
      pendingProjectId = null;
      progress.value = { totalFiles: 0, processedFiles: 0, currentFile: '', status: 'idle' };
      indexedFiles.value = [];
      projectStats.value = null;
      statsError.value = '';
    }
  });

  return {
    currentProject,
    progress,
    projectStats,
    statsError,
    isLoadingStats,
    indexedFiles,
    isLoadingFiles,
    searchText,
    languageFilter,
    supportedExtensions,
    sortKey,
    sortOrder,
    isIndexing,
    isPaused,
    isReindexing,
    isActionPending,
    continuousIndexingEnabled,
    progressPercentage,
    hasCurrentProject,
    includePathsCount,
    excludePathsCount,
    availableLanguages,
    displayedFiles,
    toggleSort,
    startIndexing,
    pauseIndexing,
    resumeIndexing,
    stopIndexing,
    reindexProject,
    refreshAfterSettingsSave,
  };
}
