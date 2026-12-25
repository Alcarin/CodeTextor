<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount, watch } from 'vue';
import { useCurrentProject } from '../composables/useCurrentProject';
import { useNavigation } from '../composables/useNavigation';
import { backend } from '../api/backend';
import ProgressBar from '../components/ProgressBar.vue';
import ProjectFormModal from '../components/ProjectFormModal.vue';
import type { IndexingProgress, ProjectStats, IndexedFile } from '../types';
import { EventsOn } from '../../wailsjs/runtime/runtime';

// Get current project and navigation
const { currentProject, refreshCurrentProject } = useCurrentProject();
const { navigateTo } = useNavigation();

// Indexing state
const progress = ref<IndexingProgress>({
  totalFiles: 0,
  processedFiles: 0,
  currentFile: '',
  status: 'idle'
});
const indexingEnabled = ref(false);
const projectStats = ref<ProjectStats | null>(null);
const statsError = ref('');
const isLoadingStats = ref(false);
const indexedFiles = ref<IndexedFile[]>([]);
const isLoadingFiles = ref(false);
const searchText = ref('');
const languageFilter = ref('');
const supportedExtensions = ref<string[]>([]);
const sortKey = ref('path');
const sortOrder = ref(1);
const isProjectFormOpen = ref(false);
const isInitializing = ref(false);

const openProjectSettings = () => {
  isProjectFormOpen.value = true;
};

const handleProjectSave = async () => {
  await refreshCurrentProject();
  await loadProjectStats();
  await fetchIndexedFiles();
  isProjectFormOpen.value = false;
};

const includePathsCount = computed(() => currentProject.value?.config.includePaths?.length || 0);
const excludePathsCount = computed(() => currentProject.value?.config.excludePatterns?.length || 0);

// Computed properties
const isIndexing = computed(() => progress.value.status === 'indexing');
const progressPercentage = computed(() => {
  if (progress.value.totalFiles === 0) return 0;
  return Math.round((progress.value.processedFiles / progress.value.totalFiles) * 100);
});
const hasCurrentProject = computed(() => currentProject.value !== null);

const loadProjectStats = async () => {
  if (!currentProject.value) {
    projectStats.value = null;
    statsError.value = '';
    return;
  }
  isLoadingStats.value = true;
  try {
    const stats = await backend.getProjectStats(currentProject.value.id);
    projectStats.value = stats || null;
    statsError.value = '';
  } catch (error) {
    console.error('Failed to load project stats:', error);
    statsError.value = error instanceof Error ? error.message : 'Unknown error';
    projectStats.value = null;
  } finally {
    isLoadingStats.value = false;
  }
};

const displayedFiles = computed(() => {
  let filtered = [...indexedFiles.value];

  if (searchText.value) {
    const q = searchText.value.toLowerCase();
    filtered = filtered.filter(f => f.path.toLowerCase().includes(q));
  }

  if (languageFilter.value) {
    filtered = filtered.filter(f => f.languages?.includes(languageFilter.value));
  }

  filtered.sort((a: any, b: any) => {
    const valA = a[sortKey.value];
    const valB = b[sortKey.value];
    
    if (typeof valA === 'string' && typeof valB === 'string') {
      return valA.localeCompare(valB) * sortOrder.value;
    }
    
    return ((valA || 0) - (valB || 0)) * sortOrder.value;
  });

  return filtered;
});

const toggleSort = (key: string) => {
  if (sortKey.value === key) {
    sortOrder.value *= -1;
  } else {
    sortKey.value = key;
    sortOrder.value = 1;
  }
};

const availableLanguages = computed(() => {
  const dataset = new Set<string>();
  indexedFiles.value.forEach(f => {
    f.languages?.forEach(l => dataset.add(l));
  });
  return Array.from(dataset).sort();
});

const fetchIndexedFiles = async () => {
    if (!currentProject.value) return;
    isLoadingFiles.value = true;
    try {
        const result = await backend.getIndexedFiles(currentProject.value.id);
        indexedFiles.value = result || [];
    } catch (error) {
        console.error('Failed to fetch indexed files:', error);
    } finally {
        isLoadingFiles.value = false;
    }
};

