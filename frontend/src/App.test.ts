import { describe, it, expect, vi, beforeEach } from 'vitest';
import { mount, flushPromises } from '@vue/test-utils';
import { ref, computed } from 'vue';
import App from './App.vue';
import { useCurrentProject } from './composables/useCurrentProject';
import { useNavigation } from './composables/useNavigation';

// Mock composables
vi.mock('./composables/useCurrentProject');
vi.mock('./composables/useNavigation');

// Mock backend
vi.mock('./api/backend', () => ({
  backend: {
    getAppVersion: vi.fn().mockResolvedValue('v0.1.0'),
    getAllProjectsStats: vi.fn().mockResolvedValue({
      totalFiles: 0,
      totalChunks: 0,
      totalSymbols: 0,
      isIndexing: false
    }),
    getMCPStatus: vi.fn().mockResolvedValue({
      isRunning: false,
      uptime: 0,
      activeConnections: 0,
      totalRequests: 0,
      averageResponseTime: 0
    }),
    getMCPTools: vi.fn().mockResolvedValue([]),
    listEmbeddingModels: vi.fn().mockResolvedValue([]),
    getEmbeddingCapabilities: vi.fn().mockResolvedValue({
      canDownload: true,
      canCompute: true,
      requiresOnnx: false,
      availableProviders: []
    })
  }
}));

// Mock child components to avoid rendering them
const ProjectSelector = {
  template: '<div data-testid="project-selector-mock"></div>'
};
const ProjectsView = { template: '<div data-testid="projects-view-mock"></div>' };
const IndexingView = { template: '<div data-testid="indexing-view-mock"></div>' };

