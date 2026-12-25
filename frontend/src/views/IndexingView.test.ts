import { describe, it, expect, vi, beforeEach } from 'vitest';
import { mount, flushPromises } from '@vue/test-utils';
import { ref, computed } from 'vue';
import IndexingView from './IndexingView.vue';
import { backend } from '../api/backend';
import { useCurrentProject } from '../composables/useCurrentProject';
import { useNavigation } from '../composables/useNavigation';

vi.mock('../composables/useCurrentProject');
vi.mock('../composables/useNavigation');
vi.mock('../api/backend', () => ({
  backend: {
    getAppVersion: vi.fn().mockResolvedValue('v0.1.0'),
    getEmbeddingCapabilities: vi.fn().mockResolvedValue({
      canDownload: true,
      canCompute: true,
      requiresOnnx: false,
      availableProviders: []
    }),
    listEmbeddingModels: vi.fn().mockResolvedValue([]),
    getProjectStats: vi.fn().mockResolvedValue({
      totalFiles: 0,
      totalChunks: 0,
      totalSymbols: 0,
      databaseSize: 0,
      convertValues: (value: any) => value
    }),
    getIndexingProgress: vi.fn().mockResolvedValue({
      totalFiles: 0,
      processedFiles: 0,
      currentFile: '',
      status: 'idle'
    }),
    getGitIgnorePatterns: vi.fn().mockResolvedValue([]),
    getIndexedFiles: vi.fn().mockResolvedValue([]),
    selectDirectory: vi.fn().mockResolvedValue('/tmp'),
    setProjectIndexing: vi.fn().mockResolvedValue(undefined),
    startIndexing: vi.fn().mockResolvedValue(undefined),
    stopIndexing: vi.fn().mockResolvedValue(undefined),
    reindexProject: vi.fn().mockResolvedValue(undefined),
    updateProjectConfig: vi.fn().mockResolvedValue({}),
    getSupportedExtensions: vi.fn().mockResolvedValue([])
  }
}));

// Mock ProjectFormModal to avoid deep nesting
vi.mock('../components/ProjectFormModal.vue', () => ({
  default: {
    name: 'ProjectFormModal',
    template: '<div class="mock-project-form">Modal</div>'
  }
}));

vi.mock('../../wailsjs/runtime/runtime', () => ({
  EventsOn: vi.fn().mockReturnValue(() => {}),
  EventsOnMultiple: vi.fn().mockReturnValue(() => {}),
  EventsOnce: vi.fn().mockReturnValue(() => {}),
  EventsOff: vi.fn(),
  EventsOffAll: vi.fn()
}));