const loadSupportedExtensions = async () => {
    try {
        supportedExtensions.value = await backend.getSupportedExtensions();
    } catch (error) {
        console.error('Failed to load supported extensions:', error);
    }
};

const triggerIndexingRun = async (): Promise<boolean> => {
  if (!currentProject.value) {
    return false;
  }

  try {
    await backend.startIndexing(currentProject.value.id);
    await loadProjectStats();
    return true;
  } catch (error: any) {
    console.error('Failed to start indexing:', error);
    const message = error?.message || String(error);
    alert(`Failed to start indexing: ${message}`);
    return false;
  }
};

/**
 * Enables continuous indexing for the current project.
 */
const enableContinuousIndexing = async () => {
  if (!currentProject.value) {
    alert('Please select a project first');
    indexingEnabled.value = false;
    return;
  }

  try {
    await backend.setProjectIndexing(currentProject.value.id, true);
    await refreshCurrentProject();
    const started = await triggerIndexingRun();
    if (!started) {
      await backend.setProjectIndexing(currentProject.value.id, false);
      await refreshCurrentProject();
      indexingEnabled.value = false;
      return;
    }
    indexingEnabled.value = true;
  } catch (error) {
    console.error('Failed to enable indexing:', error);
    alert('Failed to enable indexing: ' + (error instanceof Error ? error.message : 'Unknown error'));
    indexingEnabled.value = false;
  }
};

/**
 * Disables continuous indexing.
 */
const disableContinuousIndexing = async () => {
  if (!currentProject.value) {
    return;
  }

  try {
    await backend.setProjectIndexing(currentProject.value.id, false);
    await refreshCurrentProject();
    await loadProjectStats();
    await backend.stopIndexing(currentProject.value.id);
    indexingEnabled.value = false;
    progress.value = {
      ...progress.value,
      status: 'idle',
      currentFile: '',
      error: ''
    };
  } catch (error) {
    console.error('Failed to disable indexing:', error);
    alert('Failed to disable indexing: ' + (error instanceof Error ? error.message : 'Unknown error'));
  }
};

const indexingToggleLabel = computed(() =>
  indexingEnabled.value ? 'Disable continuous indexing' : 'Enable continuous indexing'
);

const getFileName = (relativePath: string) => {
	const normalized = relativePath || '';
	const parts = normalized.split('/');
	return parts[parts.length - 1] || normalized;
};

const formatDate = (timestamp: number) => {
    if (!timestamp) return '—';
    return new Date(timestamp * 1000).toLocaleString();
};

let progressEventOff: (() => void) | null = null;

onMounted(async () => {
  progressEventOff = EventsOn('project:status', (payload: any) => {
    if (!payload || !payload.projectId || !currentProject.value) return;
    if (payload.projectId !== currentProject.value.id) return;

    const previousStatus = progress.value.status;
    progress.value = {
      totalFiles: payload.totalFiles,
      processedFiles: payload.processedFiles,
      currentFile: payload.currentFile || '',
      status: payload.status,
      error: payload.error
    };

    if (payload.status === 'completed' && previousStatus !== 'completed') {
      loadProjectStats();
      fetchIndexedFiles();
    }

    if (payload.status === 'error') {
      indexingEnabled.value = false;
    }
    
    const projectId = currentProject.value?.id;
    if (payload.status === 'completed' && indexingEnabled.value && projectId) {
      triggerIndexingRun().then(started => {
        if (!started) {
          indexingEnabled.value = false;
          backend.setProjectIndexing(projectId, false);
        }
      });
    }
  });

  if (!currentProject.value) return;

  isInitializing.value = true;
  try {
    await refreshCurrentProject();
    await loadProjectStats();
    if (!currentProject.value) return;

    indexingEnabled.value = currentProject.value.isIndexing;
    const latest = await backend.getIndexingProgress(currentProject.value.id);
    progress.value = latest;

    await loadProjectStats();
    await fetchIndexedFiles();
    await loadSupportedExtensions();
  } finally {
    isInitializing.value = false;
  }
});

