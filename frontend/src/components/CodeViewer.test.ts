import { mount } from '@vue/test-utils';
import { nextTick } from 'vue';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import CodeViewer from './CodeViewer.vue';

describe('CodeViewer.vue', () => {
  const scrollIntoViewMock = vi.fn();

  beforeEach(() => {
    scrollIntoViewMock.mockClear();
    Element.prototype.scrollIntoView = scrollIntoViewMock;
  });
  it('renders line numbers starting from startLine', () => {
    const wrapper = mount(CodeViewer, {
      props: {
        content: 'const a = 1;\nconst b = 2;\nconst c = 3;',
        startLine: 120,
        language: 'typescript',
      },
    });

    const text = wrapper.text();
    expect(text).toContain('120');
    expect(text).toContain('121');
    expect(text).toContain('122');
    expect(text).not.toContain('1\n');
  });

  it('applies syntax highlighting spans for known languages', async () => {
    const wrapper = mount(CodeViewer, {
      props: {
        content: 'function hello() { return "world"; }',
        filePath: 'src/hello.ts',
      },
    });

    await vi.waitFor(() => {
      expect(wrapper.html()).toContain('hljs-keyword');
      expect(wrapper.html()).toContain('hljs-string');
    });
  });

  it('highlights the requested line range', () => {
    const wrapper = mount(CodeViewer, {
      props: {
        content: 'l1\nl2\nl3\nl4',
        startLine: 1,
        highlightRange: { start: 2, end: 3 },
      },
    });

    expect(wrapper.findAll('.line-highlighted')).toHaveLength(2);
  });

  it('escapes HTML safely when language is unknown', () => {
    const wrapper = mount(CodeViewer, {
      props: {
        content: '<script>alert(1)</script>',
        filePath: 'notes.unknownext',
      },
    });

    expect(wrapper.find('script').exists()).toBe(false);
    expect(wrapper.text()).toContain('<script>alert(1)</script>');
  });

  it('scrolls to the highlighted line on initial mount', async () => {
    mount(CodeViewer, {
      props: {
        content: 'l1\nl2\nl3\nl4',
        startLine: 1,
        highlightRange: { start: 3, end: 3 },
      },
    });

    await nextTick();
    await nextTick();
    expect(scrollIntoViewMock).toHaveBeenCalledWith({ block: 'center' });
  });
});
