<!--
  File: components/ProjectFormModal.vue
  Purpose: Modal form for creating and editing projects.
  Author: CodeTextor project
-->

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue';
import { backend } from '../api/backend';
import type { Project, EmbeddingModelInfo, EmbeddingCapabilities } from '../types';

interface Props {
  project?: Project | null;
}

interface Emits {
  (e: 'save', project: Project): void;
  (e: 'cancel'): void;
}

const props = defineProps<Props>();
const emit = defineEmits<Emits>();

// Form state
const projectName = ref<string>('');
const projectSlug = ref<string>('');
const projectDescription = ref<string>('');
const projectRootFolder = ref<string>('');
const isSaving = ref<boolean>(false);

// Advanced Configuration State
const continuousIndexing = ref<boolean>(false);
const selectedEmbeddingModelId = ref<string>('');
const includePaths = ref<string[]>(['.']);
const excludePatterns = ref<string[]>(['**/.git', '**/.cache', '**/node_modules']);
const autoExcludeHidden = ref<boolean>(true);
const useGitIgnore = ref<boolean>(true);

// Catalog data
const embeddingModels = ref<EmbeddingModelInfo[]>([]);
const embeddingCapabilities = ref<EmbeddingCapabilities | null>(null);
const isLoadingModels = ref<boolean>(false);

const isEditMode = computed(() => props.project !== null && props.project !== undefined);

/**
 * Generates a URL-safe slug from a string.
 */
const generateSlug = (text: string): string => {
  return text
    .toLowerCase()
    .replace(/[\s_]+/g, '-')
    .replace(/[^a-z0-9-]+/g, '')
    .replace(/-+/g, '-')
    .replace(/^-+|-+$/g, '');
};

/**
 * Auto-update slug when name changes (only in create mode).
 */
watch(projectName, (newName) => {
  if (!isEditMode.value) {
    projectSlug.value = generateSlug(newName);
  }
});

/**
 * Initialize form with project data if editing.
 */
watch(() => props.project, (newProject) => {
  if (newProject) {
    projectName.value = newProject.name;
    projectSlug.value = newProject.id || '';
    projectDescription.value = newProject.description || '';
    projectRootFolder.value = newProject.config?.rootPath || '';
    
    // Load config values
    continuousIndexing.value = newProject.config?.continuousIndexing ?? false;
    selectedEmbeddingModelId.value = newProject.config?.embeddingModel || '';
    includePaths.value = [...(newProject.config?.includePaths || ['.'])];
    excludePatterns.value = [...(newProject.config?.excludePatterns || ['**/.git', '**/.cache', '**/node_modules'])];
    autoExcludeHidden.value = newProject.config?.autoExcludeHidden ?? true;
    useGitIgnore.value = newProject.config?.useGitIgnore ?? true;
  } else {
    projectName.value = '';
    projectSlug.value = '';
    projectDescription.value = '';
    projectRootFolder.value = '';
    
    // Default values
    continuousIndexing.value = false;
    selectedEmbeddingModelId.value = '';
    includePaths.value = ['.'];
    excludePatterns.value = ['**/.git', '**/.cache', '**/node_modules'];
    autoExcludeHidden.value = true;
    useGitIgnore.value = true;
  }
}, { immediate: true });

onMounted(async () => {
  isLoadingModels.value = true;
  try {
    const [catalog, caps] = await Promise.all([
      backend.listEmbeddingModels(),
      backend.getEmbeddingCapabilities()
    ]);
    embeddingModels.value = catalog || [];
    embeddingCapabilities.value = caps || null;
    
    // If no model selected and we have catalog, pick the first one
    if (!selectedEmbeddingModelId.value && embeddingModels.value.length > 0) {
      selectedEmbeddingModelId.value = embeddingModels.value[0].id;
    }
  } catch (err) {
    console.error('Failed to load embedding settings:', err);
  } finally {
    isLoadingModels.value = false;
  }
});

/**
 * Opens directory picker for project root.
 */
const chooseProjectRoot = async () => {
  const defaultPath = projectRootFolder.value || '/';
  try {
    const selected = await backend.selectDirectory('Select project root folder', defaultPath);
    if (selected) {
      projectRootFolder.value = selected;
    }
  } catch (error) {
    console.error('Failed to select project root folder:', error);
    alert('Failed to select project root folder: ' + (error instanceof Error ? error.message : 'Unknown error'));
  }
};