describe('App.vue', () => {
  const currentProjectRef = ref<any>(null);
  const currentViewRef = ref<any>('projects');
  const navigateToMock = vi.fn((view) => { currentViewRef.value = view; });
  const openSettingsMock = vi.fn(() => { currentViewRef.value = 'settings'; });
  const openProjectFormMock = vi.fn(() => { currentViewRef.value = 'project-form'; });

  beforeEach(() => {
    currentProjectRef.value = null;
    currentViewRef.value = 'projects';
    vi.mocked(useCurrentProject).mockReturnValue({
      currentProject: currentProjectRef,
      loading: ref(false),
      hasCurrentProject: computed(() => false),
      currentProjectId: computed(() => null),
      loadCurrentProject: vi.fn(),
      setCurrentProject: vi.fn(),
      clearCurrentProject: vi.fn(),
      refreshCurrentProject: vi.fn(),
    });
    vi.mocked(useNavigation).mockReturnValue({
      currentView: currentViewRef,
      previousView: ref('projects'),
      settingsSection: ref('llamacpp'),
      projectFormTarget: ref(null),
      projectFormReturnView: ref('projects'),
      targetFilePath: computed(() => null),
      navigateTo: navigateToMock,
      openSettings: openSettingsMock,
      openProjectForm: openProjectFormMock,
      openFileInOutline: vi.fn(),
      openFileInChunks: vi.fn(),
      consumeNavigationTarget: vi.fn().mockReturnValue(null),
      consumeTargetFilePath: vi.fn().mockReturnValue(null),
      goBack: vi.fn(),
    });
    navigateToMock.mockClear();
    openSettingsMock.mockClear();
    openProjectFormMock.mockClear();
  });

  const mountComponent = () => mount(App, {
    global: {
      stubs: {
        ProjectSelector,
        ProjectsView,
        IndexingView,
        // Stub other views as well to keep tests clean
        SearchView: { template: '<div>Search</div>' },
        OutlineView: { template: '<div>Outline</div>' },
        StatsView: { template: '<div>Stats</div>' },
        MCPView: { template: '<div>MCP</div>' },
        SettingsView: { template: '<div data-testid="settings-view-mock">Settings</div>' },
        ProjectFormView: { template: '<div data-testid="project-form-view-mock">Project Form</div>' },
      }
    }
  });

  it('renders the main layout with titlebar, sidebar, and footer', () => {
    const wrapper = mountComponent();
    expect(wrapper.find('.app-nav').exists()).toBe(true);
    expect(wrapper.find('.app-sidebar').exists()).toBe(true);
    expect(wrapper.find('.app-main').exists()).toBe(true);
    expect(wrapper.find('.app-main').classes()).toContain('mr-2');
    expect(wrapper.find('.app-footer').exists()).toBe(true);
    expect(wrapper.text()).toContain('CodeTextor');
  });

  it('renders ProjectsView by default', () => {
    const wrapper = mountComponent();
    expect(wrapper.find('[data-testid="projects-view-mock"]').exists()).toBe(true);
  });

  it('separates global items from project-scoped items when no project is selected', async () => {
    const wrapper = mountComponent();
    await flushPromises();

    const sidebarButtons = wrapper.findAll('.app-sidebar button').map((b) => b.text());
    expect(sidebarButtons).toContain('Projects');
    expect(sidebarButtons).toContain('Settings');
    expect(sidebarButtons).not.toContain('MCP Connect');
    expect(sidebarButtons).not.toContain('Search');
    expect(sidebarButtons).not.toContain('Indexing');
    expect(sidebarButtons).not.toContain('Project Settings');
    expect(wrapper.find('.app-sidebar').text()).toContain('Select a project');
  });

  it('shows project-scoped navigation including MCP Connect when a project is selected', async () => {
    currentProjectRef.value = { id: 'p1', name: 'Test Project' };
    const wrapper = mountComponent();
    await flushPromises();

    const searchButton = wrapper.findAll('.app-sidebar button').find(b => b.text().includes('Search'));
    expect(searchButton).toBeDefined();
    expect(searchButton!.attributes('disabled')).toBeUndefined();

    const indexingButton = wrapper.findAll('.app-sidebar button').find(b => b.text().includes('Indexing'));
    expect(indexingButton).toBeDefined();
    expect(indexingButton!.attributes('disabled')).toBeUndefined();

    const mcpButton = wrapper.findAll('.app-sidebar button').find(b => b.text().includes('MCP Connect'));
    expect(mcpButton).toBeDefined();

    const projectSettingsButton = wrapper.findAll('.app-sidebar button').find(b => b.text().includes('Project Settings'));
    expect(projectSettingsButton).toBeDefined();
    await projectSettingsButton!.trigger('click');
    expect(openProjectFormMock).toHaveBeenCalledWith(currentProjectRef.value);
  });

  it('opens global MCP settings when footer MCP status is clicked', async () => {
    const wrapper = mountComponent();
    await flushPromises();

    const footerMcpBtn = wrapper.findAll('.app-footer button').find(b => b.text().includes('MCP'));
    expect(footerMcpBtn).toBeDefined();
    await footerMcpBtn!.trigger('click');

    expect(openSettingsMock).toHaveBeenCalledWith('mcp');
  });

  it('navigates to a different view on button click', async () => {
    currentProjectRef.value = { id: 'p1', name: 'Test Project' };
    const wrapper = mountComponent();
    await flushPromises();

    currentViewRef.value = 'indexing';
    await flushPromises();

    expect(wrapper.find('[data-testid="indexing-view-mock"]').exists()).toBe(true);
  });

  it('renders custom window controls and allows navigating to settings without a project', async () => {
    const wrapper = mountComponent();
    await flushPromises();

    expect(wrapper.find('button[aria-label="Minimize window"]').exists()).toBe(true);
    expect(wrapper.find('button[aria-label="Close window"]').exists()).toBe(true);

    await wrapper.get('button[aria-label="Application settings"]').trigger('click');
    await flushPromises();

    expect(navigateToMock).toHaveBeenCalledWith('settings');
    expect(wrapper.find('[data-testid="settings-view-mock"]').exists()).toBe(true);
  });

  it('toggles desktop sidebar collapsed state and persists preference', async () => {
    window.localStorage.clear();
    const wrapper = mountComponent();
    await flushPromises();

    const sidebar = wrapper.get('aside[aria-label="Primary navigation"]');
    expect(sidebar.classes()).toContain('w-56');

    await wrapper.get('button[aria-label="Collapse sidebar"]').trigger('click');
    await flushPromises();

    expect(sidebar.classes()).toContain('w-12');
    expect(window.localStorage.getItem('codetextor:sidebar-collapsed')).toBe('true');

    await wrapper.get('button[aria-label="Expand sidebar"]').trigger('click');
    await flushPromises();

    expect(sidebar.classes()).toContain('w-56');
    expect(window.localStorage.getItem('codetextor:sidebar-collapsed')).toBe('false');
  });
});