describe('IndexingView.vue', () => {
  const setCurrentProjectMock = vi.fn();
  const navigateToMock = vi.fn();
  const currentProjectRef = ref<any>(null);
  const backendMock = vi.mocked(backend);

  const mockProject = (overrides = {}) => ({
    id: 'p1',
    name: 'Test Project',
    isIndexing: false,
    expectedFiles: 0,
    processedFiles: 0,
    createdAt: new Date().toISOString(),
    updatedAt: new Date().toISOString(),
    config: {
      rootPath: '/root',
      embeddingModel: 'm1',
      embeddingModelInfo: { displayName: 'Model 1', dimension: 384 },
      includePaths: ['.'],
      excludePatterns: [],
      continuousIndexing: true,
      useGitIgnore: true,
      autoExcludeHidden: true
    },
    ...overrides
  });

  beforeEach(() => {
    currentProjectRef.value = null;
    vi.mocked(useCurrentProject).mockReturnValue({
      currentProject: currentProjectRef,
      loading: ref(false),
      hasCurrentProject: computed(() => currentProjectRef.value !== null),
      currentProjectId: computed(() => currentProjectRef.value?.id ?? null),
      setCurrentProject: setCurrentProjectMock,
      loadCurrentProject: vi.fn(),
      clearCurrentProject: vi.fn(),
      refreshCurrentProject: vi.fn(),
    });
    vi.mocked(useNavigation).mockReturnValue({
      currentView: ref('indexing'),
      navigateTo: navigateToMock,
    });
    setCurrentProjectMock.mockClear();
    navigateToMock.mockClear();
    vi.clearAllMocks();
  });

  it('renders no project state', () => {
    const wrapper = mount(IndexingView);
    expect(wrapper.text()).toContain('No Project Selected');
  });

  it('renders summary and edit button when project is selected', async () => {
    currentProjectRef.value = mockProject();
    const wrapper = mount(IndexingView);
    await flushPromises();

    expect(wrapper.text()).toContain('Test Project');
    expect(wrapper.text()).toContain('Embedding Model');
    expect(wrapper.find('.summary-actions button').text()).toContain('Edit Configuration');
    
    // Check summary values
    expect(wrapper.text()).toContain('Model 1');
    expect(wrapper.text()).toContain('1 folders included, 0 excluded');
  });

  it('opens ProjectFormModal when Edit Configuration is clicked', async () => {
    currentProjectRef.value = mockProject();
    const wrapper = mount(IndexingView);
    await flushPromises();

    const editBtn = wrapper.findAll('button').find(b => b.text().includes('Edit Configuration'));
    await editBtn?.trigger('click');
    
    expect(wrapper.findComponent({ name: 'ProjectFormModal' }).exists()).toBe(true);
  });

  it('no longer contains embedding and scope configuration cards', async () => {
    currentProjectRef.value = mockProject();
    const wrapper = mount(IndexingView);
    await flushPromises();

    // These headers should NOT exist as full section headers anymore
    const h3s = wrapper.findAll('h3').map(h => h.text());
    expect(h3s).not.toContain('Embedding model');
    expect(h3s).not.toContain('Indexing Scope');
  });

  it('shows file dashboard based on current config', async () => {
    currentProjectRef.value = mockProject();
    backendMock.getIndexedFiles.mockResolvedValue([
      { path: 'file1.ts', languages: ['typescript'], symbols: 10, lines: 100, size: '1KB', lastModified: Math.floor(Date.now() / 1000) }
    ]);

    const wrapper = mount(IndexingView);
    await flushPromises();

    expect(wrapper.text()).toContain('Indexed Files Dashboard');
    expect(wrapper.text()).toContain('file1.ts');
  });

  it('shows progress during indexing', async () => {
    currentProjectRef.value = mockProject({ isIndexing: true });
    backendMock.getIndexingProgress.mockResolvedValue({
      totalFiles: 100,
      processedFiles: 25,
      currentFile: 'test.js',
      status: 'indexing',
    });

    const wrapper = mount(IndexingView);
    await flushPromises();

    expect(wrapper.find('.global-progress-meta').text()).toContain('25% complete');
    expect(wrapper.find('.global-progress-meta').text()).toContain('25 / 100 files');
    expect(wrapper.find('.status-line').text()).toContain('Status: INDEXING');
  });

  it('closes project configuration modal when cancel is emitted', async () => {
    currentProjectRef.value = mockProject();
    const wrapper = mount(IndexingView, {
      global: {
        stubs: {
          ProjectFormModal: {
            template: '<div class="project-form-modal-stub"><button class="cancel-stub" @click="$emit(\'cancel\')">Cancel</button></div>',
          },
        },
      },
    });
    await flushPromises();

    await wrapper.find('.summary-actions button').trigger('click');
    expect(wrapper.find('.project-form-modal-stub').exists()).toBe(true);

    await wrapper.find('.cancel-stub').trigger('click');
    expect(wrapper.find('.project-form-modal-stub').exists()).toBe(false);
  });

  it('triggers backend.reindexProject after confirming Reindex dialog', async () => {
    currentProjectRef.value = mockProject();
    backendMock.getIndexingProgress.mockResolvedValue({
      totalFiles: 10,
      processedFiles: 10,
      currentFile: '',
      status: 'idle',
    });
    const wrapper = mount(IndexingView, {
      global: {
        stubs: {
          UiConfirmDialog: true,
        },
      },
    });
    await flushPromises();

    const reindexBtn = wrapper.findAll('.summary-actions button').find((b) => b.text().includes('Reindex'));
    expect(reindexBtn).toBeDefined();
    await reindexBtn!.trigger('click');

    const dialog = wrapper.findComponent({ name: 'UiConfirmDialog' });
    expect(dialog.exists()).toBe(true);
    expect(dialog.props('open')).toBe(true);

    dialog.vm.$emit('confirm');
    await flushPromises();

    expect(backendMock.reindexProject).toHaveBeenCalledWith('p1');
    expect(dialog.props('open')).toBe(false);
  });
});
