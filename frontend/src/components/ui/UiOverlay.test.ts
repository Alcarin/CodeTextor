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
      attachTo: document.body,
      props: { open: true, title: 'Edit Project', eyebrow: 'Settings', description: 'Configure project details' },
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
      attachTo: document.body,
      props: {
        open: true,
        title: 'Delete project?',
        description: 'This action cannot be undone.',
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

  it('UiConfirmDialog prevents dismissal while loading is true', async () => {
    const wrapper = mount(UiConfirmDialog, {
      attachTo: document.body,
      props: {
        open: true,
        title: 'Deleting project...',
        description: 'Please wait.',
        confirmLabel: 'Delete',
        cancelLabel: 'Cancel',
        loading: true,
      },
      global: {
        stubs: {
          Teleport: { template: '<div><slot /></div>' },
        },
      },
    });

    await flushPromises();

    const closeBtn = wrapper.find('button[aria-label="Close dialog"]');
    expect(closeBtn.attributes('disabled')).toBeDefined();
    await closeBtn.trigger('click');
    expect(wrapper.emitted('cancel')).toBeUndefined();
    expect(wrapper.emitted('update:open')).toBeUndefined();

    wrapper.unmount();
    await flushPromises();
  });

  it('UiModal provides an sr-only description fallback when description is omitted', async () => {
    const wrapper = mount(UiModal, {
      attachTo: document.body,
      props: { open: true, title: 'Cannot Delete Model' },
      slots: { default: '<p>Model is in use</p>' },
      global: {
        stubs: {
          Teleport: { template: '<div><slot /></div>' },
        },
      },
    });

    await flushPromises();

    const srDesc = wrapper.find('.sr-only');
    expect(srDesc.exists()).toBe(true);
    expect(srDesc.text()).toBe('Cannot Delete Model');

    wrapper.unmount();
    await flushPromises();
  });
});
