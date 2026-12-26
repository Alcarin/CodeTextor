import { onMounted, onUnmounted, ref, watch } from 'vue';
import { backend } from '../api/backend';
import { onBackendEvent } from '../api/events';
import { FILE_INDEXED_EVENT } from '../constants/events';
import type { Chunk, FileTreeNode } from '../types';
import { useCurrentProject } from './useCurrentProject';
import { expandToFile, findFileNode, useFileTreeExplorer } from './useFileTreeExplorer';
import { useNavigation } from './useNavigation';

function findChunkForTarget(
  chunks: Chunk[] | undefined,
  symbolName?: string,
  line?: number
): Chunk | null {
  if (!chunks?.length) return null;
  if (symbolName) {
    const byName = chunks.find((c) => c.symbolName === symbolName);
    if (byName) return byName;
  }
  if (line !== undefined) {
    const byLine = chunks.find((c) => line >= c.lineStart && line <= c.lineEnd);
    if (byLine) return byLine;
  }
  return chunks[0] ?? null;
}

export function useChunksView() {
  const { currentProject } = useCurrentProject();
  const { consumeNavigationTarget } = useNavigation();
  const explorer = useFileTreeExplorer(currentProject);

  const selectedFilePath = ref('');
  const selectedChunk = ref<Chunk | null>(null);
  const selectedChunkId = ref('');
  let unsubscribeFileIndexed: (() => void) | null = null;

  const handleChunkClick = (filePath: string, chunk: Chunk) => {
    selectedFilePath.value = filePath;
    selectedChunk.value = chunk;
    selectedChunkId.value = chunk.id;
  };

  const handleFetchChunks = async (node: FileTreeNode) => {
    if (!currentProject.value) {
      node.outlineStatus = 'error';
      node.outlineError = 'Select a project before loading chunks';
      return;
    }
    if (node.outlineStatus === 'ready') return;

    node.outlineStatus = 'loading';
    node.outlineError = '';
    try {
      node.chunks = await backend.getFileChunks(currentProject.value.id, node.path);
      node.outlineStatus = 'ready';
    } catch (error) {
      node.outlineStatus = 'error';
      node.outlineError = error instanceof Error ? error.message : 'Failed to load chunks';
    }
  };

  const refreshChunksForFile = async (filePath: string) => {
    if (!currentProject.value) return;
    const node = findFileNode(explorer.fileTree.value, filePath);
    if (!node || node.outlineStatus !== 'ready') return;

    try {
      const prev = selectedFilePath.value === filePath ? selectedChunk.value : null;
      const chunks = await backend.getFileChunks(currentProject.value.id, node.path);
      node.chunks = chunks;
      if (selectedFilePath.value === filePath) {
        const next =
          (prev &&
            (chunks.find((c) => c.id === prev.id) ??
              chunks.find((c) => c.lineStart === prev.lineStart))) ??
          chunks[0] ??
          null;
        selectedChunk.value = next;
        selectedChunkId.value = next?.id ?? '';
      }
    } catch (error) {
      console.error(`Failed to refresh chunks for ${filePath}:`, error);
    }
  };

  watch(
    () => currentProject.value?.id,
    async (projectId) => {
      explorer.resetTree();
      selectedFilePath.value = '';
      selectedChunk.value = null;
      selectedChunkId.value = '';
      if (!projectId) return;

      await explorer.refreshFileTree();
      const target = consumeNavigationTarget();
      if (target) {
        const targetNode = expandToFile(explorer.fileTree.value, target.filePath);
        if (targetNode) {
          await handleFetchChunks(targetNode);
          selectedFilePath.value = targetNode.path;
          const matched = findChunkForTarget(
            targetNode.chunks,
            target.symbolName,
            target.line
          );
          selectedChunk.value = matched;
          selectedChunkId.value = matched?.id ?? '';
        }
      }
    },
    { immediate: true }
  );

  onMounted(() => {
    unsubscribeFileIndexed = onBackendEvent(FILE_INDEXED_EVENT, (payload: any) => {
      if (!currentProject.value || payload?.projectId !== currentProject.value.id) return;
      if (typeof payload?.filePath === 'string') refreshChunksForFile(payload.filePath);
    });
  });

  onUnmounted(() => {
    unsubscribeFileIndexed?.();
  });

  return {
    currentProject,
    ...explorer,
    selectedFilePath,
    selectedChunk,
    selectedChunkId,
    handleChunkClick,
    handleFetchChunks,
  };
}
