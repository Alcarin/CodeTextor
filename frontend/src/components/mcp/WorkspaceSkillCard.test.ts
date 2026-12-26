import { flushPromises, mount } from '@vue/test-utils';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { backend } from '../../api/backend';
import WorkspaceSkillCard from './WorkspaceSkillCard.vue';

vi.mock('../../api/backend', () => ({
  backend: {
    installWorkspaceSkill: vi.fn(),
    getWorkspaceSkillStatus: vi.fn(),
  },
}));

vi.mock('vue-sonner', () => ({
  toast: {
    success: vi.fn(),
    error: vi.fn(),
  },
}));

describe('WorkspaceSkillCard.vue', () => {
  const backendMock = vi.mocked(backend);

  beforeEach(() => {
    vi.clearAllMocks();
    backendMock.getWorkspaceSkillStatus.mockResolvedValue({
      installed: false,
      latestVersion: '1.0.0',
      updateAvailable: false,
      relativePath: '.claude/skills/codetextor/SKILL.md',
    });
  });

  it('shows .claude/skills path for claude client and calls installWorkspaceSkill', async () => {
    backendMock.installWorkspaceSkill.mockResolvedValue({
      pluginName: 'codetextor',
      pluginDir: '/repo/.claude/skills/codetextor',
      relativePath: '.claude/skills/codetextor',
      serverUrl: '',
      isLocal: false,
      templateVersion: '1.0.0',
      files: ['.claude/skills/codetextor/SKILL.md'],
    });

    const wrapper = mount(WorkspaceSkillCard, {
      props: {
        projectId: 'my-project',
        client: 'claude',
        hasProject: true,
      },
    });
    await flushPromises();

    expect(wrapper.text()).toContain('.claude/skills/codetextor/SKILL.md');
    expect(wrapper.text()).not.toContain('Git-safe');

    const btn = wrapper.findAll('button').find((b) => b.text().includes('Create Skill'));
    expect(btn).toBeDefined();
    await btn!.trigger('click');
    await flushPromises();

    expect(backendMock.installWorkspaceSkill).toHaveBeenCalledWith('my-project', 'claude');
    expect(wrapper.text()).toContain('Skill installed');
    expect(wrapper.text()).toContain('Reinstall');
  });

  it('shows update warning when installed skill is outdated', async () => {
    backendMock.getWorkspaceSkillStatus.mockResolvedValue({
      installed: true,
      installedVersion: '0.8.0',
      latestVersion: '1.0.0',
      updateAvailable: true,
      relativePath: '.agents/skills/codetextor/SKILL.md',
    });

    const wrapper = mount(WorkspaceSkillCard, {
      props: {
        projectId: 'my-project',
        client: 'agents',
        hasProject: true,
      },
    });
    await flushPromises();

    expect(wrapper.text()).toContain('Skill update available');
    expect(wrapper.text()).toContain('v0.8.0');
    expect(wrapper.text()).toContain('Update Skill');
  });

  it('shows .agents/skills path for agents client', () => {
    const wrapper = mount(WorkspaceSkillCard, {
      props: {
        projectId: 'my-project',
        client: 'agents',
        hasProject: true,
      },
    });

    expect(wrapper.text()).toContain('.agents/skills/codetextor/SKILL.md');
  });

  it('disables button when no project is selected', () => {
    const wrapper = mount(WorkspaceSkillCard, {
      props: {
        projectId: '<project-id>',
        client: 'agents',
        hasProject: false,
      },
    });

    const btn = wrapper.findAll('button').find((b) => b.text().includes('Create Skill'));
    expect(btn?.attributes('disabled')).toBeDefined();
  });
});
