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
    pauseIndexing: vi.fn().mockResolvedValue(undefined),
    resumeIndexing: vi.fn().mockResolvedValue(undefined),
    stopIndexing: vi.fn().mockResolvedValue(undefined),
    reindexProject: vi.fn().mockResolvedValue(undefined),
    updateProjectConfig: vi.fn().mockResolvedValue({}),
    getSupportedExtensions: vi.fn().mockResolvedValue([])
  }
}));

vi.mock('@wailsio/runtime', () => ({
  Events: {
    On: vi.fn().mockReturnValue(() => {}),
    OnMultiple: vi.fn().mockReturnValue(() => {}),
    Once: vi.fn().mockReturnValue(() => {}),
    Off: vi.fn(),
  },
}));

describe('IndexingView.vue', () => {
  const setCurrentProjectMock = vi.fn();
  const navigateToMock = vi.fn();
  const openProjectFormMock = vi.fn();
  const openFileInOutlineMock = vi.fn();
  const openFileInChunksMock = vi.fn();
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
      previousView: ref('projects'),
      settingsSection: ref('llamacpp'),
      projectFormTarget: ref(null),
      projectFormReturnView: ref('projects'),
      targetFilePath: computed(() => null),
      navigateTo: navigateToMock,
      openSettings: vi.fn(),
      openProjectForm: openProjectFormMock,
      openFileInOutline: openFileInOutlineMock,
      openFileInChunks: openFileInChunksMock,
      consumeNavigationTarget: vi.fn().mockReturnValue(null),
      consumeTargetFilePath: vi.fn().mockReturnValue(null),
      goBack: vi.fn(),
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

  it('opens dedicated project form view when Edit Configuration is clicked', async () => {
    const project = mockProject();
    currentProjectRef.value = project;
    const wrapper = mount(IndexingView);
    await flushPromises();

    const editBtn = wrapper.findAll('button').find(b => b.text().includes('Edit Configuration'));
    await editBtn?.trigger('click');

    expect(openProjectFormMock).toHaveBeenCalledWith(project, 'indexing');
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

    const reindexBtn = wrapper.get('[aria-label="Reindex project"]');
    await reindexBtn.trigger('click');

    const dialog = wrapper.findComponent({ name: 'UiConfirmDialog' });
    expect(dialog.exists()).toBe(true);
    expect(dialog.props('open')).toBe(true);

    dialog.vm.$emit('confirm');
    await flushPromises();

    expect(backendMock.reindexProject).toHaveBeenCalledWith('p1');
    expect(dialog.props('open')).toBe(false);
  });

  it('opens a file in Outline or Chunks from the indexed files table', async () => {
    currentProjectRef.value = mockProject();
    backendMock.getIndexedFiles.mockResolvedValue([
      {
        path: 'src/app.ts',
        languages: ['typescript'],
        symbols: 5,
        lines: 42,
        size: '1KB',
        lastModified: Math.floor(Date.now() / 1000),
      },
    ]);

    const wrapper = mount(IndexingView);
    await flushPromises();

    await wrapper.find('[data-testid="open-outline-btn"]').trigger('click');
    expect(openFileInOutlineMock).toHaveBeenCalledWith('src/app.ts');

    await wrapper.find('[data-testid="open-chunks-btn"]').trigger('click');
    expect(openFileInChunksMock).toHaveBeenCalledWith('src/app.ts');
  });

  it('sorts indexed files by normalized byte size', async () => {
    currentProjectRef.value = mockProject();
    backendMock.getIndexedFiles.mockResolvedValue([
      { path: 'medium.ts', languages: ['typescript'], symbols: 1, lines: 10, size: '20 KB', lastModified: 1 },
      { path: 'large.ts', languages: ['typescript'], symbols: 1, lines: 10, size: '10 MB', lastModified: 1 },
      { path: 'small.ts', languages: ['typescript'], symbols: 1, lines: 10, size: '500 B', lastModified: 1 },
    ]);

    const wrapper = mount(IndexingView);
    await flushPromises();

    const sizeHeader = wrapper.findAll('th').find((th) => th.text().includes('Size'));
    expect(sizeHeader).toBeDefined();
    const sizeSortBtn = sizeHeader!.find('button');
    expect(sizeSortBtn.exists()).toBe(true);
    await sizeSortBtn.trigger('click');

    const getRowFiles = () => wrapper.findAll('tbody tr').map((tr) => tr.find('td').text());
    expect(getRowFiles()[0]).toContain('small.ts');
    expect(getRowFiles()[1]).toContain('medium.ts');
    expect(getRowFiles()[2]).toContain('large.ts');

    // Toggle descending
    await sizeSortBtn.trigger('click');
    expect(getRowFiles()[0]).toContain('large.ts');
    expect(getRowFiles()[1]).toContain('medium.ts');
    expect(getRowFiles()[2]).toContain('small.ts');
  });

  it('shows read-only auto-watch badge matching project config', async () => {
    currentProjectRef.value = mockProject({ config: { ...mockProject().config, continuousIndexing: true } });
    const wrapper = mount(IndexingView);
    await flushPromises();
    expect(wrapper.text()).toContain('Auto-watch: On');
    expect(wrapper.find('[aria-label="Toggle continuous indexing"]').exists()).toBe(false);
  });

  it('starts, pauses, resumes, and stops indexing via icon-only toolbar controls', async () => {
    currentProjectRef.value = mockProject({ isIndexing: false });
    backendMock.getIndexingProgress.mockResolvedValue({
      totalFiles: 10,
      processedFiles: 2,
      currentFile: 'a.ts',
      status: 'idle',
    });
    const wrapper = mount(IndexingView);
    await flushPromises();

    // Start from idle
    await wrapper.get('[aria-label="Start indexing"]').trigger('click');
    await flushPromises();
    expect(backendMock.startIndexing).toHaveBeenCalledWith('p1');
    expect(wrapper.find('.status-line').text()).toContain('Status: INDEXING');

    // Pause while indexing
    await wrapper.get('[aria-label="Pause indexing"]').trigger('click');
    await flushPromises();
    expect(backendMock.pauseIndexing).toHaveBeenCalledWith('p1');
    expect(wrapper.find('.status-line').text()).toContain('Status: PAUSED');

    // Resume from paused
    await wrapper.get('[aria-label="Resume indexing"]').trigger('click');
    await flushPromises();
    expect(backendMock.resumeIndexing).toHaveBeenCalledWith('p1');
    expect(wrapper.find('.status-line').text()).toContain('Status: INDEXING');

    // Stop while indexing
    await wrapper.get('[aria-label="Stop indexing"]').trigger('click');
    await flushPromises();
    expect(backendMock.stopIndexing).toHaveBeenCalledWith('p1');
    expect(wrapper.find('.status-line').text()).toContain('Status: IDLE');
  });

  it('reverts optimistic status if pauseIndexing fails', async () => {
    backendMock.pauseIndexing.mockRejectedValueOnce(new Error('pause failed'));
    backendMock.getIndexingProgress.mockResolvedValue({
      totalFiles: 10,
      processedFiles: 2,
      currentFile: 'a.ts',
      status: 'indexing',
    });
    currentProjectRef.value = mockProject({ isIndexing: true });
    const wrapper = mount(IndexingView);
    await flushPromises();

    await wrapper.get('[aria-label="Pause indexing"]').trigger('click');
    await flushPromises();

    expect(wrapper.find('.status-line').text()).toContain('Status: INDEXING');
  });

  it('fetches live indexing progress when switching active project', async () => {
    currentProjectRef.value = mockProject({ id: 'p1', name: 'Project 1' });
    const wrapper = mount(IndexingView);
    await flushPromises();

    backendMock.getIndexingProgress.mockResolvedValueOnce({
      totalFiles: 100,
      processedFiles: 52,
      currentFile: 'docs/README.md',
      status: 'paused',
    });

    currentProjectRef.value = mockProject({ id: 'p2', name: 'Project 2' });
    await flushPromises();

    expect(backendMock.getIndexingProgress).toHaveBeenCalledWith('p2');
    expect(wrapper.find('.global-progress-meta').text()).toContain('52% complete');
    expect(wrapper.find('.global-progress-meta').text()).toContain('52 / 100 files');
    expect(wrapper.find('.status-line').text()).toContain('Status: PAUSED');
  });
});