/**
 * Manage Include/Exclude Paths
 */
const browseIncludeFolder = async () => {
  const defaultDir = projectRootFolder.value || '/';
  try {
    const selected = await backend.selectDirectory('Include folder in indexing', defaultDir);
    if (selected) {
      // Make path relative to project root if possible
      let finalPath = selected;
      if (selected.startsWith(projectRootFolder.value)) {
        finalPath = selected.substring(projectRootFolder.value.length);
        if (finalPath.startsWith('/') || finalPath.startsWith('\\')) {
          finalPath = finalPath.substring(1);
        }
        if (finalPath === '') finalPath = '.';
      }
      
      if (!includePaths.value.includes(finalPath)) {
        includePaths.value.push(finalPath);
        // If we added a specific folder, maybe remove "." if it was the only one
        if (finalPath !== '.' && includePaths.value.length === 2 && includePaths.value.includes('.')) {
          includePaths.value = includePaths.value.filter(p => p !== '.');
        }
      }
    }
  } catch (error) {
    console.error('Failed to select include folder:', error);
  }
};

const removeIncludePath = (index: number) => {
  includePaths.value.splice(index, 1);
  if (includePaths.value.length === 0) {
    includePaths.value.push('.');
  }
};

const addExcludePattern = () => {
  const pattern = prompt('Enter a glob pattern to exclude (e.g. node_modules, *.log):');
  if (pattern && pattern.trim()) {
    if (!excludePatterns.value.includes(pattern.trim())) {
      excludePatterns.value.push(pattern.trim());
    }
  }
};

const removeExcludePattern = (index: number) => {
  excludePatterns.value.splice(index, 1);
};

/**
 * Handles form submission.
 */
const handleSubmit = async () => {
  if (!projectName.value.trim()) {
    alert('Please enter a project name');
    return;
  }

  const rootPath = projectRootFolder.value.trim();
  if (!rootPath) {
    alert('Please select a project root folder');
    return;
  }

  isSaving.value = true;

  try {
    let savedProject: Project;

    if (isEditMode.value && props.project) {
      // Update existing project
      await backend.updateProject(
        props.project.id,
        projectName.value,
        projectDescription.value || ''
      );

      savedProject = await backend.updateProjectConfig(props.project.id, {
        ...props.project.config,
        rootPath,
        embeddingModel: selectedEmbeddingModelId.value,
        continuousIndexing: continuousIndexing.value,
        includePaths: includePaths.value,
        excludePatterns: excludePatterns.value,
        autoExcludeHidden: autoExcludeHidden.value,
        useGitIgnore: useGitIgnore.value
      });
    } else {
      // Create new project
      savedProject = await backend.createProject(
        projectName.value,
        projectDescription.value || '',
        projectSlug.value || '',
        rootPath,
        {
          embeddingModel: selectedEmbeddingModelId.value,
          continuousIndexing: continuousIndexing.value,
          includePaths: includePaths.value,
          excludePatterns: excludePatterns.value,
          autoExcludeHidden: autoExcludeHidden.value,
          useGitIgnore: useGitIgnore.value
        }
      );
    }

    emit('save', savedProject);
  } catch (error) {
    console.error('Failed to save project:', error);
    alert('Failed to save project: ' + (error instanceof Error ? error.message : 'Unknown error'));
  } finally {
    isSaving.value = false;
  }
};

/**
 * Handles cancel action.
 */
const handleCancel = () => {
  emit('cancel');
};
</script>