onBeforeUnmount(() => {
  if (progressEventOff) {
    progressEventOff();
    progressEventOff = null;
  }
});

watch(currentProject, async (project, previous) => {
  if (isInitializing.value) return;

  if (project) {
    if (!previous || project.id !== previous.id) {
      isInitializing.value = true;
      try {
        await refreshCurrentProject();
        await loadProjectStats();
        const refreshedProject = currentProject.value;
        if (!refreshedProject) return;

        indexingEnabled.value = refreshedProject.isIndexing;
        progress.value = {
          totalFiles: 0,
          processedFiles: 0,
          currentFile: '',
          status: 'idle'
        };
        await fetchIndexedFiles();
      } finally {
        isInitializing.value = false;
      }
    }
  } else {
    indexingEnabled.value = false;
    progress.value = {
      totalFiles: 0,
      processedFiles: 0,
      currentFile: '',
      status: 'idle'
    };
    indexedFiles.value = [];
    projectStats.value = null;
    statsError.value = '';
  }
});

watch(() => progress.value.status, (status) => {
  if (status === 'completed') {
    fetchIndexedFiles();
    loadProjectStats();
  }
});
</script>

<template>
  <div class="indexing-view">
    <div v-if="hasCurrentProject && currentProject">
      <div class="global-progress-card">
        <div class="global-progress-header">
          <div class="global-progress-summary">
            <span class="label">Continuous indexing</span>
            <h3>{{ currentProject.name }}</h3>
            <p class="status-line">Status: {{ progress.status.toUpperCase() }}</p>
          </div>
          <div class="global-progress-actions">
            <label class="indexing-toggle" :class="{ active: indexingEnabled }">
              <input
                type="checkbox"
                :checked="indexingEnabled"
                @click="indexingEnabled ? disableContinuousIndexing() : enableContinuousIndexing()"
                aria-label="Toggle continuous indexing"
              />
              <span class="toggle-track">
                <span class="toggle-thumb"></span>
              </span>
              <span class="toggle-text">{{ indexingToggleLabel }}</span>
            </label>
          </div>
        </div>
        <ProgressBar 
          :progress="progressPercentage" 
          :is-indexing="isIndexing"
          height="12px"
        />
        <div class="global-progress-meta">
          <template v-if="progress.totalFiles > 0">
            <span>{{ progressPercentage }}% complete</span>
            <span>{{ progress.processedFiles }} / {{ progress.totalFiles }} files</span>
          </template>
          <span v-else>Awaiting first indexing run</span>
          <span v-if="isIndexing && progress.currentFile">Last indexed: {{ progress.currentFile }}</span>
        </div>
        <p v-if="statsError" class="stats-error">
          {{ statsError }}
        </p>
        <div v-if="progress.status === 'error' && progress.error" class="error-banner">
          <strong>Error:</strong> {{ progress.error }}
        </div>
      </div>

      <div class="config-summary-card">
        <div class="summary-item">
          <span class="summary-label">Embedding Model</span>
          <div class="summary-value">
            <strong>{{ currentProject.config.embeddingModelInfo?.displayName || currentProject.config.embeddingModel || 'None' }}</strong>
            <span class="summary-detail">{{ currentProject.config.embeddingModelInfo?.dimension || '?' }} dimensions</span>
          </div>
        </div>
        <div class="summary-item">
          <span class="summary-label">Project Scope</span>
          <div class="summary-value">
            <span>{{ includePathsCount }} folders included, {{ excludePathsCount }} excluded</span>
          </div>
        </div>
        <div class="summary-actions">
          <button type="button" class="btn btn-secondary btn-sm" @click="openProjectSettings">
            Edit Configuration
          </button>
        </div>
      </div>

      <div class="section dashboard-section">
        <div class="section-header">
          <h3>Indexed Files Dashboard</h3>
          <p>Monitor and explore all code files currently in the semantic index. Filtering is automatically managed by parser support ({{ supportedExtensions.join(', ') }}).</p>
        </div>

        <div class="dashboard-controls">
          <div class="search-box">
            <span class="search-icon">🔍</span>
            <input 
              v-model="searchText" 
              type="text" 
              placeholder="Search files by path..." 
              class="search-input"
            />
          </div>
          <div class="filter-box">
            <select v-model="languageFilter" class="language-select">
              <option value="">All Languages</option>
              <option v-for="lang in availableLanguages" :key="lang" :value="lang">
                {{ lang.charAt(0).toUpperCase() + lang.slice(1) }}
              </option>
            </select>
          </div>
        </div>

        <div class="file-dashboard">
          <div v-if="isLoadingFiles" class="loading-overlay">
            <div class="spinner"></div>
            <span>Loading file metadata...</span>
          </div>

          <table v-if="displayedFiles.length > 0" class="dashboard-table">
            <thead>
              <tr>
                <th @click="toggleSort('path')" class="sortable">
                  File Path <span v-if="sortKey === 'path'">{{ sortOrder === 1 ? '↑' : '↓' }}</span>
                </th>
                <th>Languages</th>
                <th @click="toggleSort('symbols')" class="num-col sortable">
                  Symbols <span v-if="sortKey === 'symbols'">{{ sortOrder === 1 ? '↑' : '↓' }}</span>
                </th>
                <th @click="toggleSort('lines')" class="num-col sortable">
                  Lines <span v-if="sortKey === 'lines'">{{ sortOrder === 1 ? '↑' : '↓' }}</span>
                </th>
                <th>Size</th>
                <th @click="toggleSort('lastModified')" class="sortable">
                  Last Modified <span v-if="sortKey === 'lastModified'">{{ sortOrder === 1 ? '↑' : '↓' }}</span>
                </th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="file in displayedFiles" :key="file.path">
                <td>
                  <div class="file-name">{{ getFileName(file.path) }}</div>
                  <div class="file-path">{{ file.path }}</div>
                </td>
                <td>
                  <div class="lang-tags">
                    <span v-for="lang in file.languages" :key="lang" class="lang-tag" :class="lang">
                      {{ lang }}
                    </span>
                    <span v-if="!file.languages || file.languages.length === 0" class="muted">text</span>
                  </div>
                </td>
                <td class="num-col">{{ file.symbols }}</td>
                <td class="num-col">{{ file.lines }}</td>
                <td>{{ file.size }}</td>
                <td class="date-col">{{ formatDate(file.lastModified) }}</td>
              </tr>
            </tbody>
          </table>

          <div v-else-if="!isLoadingFiles" class="empty-state">
            <div class="empty-icon">🗂️</div>
            <p v-if="searchText || languageFilter">No files match your filters.</p>
            <p v-else>No files have been indexed yet. Start indexing to see results here.</p>
          </div>
        </div>
      </div>
    </div>

    <div v-else class="section no-project-state">
      <div class="empty-icon">📁</div>
      <h3>No Project Selected</h3>
      <p>Go to the Projects page to create a new project or select an existing one.</p>
      <button @click="navigateTo('projects')" class="btn btn-primary" style="margin-top: 1rem">
        Go to Projects
      </button>
    </div>

    <!-- Project Configuration Modal -->
    <ProjectFormModal
      v-if="isProjectFormOpen"
      :project="currentProject"
      @cancel="isProjectFormOpen = false"
      @save="handleProjectSave"
    />
  </div>
