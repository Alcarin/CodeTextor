import { describe, it, expect, vi, beforeEach } from 'vitest';
import { mount, flushPromises } from '@vue/test-utils';
import { computed, ref } from 'vue';
import ProjectsView from './ProjectsView.vue';
import { backend } from '../api/backend';
import { useNavigation } from '../composables/useNavigation';

vi.mock('../composables/useNavigation');
vi.mock('../api/backend', () => ({
  backend: {
    listProjects: vi.fn(),
    deleteProject: vi.fn(),
    getSelectedProject: vi.fn(),
    setSelectedProject: vi.fn(),
    getMCPTools: vi.fn().mockResolvedValue([]),
    listEmbeddingModels: vi.fn().mockResolvedValue([]),
    getEmbeddingCapabilities: vi.fn().mockResolvedValue({
      onnxRuntimeAvailable: true,
      llamaCppRuntimeAvailable: true,
      activeExecutionProvider: 'cpu'
    }),
  },
}));

// Helper to create mock objects easily
const createMockProject = (id: string, name: string, path: string) => ({
  id,
  name,
  description: '',
  createdAt: Date.now() / 1000,
  updatedAt: Date.now() / 1000,
  isIndexing: false,
  expectedFiles: 0,
  processedFiles: 0,
  config: {
    rootPath: path,
    includePaths: [],
    excludePatterns: [],
    fileExtensions: [],
    chunkSizeMin: 100,
    chunkSizeMax: 500,
    embeddingModel: 'default',
    embeddingBackend: 'onnx',
    maxResponseBytes: 1000000,
    continuousIndexing: false,
    useGitIgnore: false,
    autoExcludeHidden: false,
    convertValues: () => {},
  },
  convertValues: () => {},
});

describe('ProjectsView.vue', () => {
  const navigateToMock = vi.fn();
  const openProjectFormMock = vi.fn();

  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(useNavigation).mockReturnValue({
      currentView: ref('projects'),
      previousView: ref('projects'),
      settingsSection: ref('llamacpp'),
      projectFormTarget: ref(null),
      projectFormReturnView: ref('projects'),
      targetFilePath: computed(() => null),
      navigateTo: navigateToMock,
      openSettings: vi.fn(),
      openProjectForm: openProjectFormMock,
      openFileInOutline: vi.fn(),
      openFileInChunks: vi.fn(),
      consumeNavigationTarget: vi.fn().mockReturnValue(null),
      consumeTargetFilePath: vi.fn().mockReturnValue(null),
      goBack: vi.fn(),
    });
    vi.mocked(backend.listProjects).mockResolvedValue([]);
    vi.mocked(backend.getSelectedProject).mockResolvedValue(null);
  });

  it('renders empty state when no projects exist', async () => {
    const wrapper = mount(ProjectsView);
    await flushPromises();

    expect(wrapper.text()).toContain('No Projects Yet');
    expect(wrapper.text()).toContain('Create Your First Project');
  });

  it('renders projects in grid view by default', async () => {
    const projects = [
      createMockProject('p1', 'Project 1', '/path1'),
      createMockProject('p2', 'Project 2', '/path2'),
    ];
    vi.mocked(backend.listProjects).mockResolvedValue(projects);

    const wrapper = mount(ProjectsView);
    await flushPromises();

    expect(wrapper.findAll('.project-card')).toHaveLength(2);
    expect(wrapper.text()).toContain('Project 1');
    expect(wrapper.text()).toContain('Project 2');
  });

  it('switches to table view when toggle is clicked', async () => {
    const projects = [
      createMockProject('p1', 'Project 1', '/path1'),
    ];
    vi.mocked(backend.listProjects).mockResolvedValue(projects);

    const wrapper = mount(ProjectsView);
    await flushPromises();

    // Table view button is the second toggle-btn (not .active)
    const toggleBtns = wrapper.findAll('.toggle-btn');
    const tableBtn = toggleBtns[1]; // second button = table view
    await tableBtn.trigger('click');

    expect(wrapper.find('table').exists()).toBe(true);
  });

  it('opens dedicated project form view when create button is clicked', async () => {
    vi.mocked(backend.listProjects).mockResolvedValue([
      createMockProject('p1', 'Project 1', '/path1'),
    ]);
    const wrapper = mount(ProjectsView);
    await flushPromises();

    await wrapper.get('[data-testid="create-project-btn"]').trigger('click');
    expect(openProjectFormMock).toHaveBeenCalledWith(null, 'projects');
  });

  it('hides duplicate toolbar CTA and view toggle when no projects exist', async () => {
    const wrapper = mount(ProjectsView);
    await flushPromises();

    expect(wrapper.find('[data-testid="create-project-btn"]').exists()).toBe(false);
    expect(wrapper.findAll('.toggle-btn')).toHaveLength(0);
    expect(wrapper.text()).toContain('Create Your First Project');
  });
});
