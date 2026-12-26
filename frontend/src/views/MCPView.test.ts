import { flushPromises, mount } from '@vue/test-utils';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { computed, ref } from 'vue';
import { backend } from '../api/backend';
import { useCurrentProject } from '../composables/useCurrentProject';
import { useNavigation } from '../composables/useNavigation';
import MCPView from './MCPView.vue';

vi.mock('../composables/useCurrentProject');
vi.mock('../composables/useNavigation');
vi.mock('../api/backend', () => ({
  backend: {
    getMCPConfig: vi.fn(),
    getMCPStatus: vi.fn(),
  },
}));
vi.mock('@wailsio/runtime', () => ({
  Events: {
    On: vi.fn().mockReturnValue(() => {}),
  },
}));

describe('MCPView.vue', () => {
  const currentProjectRef = ref<any>(null);
  const openSettingsMock = vi.fn();
  const backendMock = vi.mocked(backend);

  beforeEach(() => {
    vi.clearAllMocks();
    currentProjectRef.value = { id: 'p1', name: 'Test Project', path: '/root' };
    vi.mocked(useCurrentProject).mockReturnValue({
      currentProject: currentProjectRef,
      loading: ref(false),
      hasCurrentProject: computed(() => currentProjectRef.value !== null),
      currentProjectId: computed(() => currentProjectRef.value?.id ?? null),
      setCurrentProject: vi.fn(),
      loadCurrentProject: vi.fn(),
      clearCurrentProject: vi.fn(),
      refreshCurrentProject: vi.fn(),
    });
    vi.mocked(useNavigation).mockReturnValue({
      currentView: ref('mcp'),
      previousView: ref('projects'),
      settingsSection: ref('llamacpp'),
      projectFormTarget: ref(null),
      projectFormReturnView: ref('projects'),
      targetFilePath: computed(() => null),
      navigateTo: vi.fn(),
      openSettings: openSettingsMock,
      openProjectForm: vi.fn(),
      openFileInOutline: vi.fn(),
      openFileInChunks: vi.fn(),
      consumeNavigationTarget: vi.fn().mockReturnValue(null),
      consumeTargetFilePath: vi.fn().mockReturnValue(null),
      goBack: vi.fn(),
    });
    backendMock.getMCPConfig.mockResolvedValue({
      host: 'localhost',
      port: 3000,
      protocol: 'http',
      autoStart: false,
      maxConnections: 10,
    });
  });

  it('shows warning banner and opens global MCP settings when server is stopped', async () => {
    backendMock.getMCPStatus.mockResolvedValue({
      isRunning: false,
      uptime: 0,
      activeConnections: 0,
      totalRequests: 0,
      averageResponseTime: 0,
    });

    const wrapper = mount(MCPView);
    await flushPromises();

    expect(wrapper.text()).toContain('MCP server is stopped');
    const settingsBtn = wrapper.findAll('button').find((b) => b.text().includes('Open MCP Settings'));
    expect(settingsBtn).toBeDefined();
    await settingsBtn!.trigger('click');

    expect(openSettingsMock).toHaveBeenCalledWith('mcp');
  });

  it('hides stopped warning banner when server is running and shows project endpoint', async () => {
    backendMock.getMCPStatus.mockResolvedValue({
      isRunning: true,
      uptime: 120,
      activeConnections: 1,
      totalRequests: 10,
      averageResponseTime: 25,
    });

    const wrapper = mount(MCPView);
    await flushPromises();

    expect(wrapper.text()).not.toContain('MCP server is stopped');
    expect(wrapper.text()).toContain('/mcp/p1');
  });
});
