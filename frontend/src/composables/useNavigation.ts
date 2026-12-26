/*
  File: composables/useNavigation.ts
  Purpose: Simple navigation state management without router dependencies.
  Author: CodeTextor project
  Notes: Provides reactive navigation state for the application.
*/

import { computed, ref } from 'vue';
import type { Project } from '../types';

// Available views in the application
export type ViewName =
  | 'projects'
  | 'indexing'
  | 'search'
  | 'outline'
  | 'chunks'
  | 'stats'
  | 'mcp'
  | 'settings'
  | 'project-form';

export type SettingsSectionId = 'llamacpp' | 'onnx' | 'mcp';

export interface FileNavigationTarget {
  filePath: string;
  line?: number;
  symbolName?: string;
}

// Current active view and navigation history for dedicated config views
const currentView = ref<ViewName>('indexing');
const previousView = ref<ViewName>('projects');
const settingsSection = ref<SettingsSectionId>('llamacpp');
const projectFormTarget = ref<Project | null>(null);
const projectFormReturnView = ref<ViewName>('projects');
const targetFile = ref<FileNavigationTarget | null>(null);
const targetFilePath = computed(() => targetFile.value?.filePath ?? null);

/**
 * Composable for managing navigation state.
 * Provides reactive current view and navigation helpers.
 * @returns Navigation state and methods
 */
export function useNavigation() {
  /**
   * Navigates to a specified view.
   * @param view - Target view name
   */
  const navigateTo = (view: ViewName) => {
    if (view !== currentView.value && currentView.value !== 'settings' && currentView.value !== 'project-form') {
      previousView.value = currentView.value;
    }
    currentView.value = view;
  };

  /**
   * Opens the Settings view focused on a specific section.
   * @param section - Target settings section
   */
  const openSettings = (section: SettingsSectionId = 'llamacpp') => {
    settingsSection.value = section;
    navigateTo('settings');
  };

  /**
   * Opens the dedicated project form view for creating or editing a project.
   * @param project - Existing project to edit, or null to create a new project
   * @param returnTo - View to return to on cancel or after saving edits
   */
  const openProjectForm = (project: Project | null = null, returnTo?: ViewName) => {
    projectFormTarget.value = project;
    projectFormReturnView.value = returnTo ?? (currentView.value === 'project-form' ? 'projects' : currentView.value);
    navigateTo('project-form');
  };

  /**
   * Returns to the last non-configuration view.
   */
  const goBack = () => {
    currentView.value = previousView.value || 'projects';
  };

  /**
   * Navigates to the Outline view and requests opening a specific file (and optional symbol/line).
   */
  const openFileInOutline = (
    filePath: string,
    options?: { line?: number; symbolName?: string }
  ) => {
    targetFile.value = { filePath, ...options };
    navigateTo('outline');
  };

  /**
   * Navigates to the Chunks view and requests opening a specific file (and optional symbol/line).
   */
  const openFileInChunks = (
    filePath: string,
    options?: { line?: number; symbolName?: string }
  ) => {
    targetFile.value = { filePath, ...options };
    navigateTo('chunks');
  };

  /**
   * Reads and clears the pending file navigation target for Outline/Chunks views.
   */
  const consumeNavigationTarget = (): FileNavigationTarget | null => {
    const target = targetFile.value;
    targetFile.value = null;
    return target;
  };

  /**
   * Reads and clears the pending target file path for Outline/Chunks views.
   */
  const consumeTargetFilePath = (): string | null => consumeNavigationTarget()?.filePath ?? null;

  return {
    currentView,
    previousView,
    settingsSection,
    projectFormTarget,
    projectFormReturnView,
    targetFilePath,
    navigateTo,
    openSettings,
    openProjectForm,
    openFileInOutline,
    openFileInChunks,
    consumeNavigationTarget,
    consumeTargetFilePath,
    goBack,
  };
}
