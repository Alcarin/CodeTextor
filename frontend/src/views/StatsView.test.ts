import { describe, it, expect, vi, beforeEach } from 'vitest';
import { mount, flushPromises } from '@vue/test-utils';
import { ref, computed } from 'vue';
import StatsView from './StatsView.vue';
import { backend } from '../api/backend';
import { useCurrentProject } from '../composables/useCurrentProject';

vi.mock('../composables/useCurrentProject');
vi.mock('../api/events', () => ({
  onBackendEvent: vi.fn(() => () => {}),
}));
vi.mock('../api/backend', () => ({
  backend: {
    getProjectStats: vi.fn(),
    getProjectDetailedStats: vi.fn(),
    getDirectoryBreakdown: vi.fn().mockResolvedValue([]),
    getTopSymbolsPage: vi.fn().mockResolvedValue({
      items: [{ name: 'GetStats', kind: 'method', filePath: 'backend/internal/store/vector_store.go', line: 1774, callers: 12, resolved: true, isExternal: false }],
      total: 1,
    }),
    getTopFilesPage: vi.fn().mockResolvedValue({
      items: [{ path: 'backend/pkg/services/project_service.go', symbols: 95, chunks: 80, lines: 2955, sizeBytes: 98000, updatedAt: Math.floor(Date.now() / 1000) - 30 }],
      total: 1,
    }),
    getAppVersion: vi.fn().mockResolvedValue('v0.1.0'),
  },
}));

const sampleDetailed = {
  realFiles: 120,
  virtualFiles: 3,
  totalSourceBytes: 512000,
  totalTokens: 45200,
  totalOutlineNodes: 980,
  totalReferences: 340,
  resolvedReferences: 272,
  totalImplements: 14,
  documentedChunks: 600,
  totalChunks: 1000,
  languages: [
    { language: 'go', files: 70, symbols: 3200, chunks: 600 },
    { language: 'typescript', files: 50, symbols: 1800, chunks: 400 },
  ],
  fileTypes: [
    { extension: '.go', files: 70, sizeBytes: 320000 },
    { extension: '.ts', files: 50, sizeBytes: 192000 },
  ],
  symbolKinds: [
    { name: 'function', count: 1400 },
    { name: 'method', count: 900 },
  ],
  visibility: [{ name: 'public', count: 650 }],
  directories: [
    { name: 'backend', path: 'backend', isDir: true, files: 70, symbols: 3200, chunks: 600, sizeBytes: 320000 },
    { name: 'frontend', path: 'frontend', isDir: true, files: 50, symbols: 1800, chunks: 400, sizeBytes: 192000 },
  ],
  topCalledSymbols: [
    { name: 'GetStats', kind: 'method', filePath: 'backend/internal/store/vector_store.go', line: 1774, callers: 12, resolved: true, isExternal: false },
  ],
  topCalledInternal: [
    { name: 'GetStats', kind: 'method', filePath: 'backend/internal/store/vector_store.go', line: 1774, callers: 12, resolved: true, isExternal: false },
  ],
  topCalledExternal: [
    { name: 'fmt.Errorf', kind: 'reference', filePath: '', line: 0, callers: 30, resolved: false, isExternal: true },
  ],
  topFilesBySymbols: [
    { path: 'backend/pkg/services/project_service.go', symbols: 95, chunks: 80, lines: 2955, sizeBytes: 98000, updatedAt: Math.floor(Date.now() / 1000) - 30 },
  ],
  topFilesByLines: [
    { path: 'backend/pkg/services/project_service.go', symbols: 95, chunks: 80, lines: 2955, sizeBytes: 98000, updatedAt: Math.floor(Date.now() / 1000) - 30 },
  ],
  recentFiles: [
    { path: 'frontend/src/views/StatsView.vue', symbols: 12, chunks: 4, lines: 120, sizeBytes: 4200, updatedAt: Math.floor(Date.now() / 1000) - 10 },
  ],
  fileScatter: [
    { path: 'backend/pkg/services/project_service.go', lines: 2955, symbols: 95, chunks: 80, sizeBytes: 98000 },
  ],
  fileLineBuckets: [
    { name: '<100', count: 60 },
    { name: '100-250', count: 40 },
    { name: '>250', count: 20 },
  ],
  chunkTokenBuckets: [
    { name: '<150', count: 300 },
    { name: '150-400', count: 500 },
    { name: '>400', count: 200 },
  ],
  topFanOutSymbols: [
    { name: 'GetDetailedStats', kind: 'method', filePath: 'backend/internal/store/vector_store_stats.go', line: 13, callers: 0, calls: 14 },
  ],
  unreferencedSymbols: [
    { name: 'legacyHelper', kind: 'function', filePath: 'backend/internal/legacy.go', line: 42 },
  ],
  unreferencedCount: 1,
  moduleDependencies: [
    { source: 'services', target: 'store', count: 28 },
  ],
  computedAtUnix: Math.floor(Date.now() / 1000),
};

