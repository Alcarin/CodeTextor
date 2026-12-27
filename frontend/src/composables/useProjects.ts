/*
  File: composables/useProjects.ts
  Purpose: Shared singleton reactive store for projects list, live indexing status, and backend change events.
  Author: CodeTextor project
*/

import { ref } from 'vue';
import { toast } from 'vue-sonner';
import { backend } from '../api/backend';
import { onBackendEvent } from '../api/events';
import type { Project } from '../types';
import { useCurrentProject } from './useCurrentProject';

const projects = ref<Project[]>([]);
const loading = ref(false);
const loaded = ref(false);
const error = ref<string | null>(null);

let inFlight: Promise<Project[]> | null = null;
let listenersRegistered = false;
let unsubscribeProjectsChanged: (() => void) | null = null;
let unsubscribeProjectStatus: (() => void) | null = null;

function applyProjectStatusPayload(target: Project, payload: any) {
  const wasIndexing = target.isIndexing;
  const isLinking = payload.status === 'linking';
  target.isIndexing = payload.status === 'indexing' || isLinking;

  if (!target.stats) {
    target.stats = {
      totalFiles: payload.totalFiles ?? 0,
      totalChunks: 0,
      totalSymbols: 0,
      databaseSize: 0,
      indexingProgress: 0,
      lastIndexedAtUnix: 0,
      embeddingModels: [],
    } as any;
  }

  if (target.stats) {
    if (typeof payload.totalFiles === 'number' && payload.totalFiles >= 0 && !isLinking) {
      target.stats.totalFiles = payload.totalFiles;
    }
    if (isLinking) {
      const linkingTotal = payload.linkingTotal ?? 0;
      target.stats.indexingProgress =
        linkingTotal > 0 ? (payload.linkingProcessed ?? 0) / linkingTotal : 0;
    } else {
      const totalFiles = payload.totalFiles ?? target.stats.totalFiles ?? 0;
      target.stats.indexingProgress =
        totalFiles > 0 ? (payload.processedFiles ?? 0) / totalFiles : 0;
    }
    if (
      payload.status === 'completed' ||
      (wasIndexing && !target.isIndexing && payload.status === 'idle')
    ) {
      target.stats.lastIndexedAtUnix = Math.floor(Date.now() / 1000);
    }
  }
}

export function loadProjects(options: { silent?: boolean; force?: boolean } = {}): Promise<Project[]> {
  if (inFlight) {
    return inFlight;
  }
  if (loaded.value && !options.force && !options.silent) {
    return Promise.resolve(projects.value);
  }

  const showSpinner = !options.silent && !loaded.value;
  if (showSpinner) {
    loading.value = true;
  }
  error.value = null;

  inFlight = backend
    .listProjects()
    .then((result) => {
      projects.value = result;
      loaded.value = true;
      return result;
    })
    .catch((err: any) => {
      const message = err?.message || 'Failed to load projects';
      error.value = message;
      console.error('Failed to load projects:', err);
      throw err;
    })
    .finally(() => {
      loading.value = false;
      inFlight = null;
    });

  return inFlight;
}

function ensureListeners() {
  if (listenersRegistered) return;
  listenersRegistered = true;

  unsubscribeProjectsChanged = onBackendEvent('projects:changed', (payload: any) => {
    void loadProjects({ silent: true, force: true }).catch(() => {});
    if (Array.isArray(payload?.added)) {
      for (const name of payload.added) {
        toast.info(`Project detected on disk: ${name}`);
      }
    }
    if (Array.isArray(payload?.removed)) {
      for (const name of payload.removed) {
        toast.info(`Project removed from disk: ${name}`);
      }
    }
  });

  unsubscribeProjectStatus = onBackendEvent('project:status', (payload: any) => {
    if (!payload?.projectId) return;
    const match = projects.value.find((prj) => prj.id === payload.projectId);
    if (match) {
      applyProjectStatusPayload(match, payload);
    }
    const { currentProject } = useCurrentProject();
    const active = currentProject.value;
    if (active && active.id === payload.projectId && active !== match) {
      applyProjectStatusPayload(active, payload);
    }
  });
}

function removeProjectLocal(projectId: string) {
  projects.value = projects.value.filter((p) => p.id !== projectId);
}

export function __resetProjectsStoreForTests() {
  unsubscribeProjectsChanged?.();
  unsubscribeProjectStatus?.();
  unsubscribeProjectsChanged = null;
  unsubscribeProjectStatus = null;
  listenersRegistered = false;
  projects.value = [];
  loading.value = false;
  loaded.value = false;
  error.value = null;
  inFlight = null;
}

export function useProjects() {
  ensureListeners();

  return {
    projects,
    loading,
    loaded,
    error,
    loadProjects,
    removeProjectLocal,
  };
}