<template>
  <div class="modal-overlay" @click="handleCancel">
    <div class="modal-content" @click.stop>
      <div class="modal-header">
        <h3>{{ isEditMode ? 'Project Settings' : 'Create New Project' }}</h3>
        <button class="modal-close" @click="handleCancel">&times;</button>
      </div>

      <div class="modal-body">
        <!-- ═══════ General Info Section ═══════ -->
        <div class="config-section">
          <div class="section-title">
            <span class="section-icon">📋</span>
            <h4>General Information</h4>
          </div>
          <div class="section-body">
            <div class="form-row">
              <div class="form-group flex-1">
                <label for="project-name">Project Name *</label>
                <input
                  id="project-name"
                  v-model="projectName"
                  type="text"
                  placeholder="My Awesome Project"
                  class="form-input"
                  :disabled="isSaving"
                />
              </div>
              <div class="form-group flex-1">
                <label for="project-slug">{{ isEditMode ? 'ID (immutable)' : 'ID / Slug' }}</label>
                <input
                  id="project-slug"
                  v-model="projectSlug"
                  type="text"
                  :placeholder="isEditMode ? '' : 'Auto-generated'"
                  class="form-input"
                  :disabled="isSaving || isEditMode"
                  :title="isEditMode ? 'The ID is immutable' : 'URL-safe identifier for database filename'"
                />
              </div>
            </div>

            <div class="form-group">
              <label for="project-root">Project Root Folder *</label>
              <div class="root-selector">
                <input
                  id="project-root"
                  v-model="projectRootFolder"
                  type="text"
                  class="form-input"
                  placeholder="/path/to/project"
                  readonly
                />
                <button
                  type="button"
                  class="btn btn-secondary btn-sm"
                  @click.stop="chooseProjectRoot"
                >
                  Browse…
                </button>
              </div>
              <small class="form-help">
                This directory becomes the project's root. Include paths are stored relative to it.
              </small>
            </div>

            <div class="form-group">
              <label for="project-description">Description (optional)</label>
              <textarea
                id="project-description"
                v-model="projectDescription"
                placeholder="A brief description of this project..."
                class="form-textarea"
                rows="2"
                :disabled="isSaving"
              ></textarea>
            </div>
          </div>
        </div>

        <!-- ═══════ Indexing Configuration Section ═══════ -->
        <div class="config-section">
          <div class="section-title">
            <span class="section-icon">⚙️</span>
            <h4>Indexing Configuration</h4>
            <p class="section-subtitle">Configure the embedding model and automatic indexing behavior.</p>
          </div>
          <div class="section-body">
            <div class="form-row">
              <div class="form-group flex-1">
                <label for="embedding-model">Embedding Model</label>
                <select
                  id="embedding-model"
                  v-model="selectedEmbeddingModelId"
                  class="form-input"
                  :disabled="isSaving || isLoadingModels"
                >
                  <option v-for="model in embeddingModels" :key="model.id" :value="model.id">
                    {{ model.displayName }} ({{ model.dimension }}d)
                  </option>
                </select>
                <small class="form-help">Determines vector dimensions and semantic quality.</small>
              </div>
              <div class="form-group ci-toggle-group">
                <label>Continuous Indexing</label>
                <label class="switch">
                  <input type="checkbox" v-model="continuousIndexing" :disabled="isSaving">
                  <span class="slider round"></span>
                </label>
                <small class="form-help">{{ continuousIndexing ? 'Enabled — files indexed automatically' : 'Disabled — manual indexing only' }}</small>
              </div>
            </div>
          </div>
        </div>

        <!-- ═══════ Indexing Scope Section ═══════ -->
        <div class="config-section">
          <div class="section-title">
            <span class="section-icon">📂</span>
            <h4>Indexing Scope</h4>
            <p class="section-subtitle">Define which folders and patterns to include or exclude from the semantic index.</p>
          </div>
          <div class="section-body">
            <div class="scope-grid">
              <div class="scope-col">
                <div class="scope-header">
                  <div class="scope-header-label">
                    <span class="scope-icon include">✅</span>
                    <label>Include Folders</label>
                  </div>
                  <button type="button" class="btn-link" @click="browseIncludeFolder">+ Add Folder</button>
                </div>
                <div class="path-list">
                  <div v-for="(path, index) in includePaths" :key="index" class="path-item">
                    <span class="path-text" :title="path">📁 {{ path }}</span>
                    <button type="button" class="path-remove" @click="removeIncludePath(index)">&times;</button>
                  </div>
                  <div v-if="includePaths.length === 0" class="path-empty">No folders included</div>
                </div>
              </div>

              <div class="scope-col">
                <div class="scope-header">
                  <div class="scope-header-label">
                    <span class="scope-icon exclude">🚫</span>
                    <label>Exclude Patterns</label>
                  </div>
                  <button type="button" class="btn-link" @click="addExcludePattern">+ Add Pattern</button>
                </div>
                <div class="path-list">
                  <div v-for="(pattern, index) in excludePatterns" :key="index" class="path-item exclude">
                    <span class="path-text" :title="pattern">{{ pattern }}</span>
                    <button type="button" class="path-remove" @click="removeExcludePattern(index)">&times;</button>
                  </div>
                  <div v-if="excludePatterns.length === 0" class="path-empty">No exclusions defined</div>
                </div>
              </div>
            </div>

            <div class="scope-toggles">
              <label class="checkbox-label">
                <input type="checkbox" v-model="autoExcludeHidden">
                <span class="checkbox-text">Exclude hidden files and folders <code>.*</code></span>
              </label>
              <label class="checkbox-label">
                <input type="checkbox" v-model="useGitIgnore">
                <span class="checkbox-text">Respect <code>.gitignore</code> patterns</span>
              </label>
            </div>
          </div>
        </div>
      </div>

      <div class="modal-footer">
        <button
          @click="handleCancel"
          :disabled="isSaving"
          class="btn btn-secondary"
        >
          Cancel
        </button>
        <button
          @click="handleSubmit"
          :disabled="!projectName || isSaving"
          class="btn btn-success"
        >
          {{ isSaving ? 'Saving…' : (isEditMode ? 'Save Changes' : 'Create Project') }}
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
/* ═══════ Modal Shell ═══════ */
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.7);
  backdrop-filter: blur(4px);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 9999;
}