describe('StatsView.vue', () => {
  const currentProjectRef = ref<any>(null);
  const backendMock = vi.mocked(backend);

  beforeEach(() => {
    currentProjectRef.value = { id: 'p1', name: 'Test Project', path: '/root' };
    vi.mocked(useCurrentProject).mockReturnValue({
      currentProject: currentProjectRef,
      loading: ref(false),
      hasCurrentProject: computed(() => true),
      currentProjectId: computed(() => 'p1'),
      setCurrentProject: vi.fn(),
      loadCurrentProject: vi.fn(),
      clearCurrentProject: vi.fn(),
      refreshCurrentProject: vi.fn(),
    });
    vi.clearAllMocks();
    backendMock.getProjectStats.mockReset();
    backendMock.getProjectDetailedStats.mockReset();
  });

  const mountComponent = () => mount(StatsView);

  it('renders the component and loads initial data', async () => {
    const getStatsSpy = backendMock.getProjectStats.mockResolvedValue({
      totalFiles: 100,
      totalChunks: 1000,
      totalSymbols: 5000,
      databaseSize: 1234567,
      isIndexing: false,
      indexingProgress: 0,
    });
    const getDetailedSpy = backendMock.getProjectDetailedStats.mockResolvedValue(sampleDetailed);

    const wrapper = mountComponent();
    await flushPromises();

    expect(getStatsSpy).toHaveBeenCalledWith('p1');
    expect(getDetailedSpy).toHaveBeenCalledWith('p1');
    expect(wrapper.text()).toContain('Total Files');
    expect(wrapper.text()).toContain('Languages Distribution');
    expect(wrapper.text()).toContain('Most-Called Symbols');
    expect(wrapper.text()).toContain('Largest Files');
    expect(wrapper.text()).toContain('GetStats');
  });

  it('displays project stats correctly', async () => {
    backendMock.getProjectStats.mockResolvedValue({
      totalFiles: 123,
      totalChunks: 1234,
      totalSymbols: 5678,
      databaseSize: 1234567,
      isIndexing: false,
      indexingProgress: 0,
    });
    backendMock.getProjectDetailedStats.mockResolvedValue(sampleDetailed);

    const wrapper = mountComponent();
    await flushPromises();

    expect(wrapper.text()).toContain('123');
    expect(wrapper.text()).toContain('1,234');
    expect(wrapper.text()).toContain('5,678');
    expect(wrapper.text()).toContain('1.18 MB');
    expect(wrapper.text()).toContain('80%'); // 272 / 340 resolved refs
  });

  it('shows a loading indicator while fetching', async () => {
    backendMock.getProjectStats.mockReturnValue(new Promise(() => {}));
    backendMock.getProjectDetailedStats.mockReturnValue(new Promise(() => {}));

    const wrapper = mountComponent();
    await flushPromises();

    expect(wrapper.text()).toContain('Loading statistics...');
  });
});
