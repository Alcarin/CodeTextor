import { useIntervalFn } from '@vueuse/core';
import { onMounted, onUnmounted, ref, watch } from 'vue';
import { onBackendEvent } from '../api/events';
import { backend } from '../api/backend';
import { FILE_INDEXED_EVENT } from '../constants/events';
import type { FileTreeNode, OutlineNode } from '../types';
import { useCurrentProject } from './useCurrentProject';
import { expandToFile, findFileNode, useFileTreeExplorer } from './useFileTreeExplorer';
import { useNavigation } from './useNavigation';

const POLL_INTERVAL_MS = 5000;

function findOutlineNodeById(nodes: OutlineNode[] | undefined, id: string): OutlineNode | null {
  if (!nodes) return null;
  for (const node of nodes) {
    if (node.id === id) return node;
    const child = findOutlineNodeById(node.children, id);
    if (child) return child;
  }
  return null;
}

/**
 * Finds the best matching outline node for a deep link target and returns the matched node
 * along with all ancestor node IDs that need to be expanded for it to be visible in the tree.
 */
function findOutlineNodeWithAncestors(
  nodes: OutlineNode[] | undefined,
  symbolName?: string,
  line?: number
): { node: OutlineNode; ancestors: string[] } | null {
  if (!nodes?.length) return null;

  const findByName = (
    list: OutlineNode[],
    query: string,
    ancestors: string[],
    exact: boolean
  ): { node: OutlineNode; ancestors: string[] } | null => {
    for (const node of list) {
      const matches = exact
        ? node.name === query
        : node.name === query || node.name.endsWith(`.${query}`) || query.endsWith(`.${node.name}`);
      if (matches) return { node, ancestors };
      if (node.children?.length) {
        const found = findByName(node.children, query, [...ancestors, node.id], exact);
        if (found) return found;
      }
    }
    return null;
  };

  if (symbolName) {
    const exactMatch = findByName(nodes, symbolName, [], true);
    if (exactMatch) return exactMatch;
    const shortName = symbolName.split(/[.:]/).pop();
    if (shortName) {
      const suffixMatch = findByName(nodes, shortName, [], false);
      if (suffixMatch) return suffixMatch;
    }
  }

  if (line !== undefined) {
    const findTightestByLine = (
      list: OutlineNode[],
      ancestors: string[]
    ): { node: OutlineNode; ancestors: string[]; span: number } | null => {
      let best: { node: OutlineNode; ancestors: string[]; span: number } | null = null;
      for (const node of list) {
        if (node.children?.length) {
          const childBest = findTightestByLine(node.children, [...ancestors, node.id]);
          if (childBest && (!best || childBest.span < best.span)) {
            best = childBest;
          }
        }
        if (line >= node.startLine && line <= node.endLine) {
          const span = node.endLine - node.startLine;
          if (!best || span < best.span) {
            best = { node, ancestors, span };
          }
        }
      }
      return best;
    };
    const byLine = findTightestByLine(nodes, []);
    if (byLine) return { node: byLine.node, ancestors: byLine.ancestors };
  }

  return null;
}

