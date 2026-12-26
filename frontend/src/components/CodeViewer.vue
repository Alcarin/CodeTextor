<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue';
import {
  highlightCodeLinesAsync,
  highlightCodeLinesSync,
} from '../lib/highlight';

const props = withDefaults(
  defineProps<{
    content: string;
    startLine?: number;
    language?: string;
    filePath?: string;
    highlightRange?: { start: number; end: number } | null;
  }>(),
  {
    startLine: 1,
    language: undefined,
    filePath: undefined,
    highlightRange: null,
  }
);

const containerRef = ref<HTMLElement | null>(null);
const htmlLines = ref<string[]>([]);
let requestSeq = 0;

watch(
  () => [props.content, props.language, props.filePath],
  async ([content, language, filePath]) => {
    const seq = ++requestSeq;
    // Render immediately (plain escaped or already-loaded grammar)
    htmlLines.value = highlightCodeLinesSync(content || '', language, filePath);
    if (!content) return;
    // Lazily load grammar chunk if not registered yet
    const highlighted = await highlightCodeLinesAsync(content, language, filePath);
    if (seq === requestSeq) {
      htmlLines.value = highlighted;
    }
  },
  { immediate: true }
);

const displayLines = computed(() =>
  htmlLines.value.map((html, index) => {
    const lineNumber = props.startLine + index;
    const isHighlighted = props.highlightRange
      ? lineNumber >= props.highlightRange.start && lineNumber <= props.highlightRange.end
      : false;
    return { lineNumber, html, isHighlighted };
  })
);

watch(
  () => [props.highlightRange, props.content],
  () => {
    if (!props.highlightRange || !props.content) return;
    nextTick(() => {
      const el = containerRef.value?.querySelector('.line-highlighted');
      if (el instanceof HTMLElement) el.scrollIntoView?.({ block: 'center' });
    });
  },
  { flush: 'post', immediate: true }
);
</script>

<template>
  <div ref="containerRef" class="flex-1 overflow-auto bg-surface-input p-3">
    <pre class="m-0 font-mono text-xs leading-5"><code><div
      v-for="line in displayLines"
      :key="line.lineNumber"
      :class="[
        'flex px-2',
        line.isHighlighted && 'line-highlighted border-l-2 border-accent bg-accent-subtle',
      ]"
    ><span class="mr-4 inline-block w-10 shrink-0 select-none text-right text-text-muted">{{ line.lineNumber }}</span><span class="whitespace-pre text-text-primary" v-html="line.html" /></div></code></pre>
  </div>
</template>
