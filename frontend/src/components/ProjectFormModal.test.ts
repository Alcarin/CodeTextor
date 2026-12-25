import { describe, it, expect, vi, beforeEach } from 'vitest';
import { mount, flushPromises } from '@vue/test-utils';
import ProjectFormModal from './ProjectFormModal.vue';
import { backend } from '../api/backend';

vi.mock('../api/backend', () => ({
  backend: {
    listEmbeddingModels: vi.fn(),
    getEmbeddingCapabilities: vi.fn(),
    createProject: vi.fn(),
    updateProject: vi.fn(),
    updateProjectConfig: vi.fn(),
    selectDirectory: vi.fn(),
  }
}));

describe('ProjectFormModal.vue', () => {
  const mockEmbeddingModels = [
    { id: 'm1', displayName: 'Model 1', backend: 'onnx', dimension: 384 },
    { id: 'm2', displayName: 'Model 2', backend: 'openai', dimension: 1536 }
  ];

  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(backend.listEmbeddingModels).mockResolvedValue(mockEmbeddingModels as any);
    vi.mocked(backend.getEmbeddingCapabilities).mockResolvedValue({
      onnxRuntimeAvailable: true,
      activeExecutionProvider: 'cpu'
    });
  });

  const createMockProject = (id = 'p1') => ({
    id,
    name: 'Test Project',
    description: 'Desc',
    createdAt: Date.now(),
    updatedAt: Date.now(),
    isIndexing: false,
    expectedFiles: 0,
    processedFiles: 0,
    config: {
      continuousIndexing: false,
      useGitIgnore: true,
      autoExcludeHidden: true,
      rootPath: '/test',
      includePaths: ['.'],
      excludePatterns: [],
      fileExtensions: [],
      chunkSizeMin: 500,
      chunkSizeMax: 2000,
      embeddingModel: 'm1',
      embeddingBackend: 'onnx',
      maxResponseBytes: 1024,
      convertValues: () => {}
    },
    convertValues: () => {}
  });

  it('renders in create mode by default', async () => {
    const wrapper = mount(ProjectFormModal, {
      props: { project: null }
    });
    await flushPromises();

    expect(wrapper.find('.modal-header h3').text()).toBe('Create New Project');
    expect(wrapper.find('button.btn-success').text()).toBe('Create Project');
  });

  it('renders in edit mode when project is provided', async () => {
    const project = createMockProject();
    const wrapper = mount(ProjectFormModal, {
      props: { project }
    });
    await flushPromises();

    expect(wrapper.find('.modal-header h3').text()).toBe('Project Settings');
    expect(wrapper.find('button.btn-success').text()).toBe('Save Changes');
    
    const nameInput = wrapper.find('input#project-name').element as HTMLInputElement;
    expect(nameInput.value).toBe('Test Project');
  });

  it('shows all three config sections', async () => {
    const project = createMockProject();
    const wrapper = mount(ProjectFormModal, {
      props: { project }
    });
    await flushPromises();

    const sectionHeaders = wrapper.findAll('.section-title h4').map(h => h.text());
    expect(sectionHeaders).toContain('General Information');
    expect(sectionHeaders).toContain('Indexing Configuration');
    expect(sectionHeaders).toContain('Indexing Scope');
  });

  it('displays scope include folders and exclude patterns', async () => {
    const project = {
      ...createMockProject(),
      config: {
        ...createMockProject().config,
        includePaths: ['src', 'lib'] as string[],
        excludePatterns: ['node_modules', '*.log'] as string[],
      }
    };

    const wrapper = mount(ProjectFormModal, {
      props: { project }
    });
    await flushPromises();

    const pathItems = wrapper.findAll('.path-item');
    expect(pathItems.length).toBeGreaterThanOrEqual(4);
    expect(wrapper.text()).toContain('src');
    expect(wrapper.text()).toContain('node_modules');
  });

  it('populates embedding model select in edit mode', async () => {
    const project = createMockProject();
    const wrapper = mount(ProjectFormModal, {
      props: { project }
    });
    await flushPromises();

    const select = wrapper.find('select#embedding-model');
    expect(select.exists()).toBe(true);
    
    const options = select.findAll('option');
    expect(options.length).toBe(2);
    expect(options[0].text()).toContain('Model 1');
    expect(options[1].text()).toContain('Model 2');
  });

  it('closes when cancel button is clicked', async () => {
    const wrapper = mount(ProjectFormModal, {
      props: { project: null }
    });
    await flushPromises();

    const cancelBtn = wrapper.find('.modal-footer button.btn-secondary');
    await cancelBtn.trigger('click');
    expect(wrapper.emitted('cancel')).toBeTruthy();
  });

  it('closes when overlay is clicked', async () => {
    const wrapper = mount(ProjectFormModal, {
      props: { project: null }
    });
    await flushPromises();

    await wrapper.find('.modal-overlay').trigger('click');
    expect(wrapper.emitted('cancel')).toBeTruthy();
  });
});
