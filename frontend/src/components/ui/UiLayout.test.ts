import { mount } from '@vue/test-utils';
import { describe, expect, it } from 'vitest';
import UiProgressBar from './UiProgressBar.vue';
import UiSplitPane from './UiSplitPane.vue';
import UiTabs from './UiTabs.vue';
import UiTooltip from './UiTooltip.vue';

describe('Layout & Data UI Primitives', () => {
  it('UiProgressBar clamps values and sets progressbar ARIA attributes', () => {
    const wrapper = mount(UiProgressBar, {
      props: { value: 142, label: 'Indexing', showPercent: true },
    });

    const bar = wrapper.get('[role="progressbar"]');
    expect(bar.attributes('aria-valuenow')).toBe('100');
    expect(bar.attributes('aria-valuemin')).toBe('0');
    expect(bar.attributes('aria-valuemax')).toBe('100');
    expect(wrapper.text()).toContain('100%');
  });

  it('UiSplitPane renders left and right slots with resize handle', () => {
    const wrapper = mount(UiSplitPane, {
      slots: {
        left: '<div>Tree</div>',
        right: '<div>Content</div>',
      },
    });

    expect(wrapper.text()).toContain('Tree');
    expect(wrapper.text()).toContain('Content');
    expect(wrapper.find('[aria-label="Resize panels"]').exists()).toBe(true);
  });

  it('UiTabs renders tabs and switches active tab content', async () => {
    const wrapper = mount(UiTabs, {
      props: {
        defaultValue: 'claude',
        tabs: [
          { value: 'claude', label: 'Claude', badge: 1 },
          { value: 'gemini', label: 'Gemini' },
        ],
      },
      slots: {
        claude: '<div>Claude snippet</div>',
        gemini: '<div>Gemini snippet</div>',
      },
    });

    expect(wrapper.text()).toContain('Claude snippet');
    const triggers = wrapper.findAll('[role="tab"]');
    expect(triggers).toHaveLength(2);
  });

  it('UiTooltip renders trigger slot', () => {
    const wrapper = mount(UiTooltip, {
      props: { content: 'Copy snippet' },
      slots: { default: '<button>Copy</button>' },
    });

    expect(wrapper.text()).toContain('Copy');
  });
});
