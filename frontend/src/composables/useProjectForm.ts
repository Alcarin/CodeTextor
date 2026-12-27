import { computed, onMounted, ref, watch, type Ref } from 'vue';
import { toast } from 'vue-sonner';
import { backend } from '../api/backend';
import type { EmbeddingCapabilities, EmbeddingModelInfo, Project } from '../types';

const DEFAULT_EXCLUDES = [
  '**/.git',
  '**/.cache',
  '**/node_modules',
  '*.lock',
  'package-lock.json',
  'npm-shrinkwrap.json',
  'pnpm-lock.yaml',
  'bun.lockb',
  'go.sum',
  'packages.lock.json',
  'Package.resolved',
  'gradle.lockfile',
  'vcpkg-lock.json',
];

export function generateSlug(text: string): string {
  return text
    .toLowerCase()
    .replace(/[\s_]+/g, '-')
    .replace(/[^a-z0-9-]+/g, '')
    .replace(/-+/g, '-')
    .replace(/^-+|-+$/g, '');
}

export function useProjectForm(projectRef: Ref<Project | null | undefined>) {
  const projectName = ref('');
  const projectSlug = ref('');
  const projectDescription = ref('');
  const projectRootFolder = ref('');
  const isSaving = ref(false);

  const continuousIndexing = ref(false);
  const selectedEmbeddingModelId = ref('');
  const initialEmbeddingModelId = ref('');
  const includePaths = ref<string[]>(['.']);
  const excludePatterns = ref<string[]>([...DEFAULT_EXCLUDES]);
  const autoExcludeHidden = ref(true);
  const useGitIgnore = ref(true);

  const embeddingModels = ref<EmbeddingModelInfo[]>([]);
  const embeddingCapabilities = ref<EmbeddingCapabilities | null>(null);
  const isLoadingModels = ref(false);

  const isEditMode = computed(() => projectRef.value !== null && projectRef.value !== undefined);
  const hasEmbeddingModelChanged = computed(
    () =>
      isEditMode.value &&
      Boolean(initialEmbeddingModelId.value) &&
      selectedEmbeddingModelId.value !== initialEmbeddingModelId.value
  );

  watch(projectName, (newName) => {
    if (!isEditMode.value) {
      projectSlug.value = generateSlug(newName);
    }
  });

  watch(
    projectRef,
    (newProject) => {
      if (newProject) {
        projectName.value = newProject.name;
        projectSlug.value = newProject.id || '';
        projectDescription.value = newProject.description || '';
        projectRootFolder.value = newProject.config?.rootPath || '';
        continuousIndexing.value = newProject.config?.continuousIndexing ?? false;
        selectedEmbeddingModelId.value = newProject.config?.embeddingModel || '';
        initialEmbeddingModelId.value = newProject.config?.embeddingModel || '';
        includePaths.value = [...(newProject.config?.includePaths || ['.'])];
        excludePatterns.value = [...(newProject.config?.excludePatterns || DEFAULT_EXCLUDES)];
        autoExcludeHidden.value = newProject.config?.autoExcludeHidden ?? true;
        useGitIgnore.value = newProject.config?.useGitIgnore ?? true;
      } else {
        projectName.value = '';
        projectSlug.value = '';
        projectDescription.value = '';
        projectRootFolder.value = '';
        continuousIndexing.value = false;
        selectedEmbeddingModelId.value = '';
        initialEmbeddingModelId.value = '';
        includePaths.value = ['.'];
        excludePatterns.value = [...DEFAULT_EXCLUDES];
        autoExcludeHidden.value = true;
        useGitIgnore.value = true;
      }
    },
    { immediate: true }
  );

  onMounted(async () => {
    isLoadingModels.value = true;
    try {
      const [catalog, caps] = await Promise.all([
        backend.listEmbeddingModels(),
        backend.getEmbeddingCapabilities(),
      ]);
      embeddingModels.value = (catalog || []).filter(
        (m) => (m.downloadStatus || '').toLowerCase() === 'ready'
      );
      embeddingCapabilities.value = caps || null;
      if (!selectedEmbeddingModelId.value && embeddingModels.value.length > 0) {
        selectedEmbeddingModelId.value = embeddingModels.value[0].id;
      }
    } catch (err) {
      console.error('Failed to load embedding settings:', err);
    } finally {
      isLoadingModels.value = false;
    }
  });

  const chooseProjectRoot = async () => {
    try {
      const selected = await backend.selectDirectory(
        'Select project root folder',
        projectRootFolder.value || '/'
      );
      if (selected) projectRootFolder.value = selected;
    } catch (error) {
      console.error('Failed to select project root folder:', error);
      toast.error(error instanceof Error ? error.message : 'Failed to select project root folder');
    }
  };

  const browseIncludeFolder = async () => {
    try {
      const selected = await backend.selectDirectory(
        'Include folder in indexing',
        projectRootFolder.value || '/'
      );
      if (!selected) return;

      let finalPath = selected;
      if (projectRootFolder.value && selected.startsWith(projectRootFolder.value)) {
        finalPath = selected.substring(projectRootFolder.value.length).replace(/^[/\\]+/, '') || '.';
      }

      if (!includePaths.value.includes(finalPath)) {
        includePaths.value.push(finalPath);
        if (finalPath !== '.' && includePaths.value.length === 2 && includePaths.value.includes('.')) {
          includePaths.value = includePaths.value.filter((p) => p !== '.');
        }
      }
    } catch (error) {
      console.error('Failed to select include folder:', error);
    }
  };

  const removeIncludePath = (index: number) => {
    includePaths.value.splice(index, 1);
    if (includePaths.value.length === 0) includePaths.value.push('.');
  };

  const addExcludePattern = (rawPattern: string) => {
    const trimmed = rawPattern.trim();
    if (trimmed && !excludePatterns.value.includes(trimmed)) {
      excludePatterns.value.push(trimmed);
    }
  };

  const removeExcludePattern = (index: number) => {
    excludePatterns.value.splice(index, 1);
  };

  const saveProject = async (): Promise<Project | null> => {
    if (!projectName.value.trim()) {
      toast.error('Please enter a project name');
      return null;
    }

    const rootPath = projectRootFolder.value.trim();
    if (!rootPath) {
      toast.error('Please select a project root folder');
      return null;
    }

    isSaving.value = true;
    try {
      const configPayload = {
        embeddingModel: selectedEmbeddingModelId.value,
        continuousIndexing: continuousIndexing.value,
        includePaths: includePaths.value,
        excludePatterns: excludePatterns.value,
        autoExcludeHidden: autoExcludeHidden.value,
        useGitIgnore: useGitIgnore.value,
      };

      if (isEditMode.value && projectRef.value) {
        await backend.updateProject(
          projectRef.value.id,
          projectName.value,
          projectDescription.value || ''
        );
        return await backend.updateProjectConfig(projectRef.value.id, {
          ...projectRef.value.config,
          rootPath,
          ...configPayload,
        });
      }

      return await backend.createProject(
        projectName.value,
        projectDescription.value || '',
        projectSlug.value || '',
        rootPath,
        configPayload
      );
    } catch (error) {
      console.error('Failed to save project:', error);
      toast.error(error instanceof Error ? error.message : 'Failed to save project');
      return null;
    } finally {
      isSaving.value = false;
    }
  };

  return {
    projectName,
    projectSlug,
    projectDescription,
    projectRootFolder,
    isSaving,
    continuousIndexing,
    selectedEmbeddingModelId,
    initialEmbeddingModelId,
    hasEmbeddingModelChanged,
    includePaths,
    excludePatterns,
    autoExcludeHidden,
    useGitIgnore,
    embeddingModels,
    embeddingCapabilities,
    isLoadingModels,
    isEditMode,
    chooseProjectRoot,
    browseIncludeFolder,
    removeIncludePath,
    addExcludePattern,
    removeExcludePattern,
    saveProject,
  };
}
