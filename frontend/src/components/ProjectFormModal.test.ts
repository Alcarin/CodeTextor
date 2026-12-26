import { flushPromises, mount } from '@vue/test-utils';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { backend } from '../api/backend';
import ProjectFormModal from './ProjectFormModal.vue';

vi.mock('../api/backend', () => ({
  backend: {
    listEmbeddingModels: vi.fn(),
    getEmbeddingCapabilities: vi.fn(),
    createProject: vi.fn(),
    updateProject: vi.fn(),
    updateProjectConfig: vi.fn(),
    selectDirectory: vi.fn(),
  },
}));

describe('ProjectFormModal.vue', () => {
  const mockEmbeddingModels = [
    { id: 'm1', displayName: 'Model 1', backend: 'onnx', dimension: 384 },
    { id: 'm2', displayName: 'Model 2', backend: 'openai', dimension: 1536 },
  ];

  const mountModal = (project: any = null) =>
    mount(ProjectFormModal, {
      props: { project },
      global: {
        stubs: {
          Teleport: { template: '<div><slot /></div>' },
        },
      },
    });

  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(backend.listEmbeddingModels).mockResolvedValue(mockEmbeddingModels as any);
    vi.mocked(backend.getEmbeddingCapabilities).mockResolvedValue({
      onnxRuntimeAvailable: true,
      llamaCppRuntimeAvailable: true,
      activeExecutionProvider: 'cpu',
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
      convertValues: () => {},
    },
    convertValues: () => {},
  });

  it('renders in create mode by default', async () => {
    const wrapper = mountModal(null);
    await flushPromises();

    expect(wrapper.text()).toContain('Create New Project');
    expect(wrapper.text()).toContain('Create Project');
    wrapper.unmount();
  });

  it('renders in edit mode when project is provided', async () => {
    const wrapper = mountModal(createMockProject());
    await flushPromises();

    expect(wrapper.text()).toContain('Project Settings');
    expect(wrapper.text()).toContain('Save Changes');
    const nameInput = wrapper.get('input#project-name').element as HTMLInputElement;
    expect(nameInput.value).toBe('Test Project');
    wrapper.unmount();
  });

  it('shows all three config sections', async () => {
    const wrapper = mountModal(createMockProject());
    await flushPromises();

    const sectionHeaders = wrapper.findAll('h4').map((h) => h.text());
    expect(sectionHeaders).toContain('General Information');
    expect(sectionHeaders).toContain('Indexing Configuration');
    expect(sectionHeaders).toContain('Indexing Scope');
    wrapper.unmount();
  });

  it('displays scope include folders and exclude patterns', async () => {
    const project = {
      ...createMockProject(),
      config: {
        ...createMockProject().config,
        includePaths: ['src', 'lib'] as string[],
        excludePatterns: ['node_modules', '*.log'] as string[],
      },
    };

    const wrapper = mountModal(project);
    await flushPromises();

    expect(wrapper.findAll('.path-item').length).toBe(4);
    expect(wrapper.text()).toContain('src');
    expect(wrapper.text()).toContain('node_modules');
    wrapper.unmount();
  });

  it('populates embedding model select in edit mode', async () => {
    const wrapper = mountModal(createMockProject());
    await flushPromises();

    const options = wrapper.get('select#embedding-model').findAll('option');
    expect(options).toHaveLength(2);
    expect(options[0].text()).toContain('Model 1');
    expect(options[1].text()).toContain('Model 2');
    wrapper.unmount();
  });

  it('emits cancel when cancel button is clicked', async () => {
    const wrapper = mountModal(null);
    await flushPromises();

    const cancelBtn = wrapper.findAll('button').find((b) => b.text().trim() === 'Cancel');
    expect(cancelBtn).toBeTruthy();
    await cancelBtn!.trigger('click');
    expect(wrapper.emitted('cancel')).toBeTruthy();
    wrapper.unmount();
  });

  it('emits cancel when close button is clicked', async () => {
    const wrapper = mountModal(null);
    await flushPromises();

    await wrapper.get('button[aria-label="Close dialog"]').trigger('click');
    expect(wrapper.emitted('cancel')).toBeTruthy();
    wrapper.unmount();
  });
});