</template>

<style scoped>
.indexing-view {
  width: 100%;
}

.global-progress-card {
  background: #252526;
  border: 1px solid #3e3e42;
  border-radius: 8px;
  padding: 1.5rem;
  margin-bottom: 1.5rem;
}

.global-progress-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 1rem;
  margin-bottom: 1rem;
}

.global-progress-actions {
  display: flex;
  align-items: center;
  gap: 0.75rem;
}

.global-progress-summary .label {
  display: block;
  text-transform: uppercase;
  color: #858585;
  font-size: 0.75rem;
  letter-spacing: 0.08em;
  margin-bottom: 0.35rem;
}

.global-progress-summary h3 {
  margin: 0;
  color: #d4d4d4;
  font-size: 1.4rem;
}

.global-progress-summary .status-line {
  margin: 0.35rem 0 0 0;
  color: #858585;
  font-size: 0.85rem;
}

.indexing-toggle {
  display: inline-flex;
  align-items: center;
  gap: 0.75rem;
  padding: 0.4rem 0.7rem 0.4rem 0.4rem;
  border-radius: 999px;
  background: transparent;
  border: none;
  color: #d4d4d4;
  cursor: pointer;
  transition: color 0.2s ease;
}

.indexing-toggle:hover {
  color: #ffffff;
}

