import { flushPromises, mount } from '@vue/test-utils';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { computed, ref } from 'vue';
import { backend } from '../api/backend';
import { useCurrentProject } from '../composables/useCurrentProject';
import { useNavigation } from '../composables/useNavigation';
import ProjectFormView from './ProjectFormView.vue';

vi.mock('../composables/useNavigation');
vi.mock('../composables/useCurrentProject');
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

describe('ProjectFormView.vue', () => {
  const mockEmbeddingModels = [
    { id: 'm1', displayName: 'Model 1', backend: 'onnx', dimension: 384, codeQuality: 'Good' },
    { id: 'm2', displayName: 'llama.cpp - Model 2', backend: 'llamacpp', dimension: 768, codeQuality: 'Excellent' },
  ];

  const navigateToMock = vi.fn();
  const projectFormTargetRef = ref<any>(null);
  const projectFormReturnViewRef = ref<any>('projects');
  const setCurrentProjectMock = vi.fn();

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
      excludePatterns: [] as string[],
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

  beforeEach(() => {
    vi.clearAllMocks();
    projectFormTargetRef.value = null;
    projectFormReturnViewRef.value = 'projects';

    vi.mocked(useNavigation).mockReturnValue({
      currentView: ref('project-form'),
      previousView: ref('projects'),
      settingsSection: ref('llamacpp'),
      projectFormTarget: projectFormTargetRef,
      projectFormReturnView: projectFormReturnViewRef,
      targetFilePath: computed(() => null),
      navigateTo: navigateToMock,
      openSettings: vi.fn(),
      openProjectForm: vi.fn(),
      openFileInOutline: vi.fn(),
      openFileInChunks: vi.fn(),
      consumeNavigationTarget: vi.fn().mockReturnValue(null),
      consumeTargetFilePath: vi.fn().mockReturnValue(null),
      goBack: vi.fn(),
    });
    vi.mocked(useCurrentProject).mockReturnValue({
      currentProject: ref(null),
      loading: ref(false),
      hasCurrentProject: computed(() => false),
      currentProjectId: computed(() => null),
      loadCurrentProject: vi.fn(),
      setCurrentProject: setCurrentProjectMock,
      clearCurrentProject: vi.fn(),
      refreshCurrentProject: vi.fn(),
    });
    vi.mocked(backend.listEmbeddingModels).mockResolvedValue(mockEmbeddingModels as any);
    vi.mocked(backend.getEmbeddingCapabilities).mockResolvedValue({
      onnxRuntimeAvailable: true,
      llamaCppRuntimeAvailable: true,
      activeExecutionProvider: 'cpu',
    });
  });

  it('renders in create mode when projectFormTarget is null', async () => {
    const wrapper = mount(ProjectFormView);
    await flushPromises();

    expect(wrapper.text()).toContain('Create New Project');
    expect(wrapper.text()).toContain('Create Project');
  });

  it('renders in edit mode when projectFormTarget is set', async () => {
    projectFormTargetRef.value = createMockProject();
    const wrapper = mount(ProjectFormView);
    await flushPromises();

    expect(wrapper.text()).toContain('Project Settings');
    expect(wrapper.text()).toContain('Save Changes');
    const nameInput = wrapper.get('input#project-name').element as HTMLInputElement;
    expect(nameInput.value).toBe('Test Project');
  });

  it('shows all three configuration sections and populates embedding models', async () => {
    projectFormTargetRef.value = createMockProject();
    const wrapper = mount(ProjectFormView);
    await flushPromises();

    const sectionHeaders = wrapper.findAll('h4').map((h) => h.text());
    expect(sectionHeaders).toContain('General Information');
    expect(sectionHeaders).toContain('Indexing Configuration');
    expect(sectionHeaders).toContain('Indexing Scope');

    const trigger = wrapper.get('#embedding-model');
    expect(trigger.text()).toContain('ONNX');
    expect(trigger.text()).toContain('Model 1');
    expect(trigger.text()).toContain('Good');
    expect(trigger.text()).toContain('384d');
    expect(wrapper.text()).toContain('(project root)');
  });

  it('groups embedding models by backend (llama.cpp vs ONNX) inside the dropdown', async () => {
    projectFormTargetRef.value = createMockProject();
    const wrapper = mount(ProjectFormView, { attachTo: document.body });
    await flushPromises();

    await wrapper.get('#embedding-model').trigger('keydown', { key: 'ArrowDown' });
    await flushPromises();

    const bodyText = document.body.textContent || '';
    expect(bodyText).toContain('llama.cpp');
    expect(bodyText).toContain('GGUF Runtime');
    expect(bodyText).toContain('ONNX Runtime');
    expect(bodyText).toContain('Local ONNX');
    expect(bodyText).toContain('Model 2');
    expect(bodyText).toContain('Excellent');

    wrapper.unmount();
  });

  it('returns to the previous view when Cancel is clicked', async () => {
    projectFormReturnViewRef.value = 'indexing';
    const wrapper = mount(ProjectFormView);
    await flushPromises();

    const cancelBtn = wrapper.findAll('button').find((b) => b.text().trim() === 'Cancel');
    expect(cancelBtn).toBeDefined();
    await cancelBtn!.trigger('click');

    expect(navigateToMock).toHaveBeenCalledWith('indexing');
    expect(projectFormTargetRef.value).toBeNull();
  });

  it('filters, toggles layout, adds comma-separated excludes, and removes the filtered item accurately', async () => {
    const project = createMockProject();
    project.config.excludePatterns = [
      '**/node_modules',
      '**/.git',
      'dist/**',
      'build/**',
      '*.log',
      'coverage/**',
    ];
    projectFormTargetRef.value = project;
    const wrapper = mount(ProjectFormView);
    await flushPromises();

    // Filter appears when there are more than 5 exclude patterns
    const filterInput = wrapper.get('input[aria-label="Filter exclude patterns"]');
    await filterInput.setValue('dist');
    expect(wrapper.text()).toContain('1 / 6');

    // Remove the filtered item ('dist/**' at original index 2)
    await wrapper.get('button[aria-label="Remove exclude pattern"]').trigger('click');
    await filterInput.setValue('');
    expect(wrapper.text()).not.toContain('dist/**');
    expect(wrapper.text()).toContain('build/**');

    // Toggle layout to list and back to tags
    const listToggle = wrapper.get('button[aria-label="Show patterns as list"]');
    await listToggle.trigger('click');
    expect(listToggle.attributes('aria-pressed')).toBe('true');

    // Add comma-separated exclude patterns
    const addInput = wrapper.get('input#exclude-pattern-input');
    await addInput.setValue('*.tmp, .env.*');
    await addInput.trigger('keydown.enter');
    expect(wrapper.text()).toContain('*.tmp');
    expect(wrapper.text()).toContain('.env.*');
  });
});
