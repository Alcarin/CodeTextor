import { flushPromises, mount } from '@vue/test-utils';
import { describe, expect, it } from 'vitest';
import UiAlert from './UiAlert.vue';
import UiConfirmDialog from './UiConfirmDialog.vue';
import UiEmptyState from './UiEmptyState.vue';
import UiModal from './UiModal.vue';

describe('Overlay & Feedback UI Primitives', () => {
  it('UiEmptyState renders title, description, and action slot', () => {
    const wrapper = mount(UiEmptyState, {
      props: { title: 'No projects', description: 'Create your first project.' },
      slots: { action: '<button>Create</button>' },
    });

    expect(wrapper.get('[role="status"]').text()).toContain('No projects');
    expect(wrapper.text()).toContain('Create your first project.');
    expect(wrapper.text()).toContain('Create');
  });

  it('UiAlert uses role="alert" for danger and emits dismiss', async () => {
    const wrapper = mount(UiAlert, {
      props: { variant: 'danger', title: 'Indexing failed', dismissible: true },
      slots: { default: 'Permission denied' },
    });

    expect(wrapper.get('[role="alert"]').text()).toContain('Indexing failed');
    await wrapper.get('button[aria-label="Dismiss"]').trigger('click');
    expect(wrapper.emitted('dismiss')).toHaveLength(1);
  });

  it('UiModal renders dialog content when open', async () => {
    const wrapper = mount(UiModal, {
      props: { open: true, title: 'Edit Project', eyebrow: 'Settings' },
      slots: { default: '<p>Modal body</p>', footer: '<button>Done</button>' },
      global: {
        stubs: {
          Teleport: { template: '<div><slot /></div>' },
        },
      },
    });
    await flushPromises();

    expect(wrapper.text()).toContain('Edit Project');
    expect(wrapper.text()).toContain('Modal body');
    wrapper.unmount();
    await flushPromises();
  });

  it('UiConfirmDialog emits confirm and cancel events', async () => {
    const wrapper = mount(UiConfirmDialog, {
      props: {
        open: true,
        title: 'Delete project?',
        confirmLabel: 'Delete',
        cancelLabel: 'Keep',
      },
      global: {
        stubs: {
          Teleport: { template: '<div><slot /></div>' },
        },
      },
    });
    await flushPromises();

    const buttons = wrapper.findAll('button');
    const deleteBtn = buttons.find((b) => b.text().trim() === 'Delete');
    const keepBtn = buttons.find((b) => b.text().trim() === 'Keep');
    expect(deleteBtn).toBeTruthy();
    expect(keepBtn).toBeTruthy();

    await deleteBtn!.trigger('click');
    expect(wrapper.emitted('confirm')).toHaveLength(1);

    await keepBtn!.trigger('click');
    expect(wrapper.emitted('cancel')).toHaveLength(1);

    wrapper.unmount();
    await flushPromises();
  });
});
