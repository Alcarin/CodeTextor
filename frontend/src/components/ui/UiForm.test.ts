import { mount } from '@vue/test-utils';
import { describe, expect, it } from 'vitest';
import UiFormField from './UiFormField.vue';
import UiInput from './UiInput.vue';
import UiSelect from './UiSelect.vue';
import UiSwitch from './UiSwitch.vue';
import UiTextarea from './UiTextarea.vue';

describe('Form UI Primitives', () => {
  it('UiInput emits update:modelValue and marks aria-invalid when invalid', async () => {
    const wrapper = mount(UiInput, {
      props: { modelValue: 'hello', invalid: true, id: 'name-input' },
    });

    const input = wrapper.get('input');
    expect(input.attributes('aria-invalid')).toBe('true');
    await input.setValue('world');
    expect(wrapper.emitted('update:modelValue')?.[0]).toEqual(['world']);
  });

  it('UiTextarea emits update:modelValue', async () => {
    const wrapper = mount(UiTextarea, {
      props: { modelValue: 'initial', rows: 4 },
    });

    const textarea = wrapper.get('textarea');
    expect(textarea.attributes('rows')).toBe('4');
    await textarea.setValue('updated');
    expect(wrapper.emitted('update:modelValue')?.[0]).toEqual(['updated']);
  });

  it('UiSelect renders trigger with placeholder and aria-label', () => {
    const wrapper = mount(UiSelect, {
      props: {
        modelValue: '',
        placeholder: 'Choose model',
        ariaLabel: 'Embedding model',
        options: [
          { value: 'a', label: 'Model A' },
          { value: 'b', label: 'Model B' },
        ],
      },
    });

    const trigger = wrapper.get('button[role="combobox"]');
    expect(trigger.attributes('aria-label')).toBe('Embedding model');
    expect(trigger.text()).toContain('Choose model');
  });

  it('UiSwitch toggles checked state on click', async () => {
    const wrapper = mount(UiSwitch, {
      props: { modelValue: false, ariaLabel: 'Auto index' },
    });

    const toggle = wrapper.get('button[role="switch"]');
    expect(toggle.attributes('aria-checked')).toBe('false');
    await toggle.trigger('click');
    expect(wrapper.emitted('update:modelValue')?.[0]).toEqual([true]);
  });

  it('UiFormField renders label, hint, and error alert', () => {
    const wrapper = mount(UiFormField, {
      props: {
        label: 'Project Name',
        forId: 'proj-name',
        required: true,
        error: 'Name is required',
      },
      slots: { default: '<input id="proj-name" />' },
    });

    expect(wrapper.get('label').attributes('for')).toBe('proj-name');
    expect(wrapper.get('[role="alert"]').text()).toBe('Name is required');
  });
});