.indexing-toggle input {
  display: none;
}

.toggle-track {
  position: relative;
  width: 46px;
  height: 24px;
  background: #3e3e42;
  border-radius: 12px;
  transition: background 0.2s ease;
}

.toggle-thumb {
  position: absolute;
  top: 3px;
  left: 3px;
  width: 18px;
  height: 18px;
  border-radius: 50%;
  background: #d4d4d4;
  transition: transform 0.2s ease, background 0.2s ease;
}

.indexing-toggle.active .toggle-track {
  background: #007acc;
}

.indexing-toggle.active .toggle-thumb {
  transform: translateX(22px);
  background: #fff;
}

.toggle-text {
  font-size: 0.9rem;
  font-weight: 500;
}

.global-progress-meta {
  margin-top: 0.75rem;
  display: flex;
  flex-wrap: wrap;
  gap: 1rem;
  color: #858585;
  font-size: 0.85rem;
}

.error-banner {
  margin-top: 1rem;
  padding: 0.9rem 1rem;
  background: #5a1a1a;
  border: 1px solid #dc3545;
  border-radius: 6px;
  color: #ff9a9a;
  font-size: 0.9rem;
}

.section {
  background: #252526;
  border: 1px solid #3e3e42;
  border-radius: 8px;
  padding: 1.5rem;
  margin-bottom: 1.5rem;
}

.section h3 {
  margin: 0 0 1rem 0;
  font-size: 1.1rem;
  color: #d4d4d4;
}

.section-header {
  margin-bottom: 1.25rem;
}

.section-header p {
  margin: 0.25rem 0 0 0;
  color: #858585;
  font-size: 0.9rem;
}

.file-name {
  font-weight: 600;
  color: #d4d4d4;
}

.file-path {
  color: #6f6f6f;
  font-size: 0.75rem;
  margin-top: 0.25rem;
  word-break: break-all;
}

.empty-state {
  text-align: center;
  color: #858585;
  padding: 2rem 1rem;
}

.btn {
  padding: 0.75rem 1.5rem;
  border: none;
  border-radius: 6px;
  font-size: 0.95rem;
  cursor: pointer;
  transition: all 0.2s ease;
}

.btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.btn-primary {
  background: #007acc;
  color: white;
}

.btn-primary:hover:not(:disabled) {
  background: #005a9e;
}

.btn-secondary {
  background: #6c757d;
  color: white;
}

.btn-secondary:hover {
  background: #5a6268;
}

.stats-error {
  color: #f28b82;
  margin-top: 0.5rem;
  font-size: 0.85rem;
}

.no-project-state {
  text-align: center;
  padding: 2rem;
  color: #858585;
}

.empty-icon {
  font-size: 4rem;
  margin-bottom: 1rem;
}

.dashboard-controls {
  display: grid;
  grid-template-columns: 1fr 200px;
  gap: 1rem;
  margin-bottom: 1.5rem;
  background: var(--bg-card-alt);
  padding: 0.8rem;
  border-radius: 8px;
  border: 1px solid var(--border-color);
  align-items: center;
}

.search-box {
  position: relative;
  display: flex;
  align-items: center;
  min-width: 0;
}

.search-input {
  width: 100%;
  padding: 0.6rem 1rem 0.6rem 2.5rem;
  background: var(--bg-input);
  border: 1px solid var(--border-color);
  border-radius: 6px;
  color: var(--text-main);
}

.filter-box {
  display: flex;
  min-width: 0;
}

