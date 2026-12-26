import { flushPromises, mount } from '@vue/test-utils';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { backend } from '../../api/backend';
import ProjectMcpInstallCard from './ProjectMcpInstallCard.vue';

vi.mock('../../api/backend', () => ({
  backend: {
    installProjectMCPConfig: vi.fn(),
  },
}));

vi.mock('vue-sonner', () => ({
  toast: {
    success: vi.fn(),
    error: vi.fn(),
  },
}));

describe('ProjectMcpInstallCard.vue', () => {
  const backendMock = vi.mocked(backend);

  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('shows .gitignore warning when host is local', () => {
    const wrapper = mount(ProjectMcpInstallCard, {
      props: {
        projectId: 'my-project',
        client: 'claude',
        targetFile: '.mcp.json',
        host: '127.0.0.1',
        hasProject: true,
      },
    });

    expect(wrapper.text()).toContain('Add this file to .gitignore');
    expect(wrapper.text()).toContain('.mcp.json');
  });

  it('hides .gitignore warning when host is remote', () => {
    const wrapper = mount(ProjectMcpInstallCard, {
      props: {
        projectId: 'my-project',
        client: 'cursor',
        targetFile: '.cursor/mcp.json',
        host: 'mcp.company.internal',
        hasProject: true,
      },
    });

    expect(wrapper.text()).not.toContain('Add this file to .gitignore');
  });

  it('calls backend.installProjectMCPConfig and shows success feedback', async () => {
    backendMock.installProjectMCPConfig.mockResolvedValue({
      pluginName: 'codetextor-my-project',
      pluginDir: '/repo/.vscode',
      relativePath: '.vscode/mcp.json',
      serverUrl: 'http://localhost:3031/mcp/my-project',
      isLocal: true,
      files: ['.vscode/mcp.json'],
    });

    const wrapper = mount(ProjectMcpInstallCard, {
      props: {
        projectId: 'my-project',
        client: 'vscode',
        targetFile: '.vscode/mcp.json',
        host: 'localhost',
        hasProject: true,
      },
    });

    const btn = wrapper.findAll('button').find((b) => b.text().includes('Add to Project'));
    expect(btn).toBeDefined();
    await btn!.trigger('click');
    await flushPromises();

    expect(backendMock.installProjectMCPConfig).toHaveBeenCalledWith('my-project', 'vscode');
    expect(wrapper.text()).toContain('Project config updated');
    expect(wrapper.text()).toContain('Update Config');
  });
});
