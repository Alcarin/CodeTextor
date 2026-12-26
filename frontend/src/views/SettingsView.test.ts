import { flushPromises, mount } from '@vue/test-utils';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { computed, ref } from 'vue';
import { useNavigation, type SettingsSectionId } from '../composables/useNavigation';
import SettingsView from './SettingsView.vue';

vi.mock('../composables/useNavigation');

const stubComponent = (name: string, testId: string) => ({
  name,
  props: ['backendFilter'],
  template: `<div data-testid="${testId}" :data-filter="backendFilter">{{ name }}</div>`,
});

describe('SettingsView.vue', () => {
  const goBackMock = vi.fn();
  const settingsSectionRef = ref<SettingsSectionId>('llamacpp');

  beforeEach(() => {
    vi.clearAllMocks();
    settingsSectionRef.value = 'llamacpp';
    vi.mocked(useNavigation).mockReturnValue({
      currentView: ref('settings'),
      previousView: ref('projects'),
      settingsSection: settingsSectionRef,
      projectFormTarget: ref(null),
      projectFormReturnView: ref('projects'),
      targetFilePath: computed(() => null),
      navigateTo: vi.fn(),
      openSettings: vi.fn(),
      openProjectForm: vi.fn(),
      openFileInOutline: vi.fn(),
      openFileInChunks: vi.fn(),
      consumeNavigationTarget: vi.fn().mockReturnValue(null),
      consumeTargetFilePath: vi.fn().mockReturnValue(null),
      goBack: goBackMock,
    });
  });

  const mountView = () =>
    mount(SettingsView, {
      global: {
        stubs: {
          LlamaCppRuntimeSettingsCard: stubComponent('LlamaCppRuntimeSettingsCard', 'llama-card'),
          OnnxRuntimeSettingsCard: stubComponent('OnnxRuntimeSettingsCard', 'onnx-card'),
          McpServerStatusCard: stubComponent('McpServerStatusCard', 'mcp-status-card'),
          McpServerSettingsCard: stubComponent('McpServerSettingsCard', 'mcp-card'),
          McpAvailableToolsCard: stubComponent('McpAvailableToolsCard', 'mcp-tools-card'),
          EmbeddingModelsSettings: stubComponent('EmbeddingModelsSettings', 'models-card'),
        },
      },
    });

  it('renders llama.cpp runtime with llama.cpp models by default', async () => {
    const wrapper = mountView();
    await flushPromises();

    expect(wrapper.text()).toContain('Application Settings');
    expect(wrapper.find('[data-testid="llama-card"]').exists()).toBe(true);
    expect(wrapper.get('[data-testid="models-card"]').attributes('data-filter')).toBe('llamacpp');
    expect(wrapper.find('[data-testid="onnx-card"]').exists()).toBe(false);
    expect(wrapper.find('[data-testid="mcp-card"]').exists()).toBe(false);
  });

  it('switches between ONNX (with ONNX models) and MCP Server pages', async () => {
    const wrapper = mountView();
    await flushPromises();

    const onnxButton = wrapper.findAll('aside button').find((b) => b.text().includes('ONNX Runtime'));
    expect(onnxButton).toBeDefined();
    await onnxButton!.trigger('click');
    expect(wrapper.find('[data-testid="onnx-card"]').exists()).toBe(true);
    expect(wrapper.get('[data-testid="models-card"]').attributes('data-filter')).toBe('onnx');
    expect(wrapper.find('[data-testid="llama-card"]').exists()).toBe(false);

    const mcpButton = wrapper.findAll('aside button').find((b) => b.text().includes('MCP Server'));
    expect(mcpButton).toBeDefined();
    await mcpButton!.trigger('click');
    expect(wrapper.find('[data-testid="mcp-status-card"]').exists()).toBe(true);
    expect(wrapper.find('[data-testid="mcp-card"]').exists()).toBe(true);
    expect(wrapper.find('[data-testid="mcp-tools-card"]').exists()).toBe(true);
  });

  it('calls goBack when Back button is clicked', async () => {
    const wrapper = mountView();
    await wrapper.get('button[aria-label="Go back"]').trigger('click');
    expect(goBackMock).toHaveBeenCalledTimes(1);
  });
});
