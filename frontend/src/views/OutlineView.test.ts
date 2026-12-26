import { describe, it, expect, vi, beforeEach } from 'vitest';
import { mount, flushPromises } from '@vue/test-utils';
import { ref, computed } from 'vue';
import OutlineView from './OutlineView.vue';
import { backend } from '../api/backend';
import { useCurrentProject } from '../composables/useCurrentProject';
import { useNavigation } from '../composables/useNavigation';

vi.mock('../composables/useCurrentProject');

const OutlineTreeNode = {
  name: 'OutlineTreeNode',
  props: ['node'],
  template: '<div class="mock-outline-node">{{ node.name }}</div>'
};

describe('OutlineView.vue', () => {
  const currentProjectRef = ref<any>(null);

  beforeEach(() => {
    vi.clearAllMocks();
    currentProjectRef.value = { id: 'p1', name: 'Test Project', path: '/root' };
    vi.mocked(useCurrentProject).mockReturnValue({
      currentProject: currentProjectRef,
      loading: ref(false),
      hasCurrentProject: computed(() => false),
      currentProjectId: computed(() => null),
      setCurrentProject: vi.fn(),
      loadCurrentProject: vi.fn(),
      clearCurrentProject: vi.fn(),
      refreshCurrentProject: vi.fn(),
    });
    vi.spyOn(backend, 'getFilePreviews').mockResolvedValue([
      { absolutePath: '/root/main.ts', relativePath: 'main.ts', extension: '.ts', size: '1 KB', hidden: false, lastModified: Date.now() / 1000, isDir: false },
    ]);
    vi.spyOn(backend, 'getAppVersion').mockResolvedValue('v0.1.0');
  });

  const mountComponent = () => mount(OutlineView, {
    global: {
      stubs: {
        OutlineTreeNode,
      }
    }
  });

  it('renders the directory tree once previews load', async () => {
    const wrapper = mountComponent();
    await flushPromises();
    expect(wrapper.text()).toContain('main.ts');
  });

  it('fetches and displays outline when a file is expanded', async () => {
    const getOutlineSpy = vi.spyOn(backend, 'getFileOutline').mockResolvedValue([
      { id: 'n1', name: 'Node 1', kind: 'class', filePath: 'main.ts', startLine: 1, endLine: 10, children: [], convertValues: () => {} } as any,
      { id: 'n2', name: 'Node 2', kind: 'function', filePath: 'main.ts', startLine: 12, endLine: 20, children: [], convertValues: () => {} } as any,
    ]);

    const wrapper = mountComponent();
    await flushPromises();
    await wrapper.find('[data-testid="file-tree-toggle"]').trigger('click');
    await flushPromises();

    expect(getOutlineSpy).toHaveBeenCalledWith('p1', 'main.ts', 2);
    const nodes = wrapper.findAll('.mock-outline-node');
    expect(nodes.length).toBe(2);
    expect(nodes[0].text()).toBe('Node 1');
    expect(nodes[1].text()).toBe('Node 2');
  });

  it('shows a loading indicator while fetching', async () => {
    vi.spyOn(backend, 'getFileOutline').mockReturnValue(new Promise(() => {})); // Promise that never resolves

    const wrapper = mountComponent();
    await flushPromises();
    await wrapper.find('[data-testid="file-tree-toggle"]').trigger('click');

    expect(wrapper.text()).toContain('Loading...');
  });

  it('shows an error message on fetch failure', async () => {
    vi.spyOn(backend, 'getFileOutline').mockRejectedValue(new Error('File not found'));

    const wrapper = mountComponent();
    await flushPromises();
    await wrapper.find('[data-testid="file-tree-toggle"]').trigger('click');
    await flushPromises();

    expect(wrapper.text()).toContain('File not found');
  });

  it('expands and fetches outline automatically when a target file is requested via navigation', async () => {
    vi.spyOn(backend, 'getFilePreviews').mockResolvedValue([
      {
        absolutePath: '/root/src/nested.ts',
        relativePath: 'src/nested.ts',
        extension: '.ts',
        size: '1 KB',
        hidden: false,
        lastModified: Date.now() / 1000,
        isDir: false,
      },
    ]);
    const getOutlineSpy = vi.spyOn(backend, 'getFileOutline').mockResolvedValue([
      {
        id: 'n1',
        name: 'NestedFn',
        kind: 'function',
        filePath: 'src/nested.ts',
        startLine: 1,
        endLine: 5,
        children: [],
        convertValues: () => {},
      } as any,
    ]);
    vi.spyOn(backend, 'readFileContent').mockResolvedValue('function NestedFn() {}');

    const { openFileInOutline, targetFilePath } = useNavigation();
    openFileInOutline('src/nested.ts');

    const wrapper = mountComponent();
    await flushPromises();

    expect(targetFilePath.value).toBeNull();
    expect(getOutlineSpy).toHaveBeenCalledWith('p1', 'src/nested.ts', 2);
    expect(wrapper.text()).toContain('NestedFn');
  });

  it('expands ancestor symbols when deep-linking to a nested symbol from Chunks', async () => {
    vi.spyOn(backend, 'getFilePreviews').mockResolvedValue([
      {
        absolutePath: '/root/src/service.ts',
        relativePath: 'src/service.ts',
        extension: '.ts',
        size: '2 KB',
        hidden: false,
        lastModified: Date.now() / 1000,
        isDir: false,
      },
    ]);
    vi.spyOn(backend, 'getFileOutline').mockResolvedValue([
      {
        id: 'class-1',
        name: 'MyService',
        kind: 'class',
        filePath: 'src/service.ts',
        startLine: 1,
        endLine: 40,
        children: [
          {
            id: 'method-2',
            name: 'runTask',
            kind: 'method',
            filePath: 'src/service.ts',
            startLine: 15,
            endLine: 25,
            children: [],
            convertValues: () => {},
          } as any,
        ],
        convertValues: () => {},
      } as any,
    ]);
    vi.spyOn(backend, 'readFileContent').mockResolvedValue('class MyService {}');

    const { openFileInOutline } = useNavigation();
    openFileInOutline('src/service.ts', { symbolName: 'MyService.runTask', line: 15 });

    const wrapper = mountComponent();
    await flushPromises();

    // Parent class should be expanded so the nested method is visible in the tree
    expect(wrapper.text()).toContain('MyService');
    expect(wrapper.text()).toContain('runTask');
  });
});
