import { computed, ref, type Ref } from 'vue';
import { backend } from '../api/backend';
import type { FilePreview, FileTreeNode, Project } from '../types';

export function buildFileTree(previews: FilePreview[]): FileTreeNode[] {
  const roots: FileTreeNode[] = [];

  for (const preview of previews) {
    const normalized = preview.relativePath.replace(/\\\\/g, '/').replace(/\\/g, '/');
    const segments = normalized.split('/').filter(Boolean);
    if (segments.length === 0) continue;

    let currentChildren = roots;
    let currentPath = '';

    for (let i = 0; i < segments.length; i++) {
      const segment = segments[i];
      const isFile = i === segments.length - 1;
      const nextPath = currentPath ? `${currentPath}/${segment}` : segment;

      if (isFile) {
        currentChildren.push({
          name: segment,
          path: nextPath,
          isDirectory: false,
          children: [],
          expanded: false,
          outlineStatus: 'idle',
        });
        break;
      }

      let folder = currentChildren.find((n) => n.isDirectory && n.name === segment);
      if (!folder) {
        folder = {
          name: segment,
          path: nextPath,
          isDirectory: true,
          children: [],
          expanded: false,
        };
        currentChildren.push(folder);
      }

      currentChildren = folder.children;
      currentPath = nextPath;
    }
  }

  const sortTree = (nodes: FileTreeNode[]) => {
    nodes.sort((a, b) => {
      if (a.isDirectory !== b.isDirectory) return a.isDirectory ? -1 : 1;
      return a.name.localeCompare(b.name);
    });
    nodes.forEach((child) => sortTree(child.children));
  };

  sortTree(roots);
  return roots;
}

export function findFileNode(nodes: FileTreeNode[], path: string): FileTreeNode | null {
  for (const node of nodes) {
    if (node.path === path && !node.isDirectory) return node;
    if (node.children.length > 0) {
      const found = findFileNode(node.children, path);
      if (found) return found;
    }
  }
  return null;
}

export function normalizeTreePath(path: string): string {
  return path.replace(/\\\\/g, '/').replace(/\\/g, '/').replace(/^\/+/, '');
}

/**
 * Expands all ancestor directories along the path to the target file and expands the file node itself.
 * Returns the matched file node, or null if not present in the tree.
 */
export function expandToFile(nodes: FileTreeNode[], targetPath: string): FileTreeNode | null {
  const normalized = normalizeTreePath(targetPath);
  for (const node of nodes) {
    if (!node.isDirectory && node.path === normalized) {
      node.expanded = true;
      return node;
    }
    if (node.isDirectory && node.children.length > 0) {
      const found = expandToFile(node.children, normalized);
      if (found) {
        node.expanded = true;
        return found;
      }
    }
  }
  return null;
}

/**
 * Returns a filtered view of the tree keeping files whose relative path matches the query
 * and their ancestor directories (reusing the original node references so expansion/outline state persists).
 */
export function filterFileTree(nodes: FileTreeNode[], rawQuery: string): FileTreeNode[] {
  const query = rawQuery.trim().toLowerCase();
  if (!query) return nodes;

  const result: FileTreeNode[] = [];
  for (const node of nodes) {
    if (!node.isDirectory) {
      if (node.path.toLowerCase().includes(query) || node.name.toLowerCase().includes(query)) {
        result.push(node);
      }
      continue;
    }
    const filteredChildren = filterFileTree(node.children, query);
    if (filteredChildren.length > 0) {
      result.push({
        ...node,
        expanded: true,
        children: filteredChildren,
      });
    }
  }
  return result;
}

function collectFilePaths(nodes: FileTreeNode[], acc = new Set<string>()): Set<string> {
  for (const node of nodes) {
    if (!node.isDirectory) acc.add(node.path);
    if (node.children.length > 0) collectFilePaths(node.children, acc);
  }
  return acc;
}

export function useFileTreeExplorer(currentProject: Ref<Project | null>) {
  const isLoadingTree = ref(false);
  const treeError = ref('');
  const fileTree = ref<FileTreeNode[]>([]);
  const filterQuery = ref('');
  const filteredFileTree = computed(() => filterFileTree(fileTree.value, filterQuery.value));
  const expandedNodes = ref<Set<string>>(new Set());

  const toggleNode = (nodeId: string) => {
    if (expandedNodes.value.has(nodeId)) {
      expandedNodes.value.delete(nodeId);
    } else {
      expandedNodes.value.add(nodeId);
    }
  };

  const isExpanded = (nodeId: string): boolean => expandedNodes.value.has(nodeId);

  const resetTree = () => {
    expandedNodes.value.clear();
    fileTree.value = [];
    treeError.value = '';
  };

  const refreshFileTree = async () => {
    if (!currentProject.value) {
      fileTree.value = [];
      return;
    }

    isLoadingTree.value = true;
    treeError.value = '';
    try {
      const previews = await backend.getFilePreviews(
        currentProject.value.id,
        currentProject.value.config
      );
      fileTree.value = buildFileTree(previews);
    } catch (error) {
      treeError.value = error instanceof Error ? error.message : 'Failed to load file tree';
    } finally {
      isLoadingTree.value = false;
    }
  };

  const checkForFileTreeChanges = async () => {
    if (!currentProject.value) return;
    try {
      const previews = await backend.getFilePreviews(
        currentProject.value.id,
        currentProject.value.config
      );
      const newTree = buildFileTree(previews);
      const oldPaths = collectFilePaths(fileTree.value);
      const newPaths = collectFilePaths(newTree);

      if (oldPaths.size !== newPaths.size) {
        fileTree.value = newTree;
        return;
      }
      for (const p of oldPaths) {
        if (!newPaths.has(p)) {
          fileTree.value = newTree;
          return;
        }
      }
    } catch (error) {
      console.error('Failed to check for file tree changes:', error);
    }
  };

  return {
    isLoadingTree,
    treeError,
    fileTree,
    filterQuery,
    filteredFileTree,
    expandedNodes,
    toggleNode,
    isExpanded,
    resetTree,
    refreshFileTree,
    checkForFileTreeChanges,
  };
}
