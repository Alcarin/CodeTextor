import { flushPromises, mount } from '@vue/test-utils';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { computed, ref } from 'vue';
import { backend } from '../api/backend';
import { useCurrentProject } from '../composables/useCurrentProject';
import { useNavigation } from '../composables/useNavigation';
import ChunksView from './ChunksView.vue';

vi.mock('../composables/useCurrentProject');
vi.mock('@wailsio/runtime', () => ({
  Events: {
    On: vi.fn().mockReturnValue(() => {}),
    OnMultiple: vi.fn().mockReturnValue(() => {}),
    Once: vi.fn().mockReturnValue(() => {}),
    Off: vi.fn(),
  },
}));

describe('ChunksView.vue', () => {
  const currentProjectRef = ref<any>(null);

  beforeEach(() => {
    vi.clearAllMocks();
    currentProjectRef.value = { id: 'p1', name: 'Test Project', config: { rootPath: '/root' } };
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
    vi.spyOn(backend, 'getFilePreviews').mockResolvedValue([
      {
        absolutePath: '/root/src/app.ts',
        relativePath: 'src/app.ts',
        extension: '.ts',
        size: '1 KB',
        hidden: false,
        lastModified: Date.now() / 1000,
        isDir: false,
      },
    ]);
  });

  it('expands target file, selects first chunk, and displays real line numbers', async () => {
    const getChunksSpy = vi.spyOn(backend, 'getFileChunks').mockResolvedValue([
      {
        id: 'c1',
        symbolName: 'bootstrap',
        symbolKind: 'function',
        language: 'typescript',
        lineStart: 40,
        lineEnd: 41,
        tokenCount: 12,
        content: 'export function bootstrap() {\n  return true;\n}',
      } as any,
    ]);

    const { openFileInChunks, targetFilePath } = useNavigation();
    openFileInChunks('src/app.ts');

    const wrapper = mount(ChunksView);
    await flushPromises();

    expect(targetFilePath.value).toBeNull();
    expect(getChunksSpy).toHaveBeenCalledWith('p1', 'src/app.ts');
    expect(wrapper.text()).toContain('bootstrap');
    expect(wrapper.text()).toContain('40');
    expect(wrapper.text()).toContain('41');
    expect(wrapper.text()).toContain('42');

    // Cross-view link back to Outline preserves deep link target
    const openOutlineBtn = wrapper.find('[data-testid="open-in-outline-btn"]');
    expect(openOutlineBtn.exists()).toBe(true);
    await openOutlineBtn.trigger('click');
    expect(useNavigation().currentView.value).toBe('outline');
    expect(useNavigation().consumeNavigationTarget()).toEqual({
      filePath: 'src/app.ts',
      line: 40,
      symbolName: 'bootstrap',
    });

    // Quick file filter narrows tree
    const filterInput = wrapper.find('[data-testid="file-tree-filter"]');
    await filterInput.setValue('nonexistent');
    expect(wrapper.text()).toContain('No matching files');
    await filterInput.setValue('app');
    expect(wrapper.text()).toContain('app.ts');
  });
});