.modal-content {
  background: #1e1e1e;
  border: 1px solid #3e3e42;
  border-radius: 12px;
  width: 94%;
  max-width: 900px;
  max-height: 92vh;
  overflow-y: auto;
  box-shadow: 0 8px 40px rgba(0, 0, 0, 0.6);
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 1.25rem 1.5rem;
  border-bottom: 1px solid #3e3e42;
  background: #252526;
  border-radius: 12px 12px 0 0;
}

.modal-header h3 {
  margin: 0;
  color: #e0e0e0;
  font-size: 1.25rem;
  font-weight: 600;
}

.modal-close {
  background: none;
  border: none;
  color: #858585;
  font-size: 2rem;
  cursor: pointer;
  line-height: 1;
  padding: 0;
  width: 32px;
  height: 32px;
  transition: color 0.2s ease;
}

.modal-close:hover {
  color: #d4d4d4;
}

.modal-body {
  padding: 1.25rem 1.5rem;
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 0.75rem;
  padding: 1rem 1.5rem;
  border-top: 1px solid #3e3e42;
  background: #252526;
  border-radius: 0 0 12px 12px;
}

/* ═══════ Config Sections (Card Style) ═══════ */
.config-section {
  background: #252526;
  border: 1px solid #3e3e42;
  border-radius: 8px;
  overflow: hidden;
}

