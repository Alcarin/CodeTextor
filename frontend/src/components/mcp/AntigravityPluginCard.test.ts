import { flushPromises, mount } from '@vue/test-utils';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { backend } from '../../api/backend';
import AntigravityPluginCard from './AntigravityPluginCard.vue';

vi.mock('../../api/backend', () => ({
  backend: {
    installAntigravityPlugin: vi.fn(),
    getAntigravityPluginStatus: vi.fn(),
  },
}));

vi.mock('vue-sonner', () => ({
  toast: {
    success: vi.fn(),
    error: vi.fn(),
  },
}));

describe('AntigravityPluginCard.vue', () => {
  const backendMock = vi.mocked(backend);

  beforeEach(() => {
    vi.clearAllMocks();
    backendMock.getAntigravityPluginStatus.mockResolvedValue({
      installed: false,
      latestVersion: '1.0.0',
      updateAvailable: false,
      relativePath: '.agents/plugins/codetextor-my-project',
    });
  });

  it('shows .gitignore warning when MCP host is local', async () => {
    const wrapper = mount(AntigravityPluginCard, {
      props: {
        projectId: 'my-project',
        projectServerUrl: 'http://127.0.0.1:3031/mcp/my-project',
        host: '127.0.0.1',
        hasProject: true,
      },
    });
    await flushPromises();

    expect(wrapper.text()).toContain('Add this plugin folder to .gitignore');
    expect(wrapper.text()).toContain('.agents/plugins/codetextor-my-project/');
  });

  it('hides .gitignore warning when MCP host is non-local', async () => {
    const wrapper = mount(AntigravityPluginCard, {
      props: {
        projectId: 'my-project',
        projectServerUrl: 'https://mcp.example.com:8080/mcp/my-project',
        host: 'mcp.example.com',
        hasProject: true,
      },
    });
    await flushPromises();

    expect(wrapper.text()).not.toContain('Add this plugin folder to .gitignore');
  });

  it('shows update warning when an older plugin version is installed', async () => {
    backendMock.getAntigravityPluginStatus.mockResolvedValue({
      installed: true,
      installedVersion: '0.9.0',
      latestVersion: '1.0.0',
      updateAvailable: true,
      relativePath: '.agents/plugins/codetextor-my-project',
    });

    const wrapper = mount(AntigravityPluginCard, {
      props: {
        projectId: 'my-project',
        projectServerUrl: 'http://localhost:3031/mcp/my-project',
        host: 'localhost',
        hasProject: true,
      },
    });
    await flushPromises();

    expect(wrapper.text()).toContain('Plugin update available');
    expect(wrapper.text()).toContain('v0.9.0');
    expect(wrapper.text()).toContain('v1.0.0');
    expect(wrapper.text()).toContain('Update Plugin & Skill');
  });

  it('calls backend.installAntigravityPlugin and shows success feedback', async () => {
    backendMock.installAntigravityPlugin.mockResolvedValue({
      pluginName: 'codetextor-my-project',
      pluginDir: '/repo/.agents/plugins/codetextor-my-project',
      relativePath: '.agents/plugins/codetextor-my-project',
      serverUrl: 'http://localhost:3031/mcp/my-project',
      isLocal: true,
      templateVersion: '1.0.0',
      files: [
        '.agents/plugins/codetextor-my-project/plugin.json',
        '.agents/plugins/codetextor-my-project/mcp_config.json',
        '.agents/plugins/codetextor-my-project/.codetextor-meta.json',
        '.agents/plugins/codetextor-my-project/rules/AGENTS.md',
        '.agents/plugins/codetextor-my-project/skills/codetextor/SKILL.md',
      ],
    });

    const wrapper = mount(AntigravityPluginCard, {
      props: {
        projectId: 'my-project',
        projectServerUrl: 'http://localhost:3031/mcp/my-project',
        host: 'localhost',
        hasProject: true,
      },
    });
    await flushPromises();

    const installBtn = wrapper.findAll('button').find((b) => b.text().includes('Create Plugin & Skill'));
    expect(installBtn).toBeDefined();
    await installBtn!.trigger('click');
    await flushPromises();

    expect(backendMock.installAntigravityPlugin).toHaveBeenCalledWith('my-project');
    expect(wrapper.text()).toContain('Plugin installed in project root');
    expect(wrapper.text()).toContain('5 files');
    expect(wrapper.text()).toContain('Reinstall');
  });

  it('disables the install button when no project is selected', () => {
    const wrapper = mount(AntigravityPluginCard, {
      props: {
        projectId: '<project-id>',
        projectServerUrl: 'http://localhost:3031/mcp/<project-id>',
        host: 'localhost',
        hasProject: false,
      },
    });

    const installBtn = wrapper.findAll('button').find((b) => b.text().includes('Create Plugin & Skill'));
    expect(installBtn?.attributes('disabled')).toBeDefined();
  });
});
