import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const REPO_ROOT = path.resolve(__dirname, '../../..');

const IGNORED_DIRS = new Set([
  'node_modules',
  'vendor',
  '.git',
  '.tmp',
  'dist',
  'build',
  'testdata',
  '.agents',
  '.gemini',
  '.vscode',
]);

const FILE_URI_REGEX = /\bfile:\/\//i;
const WINDOWS_DRIVE_PATH_REGEX = /(?:^|[\s(`'"[\]])[A-Za-z]:[\\/][^\s`'")\]]+/;
const UNIX_HOME_PATH_REGEX = /(?:^|[\s(`'"[\]])\/(?:Users|home)\/[A-Za-z0-9._-]+/;
const MD_LINK_REGEX = /\[[^\]]+\]\(([^)]+)\)/g;

function walkMarkdown(dir, acc = []) {
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    if (entry.isDirectory()) {
      if (!IGNORED_DIRS.has(entry.name)) {
        walkMarkdown(path.join(dir, entry.name), acc);
      }
    } else if (entry.name.endsWith('.md')) {
      acc.push(path.join(dir, entry.name));
    }
  }
  return acc;
}

const rel = (file) => path.relative(REPO_ROOT, file).replace(/\\/g, '/');
const markdownFiles = walkMarkdown(REPO_ROOT);

describe('Markdown Documentation Guardrails', () => {
  it('discovers repository markdown files', () => {
    expect(markdownFiles.length).toBeGreaterThan(0);
  });

  it('forbids file:// URIs and local machine absolute paths in Markdown files', () => {
    const violations = [];
    for (const file of markdownFiles) {
      fs.readFileSync(file, 'utf8')
        .split(/\r?\n/)
        .forEach((line, idx) => {
          if (FILE_URI_REGEX.test(line)) {
            violations.push(`${rel(file)}:${idx + 1} contains file:// URI`);
          }
          if (WINDOWS_DRIVE_PATH_REGEX.test(line)) {
            violations.push(`${rel(file)}:${idx + 1} contains local Windows drive path`);
          }
          if (UNIX_HOME_PATH_REGEX.test(line)) {
            violations.push(`${rel(file)}:${idx + 1} contains local Unix home path`);
          }
        });
    }
    expect(violations).toEqual([]);
  });

  it('ensures all relative Markdown file links resolve to existing targets', () => {
    const violations = [];
    for (const file of markdownFiles) {
      const dir = path.dirname(file);
      const content = fs.readFileSync(file, 'utf8');
      for (const match of content.matchAll(MD_LINK_REGEX)) {
        const rawTarget = match[1].trim();
        if (
          !rawTarget ||
          rawTarget.startsWith('#') ||
          /^(?:https?:|mailto:|tel:)/i.test(rawTarget)
        ) {
          continue;
        }
        const targetPath = rawTarget.split('#')[0];
        if (targetPath && !fs.existsSync(path.resolve(dir, targetPath))) {
          violations.push(`${rel(file)} -> broken link "${rawTarget}"`);
        }
      }
    }
    expect(violations).toEqual([]);
  });
});