.language-select {
  width: 100%;
  padding: 0.6rem 2rem 0.6rem 1rem;
  background: var(--bg-input);
  border: 1px solid var(--border-color);
  border-radius: 6px;
  color: var(--text-main);
  font-size: 0.9rem;
  cursor: pointer;
  appearance: none;
  background-image: url("data:image/svg+xml;charset=UTF-8,%3csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 24 24' fill='none' stroke='rgba(255,255,255,0.5)' stroke-width='2' stroke-linecap='round' stroke-linejoin='round'%3e%3cpolyline points='6 9 12 15 18 9'%3e%3c/polyline%3e%3c/svg%3e");
  background-repeat: no-repeat;
  background-position: right 0.75rem center;
  background-size: 1rem;
}

.language-select:focus {
  outline: none;
  border-color: var(--accent-light);
  box-shadow: 0 0 0 2px rgba(100, 108, 255, 0.2);
}

.search-icon {
  position: absolute;
  left: 0.75rem;
  top: 50%;
  transform: translateY(-50%);
  color: #858585;
  font-size: 0.9rem;
}

.search-input {
  width: 100%;
  background: #1b1b1b;
  border: 1px solid #3e3e42;
  color: #d4d4d4;
  border-radius: 6px;
  padding: 0.5rem 0.75rem 0.5rem 2.25rem;
  font-size: 0.9rem;
}

.language-select {
  background: #1b1b1b;
  border: 1px solid #3e3e42;
  color: #d4d4d4;
  border-radius: 6px;
  padding: 0.5rem 0.75rem;
  font-size: 0.9rem;
  min-width: 150px;
}

.dashboard-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.9rem;
}

.dashboard-table th {
  text-align: left;
  padding: 0.75rem;
  color: #858585;
  font-weight: 500;
  border-bottom: 1px solid #3e3e42;
  background: #202023;
}

.dashboard-table th.sortable {
  cursor: pointer;
  user-select: none;
}

.dashboard-table th.sortable:hover {
  background: #2d2f34;
  color: #7c6bff;
}

.dashboard-table td {
  padding: 0.75rem;
  border-bottom: 1px solid #2d2d30;
  vertical-align: middle;
}

.dashboard-table tr:hover td {
  background: #2a2d2e;
}

.num-col {
  text-align: right;
  font-family: 'JetBrains Mono', monospace;
  width: 80px;
}

.date-col {
  color: #858585;
  font-size: 0.85rem;
  white-space: nowrap;
}

.lang-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem;
}

.lang-tag {
  padding: 0.1rem 0.4rem;
  border-radius: 4px;
  font-size: 0.75rem;
  font-weight: 600;
  text-transform: uppercase;
  background: #3e3e42;
  color: #d4d4d4;
}

.lang-tag.go { background: #00add8; color: #fff; }

.lang-tag.typescript, .lang-tag.ts { background: #3178c6; color: #fff; }

.lang-tag.javascript, .lang-tag.js { background: #f7df1e; color: #000; }

.lang-tag.python, .lang-tag.py { background: #3776ab; color: #fff; }

.lang-tag.rust { background: #dea584; color: #000; }

.loading-overlay {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 1rem;
  padding: 3rem;
  color: #858585;
}

.spinner {
  width: 24px;
  height: 24px;
  border: 2px solid rgba(124, 107, 255, 0.2);
  border-top-color: #7c6bff;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.muted {
  color: #555;
  font-style: italic;
}

.config-summary-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1.5rem;
  flex-wrap: wrap;
  background: #252526;
  border: 1px solid #3e3e42;
  border-radius: 8px;
  padding: 1.25rem 1.5rem;
  margin-bottom: 1.5rem;
}

.summary-item {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  min-width: 180px;
}

.summary-label {
  font-size: 0.75rem;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: #858585;
}

.summary-value {
  display: flex;
  align-items: baseline;
  gap: 0.5rem;
  flex-wrap: wrap;
  color: #d4d4d4;
  font-size: 0.95rem;
}

.summary-value strong {
  color: #ffffff;
  font-weight: 600;
}

.summary-detail {
  color: #9e9e9e;
  font-size: 0.85rem;
}

.summary-actions {
  display: flex;
  align-items: center;
  margin-left: auto;
}

.btn-sm {
  padding: 0.45rem 0.9rem;
  font-size: 0.85rem;
}
</style>