export function useOutlineView() {
  const { currentProject } = useCurrentProject();
  const { consumeNavigationTarget } = useNavigation();
  const explorer = useFileTreeExplorer(currentProject);

  const outlineTimestamps = ref<Record<string, number>>({});
  const selectedFilePath = ref('');
  const selectedFileVersion = ref(0);
  const selectedNode = ref<OutlineNode | null>(null);
  const selectedNodeId = ref('');
  let unsubscribeFileIndexed: (() => void) | null = null;

  const bumpSelectedFileVersion = (hint?: number) => {
    const next = hint ?? Date.now();
    selectedFileVersion.value = next === selectedFileVersion.value ? next + 1 : next;
  };

  const handleNodeClick = (filePath: string, node: OutlineNode) => {
    selectedFilePath.value = filePath;
    selectedNode.value = node;
    selectedNodeId.value = node.id;
  };

  const loadInitialTimestamps = async () => {
    if (!currentProject.value) return;
    try {
      outlineTimestamps.value = await backend.getOutlineTimestamps(currentProject.value.id);
    } catch (error) {
      console.error('Failed to load initial timestamps:', error);
    }
  };

  const checkForOutlineUpdates = async () => {
    if (!currentProject.value) return;
    try {
      const newTimestamps = await backend.getOutlineTimestamps(currentProject.value.id);
      let hasChanges = false;
      let selectedUpdated: number | null = null;

      for (const [path, newTs] of Object.entries(newTimestamps)) {
        const oldTs = outlineTimestamps.value[path];
        if (oldTs && newTs > oldTs) {
          hasChanges = true;
          const node = findFileNode(explorer.fileTree.value, path);
          if (node && node.outlineStatus === 'ready') {
            try {
              node.outlineNodes = await backend.getFileOutline(currentProject.value.id, node.path, 2);
              if (path === selectedFilePath.value) selectedUpdated = newTs;
            } catch (error) {
              console.error(`Failed to refresh outline for ${path}:`, error);
            }
          }
        } else if (!oldTs && path === selectedFilePath.value) {
          selectedUpdated = newTs;
        }
      }

      if (!hasChanges) {
        hasChanges = Object.keys(newTimestamps).some((p) => !outlineTimestamps.value[p]);
      }
      if (hasChanges) await explorer.checkForFileTreeChanges();

      outlineTimestamps.value = newTimestamps;
      if (selectedUpdated !== null) bumpSelectedFileVersion(selectedUpdated);
    } catch (error) {
      console.error('Failed to check for outline updates:', error);
    }
  };

  const { pause: stopPolling, resume: startPolling } = useIntervalFn(
    () => {
      explorer.checkForFileTreeChanges();
      checkForOutlineUpdates();
    },
    POLL_INTERVAL_MS,
    { immediate: false }
  );

  const handleFetchOutline = async (node: FileTreeNode) => {
    if (!currentProject.value) {
      node.outlineStatus = 'error';
      node.outlineError = 'Select a project before loading the outline';
      return;
    }
    if (node.outlineStatus === 'ready') return;

    node.outlineStatus = 'loading';
    node.outlineError = '';
    try {
      node.outlineNodes = await backend.getFileOutline(currentProject.value.id, node.path, 2);
      node.outlineStatus = 'ready';
      if (!outlineTimestamps.value[node.path]) {
        const timestamps = await backend.getOutlineTimestamps(currentProject.value.id);
        if (timestamps[node.path]) outlineTimestamps.value[node.path] = timestamps[node.path];
      }
    } catch (error) {
      node.outlineStatus = 'error';
      node.outlineError = error instanceof Error ? error.message : 'Failed to load outline';
    }
  };

  const refreshOutlineForFile = async (filePath: string, timestamp?: number) => {
    if (!currentProject.value) return;
    const node = findFileNode(explorer.fileTree.value, filePath);
    if (!node || node.outlineStatus !== 'ready') {
      if (timestamp) outlineTimestamps.value[filePath] = timestamp;
      if (node) node.outlineStatus = 'idle';
      return;
    }
    try {
      const prevId = selectedFilePath.value === filePath ? selectedNodeId.value : '';
      const result = await backend.getFileOutline(currentProject.value.id, node.path, 2);
      node.outlineNodes = result;
      outlineTimestamps.value[filePath] = timestamp ?? Date.now();

      if (selectedFilePath.value === filePath) {
        if (prevId) {
          const match = findOutlineNodeById(result, prevId);
          selectedNode.value = match;
          selectedNodeId.value = match?.id ?? '';
        }
        bumpSelectedFileVersion(timestamp ?? Date.now());
      }
    } catch (error) {
      console.error(`Failed to refresh outline for ${filePath}:`, error);
    }
  };

  let isUnmounted = false;

  watch(
    () => currentProject.value?.id,
    async (projectId) => {
      explorer.resetTree();
      outlineTimestamps.value = {};
      selectedFilePath.value = '';
      selectedFileVersion.value = 0;
      selectedNode.value = null;
      selectedNodeId.value = '';
      stopPolling();

      if (!projectId) return;
      await explorer.refreshFileTree();
      const target = consumeNavigationTarget();
      if (target) {
        const targetNode = expandToFile(explorer.fileTree.value, target.filePath);
        if (targetNode) {
          selectedFilePath.value = targetNode.path;
          selectedNode.value = null;
          selectedNodeId.value = '';
          bumpSelectedFileVersion(outlineTimestamps.value[targetNode.path]);
          await handleFetchOutline(targetNode);
          const matched = findOutlineNodeWithAncestors(
            targetNode.outlineNodes,
            target.symbolName,
            target.line
          );
          if (matched) {
            for (const ancestorId of matched.ancestors) {
              explorer.expandedNodes.value.add(ancestorId);
            }
            selectedNode.value = matched.node;
            selectedNodeId.value = matched.node.id;
          }
        }
      }
      await loadInitialTimestamps();
      await explorer.checkForFileTreeChanges();
      await checkForOutlineUpdates();
      if (!isUnmounted && currentProject.value?.id === projectId) {
        startPolling();
      }
    },
    { immediate: true }
  );

  onMounted(() => {
    if (currentProject.value) {
      explorer.checkForFileTreeChanges();
      checkForOutlineUpdates();
    }
    startPolling();
    unsubscribeFileIndexed = onBackendEvent(FILE_INDEXED_EVENT, (payload: any) => {
      if (!currentProject.value || payload?.projectId !== currentProject.value.id) return;
      if (typeof payload?.filePath !== 'string') return;
      refreshOutlineForFile(
        payload.filePath,
        typeof payload?.timestamp === 'number' ? payload.timestamp : undefined
      );
    });
  });

  onUnmounted(() => {
    isUnmounted = true;
    stopPolling();
    unsubscribeFileIndexed?.();
  });

  return {
    currentProject,
    ...explorer,
    selectedFilePath,
    selectedFileVersion,
    selectedNode,
    selectedNodeId,
    handleNodeClick,
    handleFetchOutline,
  };
}
