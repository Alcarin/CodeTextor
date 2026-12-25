import { describe, it, expect, vi, beforeEach } from 'vitest';
import { mount, flushPromises } from '@vue/test-utils';
import { ref } from 'vue';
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

  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(useNavigation).mockReturnValue({
      currentView: ref('projects'),
      navigateTo: navigateToMock,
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

  it('opens create form when button is clicked', async () => {
    const wrapper = mount(ProjectsView);
    await flushPromises();

    await wrapper.find('button.btn-primary').trigger('click');
    expect(wrapper.findComponent({ name: 'ProjectFormModal' }).exists()).toBe(true);
  });

  it('handles project save from modal', async () => {
    const savedProject = createMockProject('new-p', 'New Project', '/new/path');
    vi.mocked(backend.setSelectedProject).mockResolvedValue(undefined);

    const wrapper = mount(ProjectsView);
    await flushPromises();

    // Open modal
    await wrapper.find('button.btn-primary').trigger('click');
    const modal = wrapper.findComponent({ name: 'ProjectFormModal' });
    
    // Simulate save event with a valid project
    await modal.vm.$emit('save', savedProject);
    await flushPromises();

    expect(backend.listProjects).toHaveBeenCalled();
  });
});
