import { mount } from '@vue/test-utils';
import { describe, expect, it } from 'vitest';
import UiBadge from './UiBadge.vue';
import UiButton from './UiButton.vue';
import UiCard from './UiCard.vue';
import UiSpinner from './UiSpinner.vue';

describe('Action & Surface UI Primitives', () => {
  it('UiButton renders label, defaults to type="button", and handles loading/disabled', async () => {
    const wrapper = mount(UiButton, {
      props: { variant: 'primary', loading: true },
      slots: { default: 'Save' },
    });

    const btn = wrapper.get('button');
    expect(btn.attributes('type')).toBe('button');
    expect(btn.attributes('disabled')).toBeDefined();
    expect(btn.attributes('aria-busy')).toBe('true');
    expect(wrapper.find('[role="status"]').exists()).toBe(true);
    expect(wrapper.text()).toContain('Save');
  });

  it('UiBadge applies semantic variant classes', () => {
    const wrapper = mount(UiBadge, {
      props: { variant: 'success', size: 'sm' },
      slots: { default: 'Indexed' },
    });

    expect(wrapper.text()).toBe('Indexed');
    expect(wrapper.classes()).toContain('bg-success-subtle');
  });

  it('UiCard composes header, default body, and footer slots', () => {
    const wrapper = mount(UiCard, {
      props: { interactive: true },
      slots: {
        header: '<h3>Title</h3>',
        default: '<p>Body</p>',
        footer: '<button>OK</button>',
      },
    });

    expect(wrapper.text()).toContain('Title');
    expect(wrapper.text()).toContain('Body');
    expect(wrapper.text()).toContain('OK');
    expect(wrapper.classes()).toContain('cursor-pointer');
  });

  it('UiSpinner exposes status role and aria-label', () => {
    const wrapper = mount(UiSpinner, {
      props: { label: 'Indexing files', size: 'lg' },
    });

    const status = wrapper.get('[role="status"]');
    expect(status.attributes('aria-label')).toBe('Indexing files');
  });
});