.section-title {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  padding: 1rem 1.25rem;
  border-bottom: 1px solid #3e3e42;
  background: linear-gradient(135deg, #2a2a2e, #252526);
  flex-wrap: wrap;
}

.section-icon {
  font-size: 1.15rem;
  flex-shrink: 0;
}

.section-title h4 {
  margin: 0;
  color: #d4d4d4;
  font-size: 1rem;
  font-weight: 600;
  letter-spacing: 0.01em;
}

.section-subtitle {
  width: 100%;
  margin: 0.25rem 0 0 0;
  padding-left: 1.75rem;
  color: #858585;
  font-size: 0.82rem;
  line-height: 1.4;
}

.section-body {
  padding: 1.25rem;
}

/* ═══════ Form Elements ═══════ */
.form-group {
  margin-bottom: 1.25rem;
}

.form-group:last-child {
  margin-bottom: 0;
}

.form-group label {
  display: block;
  margin-bottom: 0.4rem;
  color: #d4d4d4;
  font-size: 0.88rem;
  font-weight: 500;
}

.form-input,
.form-textarea {
  width: 100%;
  padding: 0.7rem 0.85rem;
  background: #1e1e1e;
  border: 1px solid #3e3e42;
  border-radius: 6px;
  color: #d4d4d4;
  font-size: 0.92rem;
  font-family: inherit;
  transition: border-color 0.2s ease, box-shadow 0.2s ease;
  box-sizing: border-box;
}

.form-input:focus,
.form-textarea:focus {
  outline: none;
  border-color: #007acc;
  box-shadow: 0 0 0 2px rgba(0, 122, 204, 0.15);
}

.form-input:disabled,
.form-textarea:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.form-textarea {
  resize: vertical;
  min-height: 70px;
}

.form-help {
  display: block;
  margin-top: 0.35rem;
  color: #6a6a6a;
  font-size: 0.8rem;
  font-style: italic;
}

.form-row {
  display: flex;
  gap: 1.5rem;
  align-items: flex-start;
}

.flex-1 {
  flex: 1;
  min-width: 0;
}

.root-selector {
  display: flex;
  gap: 0.5rem;
}

.root-selector .form-input {
  flex: 1;
}

/* ═══════ CI Toggle Group ═══════ */
.ci-toggle-group {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  min-width: 180px;
}

/* ═══════ Buttons ═══════ */
.btn {
  padding: 0.7rem 1.5rem;
  border: none;
  border-radius: 6px;
  font-size: 0.92rem;
  cursor: pointer;
  transition: all 0.2s ease;
  font-weight: 500;
}

.btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.btn-sm {
  padding: 0.5rem 1rem;
  font-size: 0.85rem;
}

.btn-secondary {
  background: #3e3e42;
  color: #d4d4d4;
}

.btn-secondary:hover:not(:disabled) {
  background: #505054;
}

.btn-success {
  background: #007acc;
  color: white;
}

.btn-success:hover:not(:disabled) {
  background: #0098ff;
}

.btn-link {
  background: none;
  border: none;
  color: #007acc;
  font-size: 0.85rem;
  padding: 0;
  cursor: pointer;
  font-weight: 500;
  transition: color 0.15s ease;
}

.btn-link:hover {
  color: #0098ff;
  text-decoration: none;
}

/* ═══════ Switch ═══════ */
.switch {
  position: relative;
  display: inline-block;
  width: 50px;
  height: 24px;
}

.switch input {
  opacity: 0;
  width: 0;
  height: 0;
}

.slider {
  position: absolute;
  cursor: pointer;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: #3e3e42;
  transition: 0.3s;
}

.slider:before {
  position: absolute;
  content: "";
  height: 18px;
  width: 18px;
  left: 3px;
  bottom: 3px;
  background-color: #858585;
  transition: 0.3s;
}

input:checked + .slider {
  background-color: #007acc;
}

input:checked + .slider:before {
  transform: translateX(26px);
  background-color: white;
}

input:focus + .slider {
  box-shadow: 0 0 1px #007acc;
}

.slider.round {
  border-radius: 24px;
}

.slider.round:before {
  border-radius: 50%;
}

/* ═══════ Scope Grid ═══════ */
.scope-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 1.25rem;
  margin-bottom: 1.25rem;
}

.scope-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 0.5rem;
}

.scope-header-label {
  display: flex;
  align-items: center;
  gap: 0.4rem;
}

.scope-icon {
  font-size: 0.9rem;
}

.scope-header label {
  margin: 0;
  font-weight: 600;
}

.path-list {
  background: #1e1e1e;
  border: 1px solid #3e3e42;
  border-radius: 6px;
  min-height: 100px;
  max-height: 160px;
  overflow-y: auto;
  padding: 0.5rem;
}

.path-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0.35rem 0.6rem;
  background: #2d2d30;
  border-radius: 4px;
  margin-bottom: 0.3rem;
  font-size: 0.85rem;
  transition: background 0.15s ease;
}

.path-item:hover {
  background: #37373d;
}

.path-item.exclude {
  border-left: 3px solid #f48771;
  padding-left: 0.45rem;
}

.path-text {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  flex: 1;
  color: #d4d4d4;
  font-family: 'Cascadia Code', 'Fira Code', 'Consolas', monospace;
  font-size: 0.83rem;
}

.path-empty {
  color: #555;
  font-size: 0.83rem;
  text-align: center;
  padding: 1.5rem 0;
  font-style: italic;
}

.path-remove {
  background: none;
  border: none;
  color: #6a6a6a;
  font-size: 1.1rem;
  cursor: pointer;
  padding: 0 0 0 0.5rem;
  transition: color 0.15s ease;
}

.path-remove:hover {
  color: #f48771;
}

/* ═══════ Scope Toggles ═══════ */
.scope-toggles {
  display: flex;
  gap: 2rem;
  padding: 0.75rem 0 0 0;
  border-top: 1px solid #3e3e42;
}

.checkbox-label {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  cursor: pointer;
  font-size: 0.88rem;
  color: #d4d4d4;
}

.checkbox-label input {
  cursor: pointer;
  accent-color: #007acc;
  width: 16px;
  height: 16px;
}

.checkbox-text code {
  background: #1e1e1e;
  padding: 0.1rem 0.35rem;
  border-radius: 3px;
  font-size: 0.8rem;
  color: #ce9178;
}
</style>

