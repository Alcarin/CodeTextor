import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const SRC_DIR = path.resolve(__dirname, '..');
const TOKENS_FILE = path.resolve(SRC_DIR, 'styles/tokens.css');
const UI_DIR = path.resolve(SRC_DIR, 'components/ui');
const MAX_SFC_LINES = 250;

const HEX_REGEX = /#[0-9a-fA-F]{3,8}\b/g;
const RAW_COLOR_FN_REGEX = /\b(?:rgba?|hsla?)\s*\(/gi;
const EMOJI_REGEX = /[\u2600-\u27BF]|[\uD83C-\uDBFF][\uDC00-\uDCFF]/u;
const VAR_DEF_REGEX = /(--[a-zA-Z0-9_-]+)\s*:/g;
const VAR_REF_REGEX = /var\(\s*(--[a-zA-Z0-9_-]+)/g;
const LEGACY_UI_CLASS_REGEX =
  /\b(modal-overlay|modal-backdrop|btn-primary|btn-secondary|btn-danger|btn-success)\b/;

function walk(dir, exts, acc = []) {
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      walk(full, exts, acc);
    } else if (exts.some((ext) => entry.name.endsWith(ext))) {
      acc.push(full);
    }
  }
  return acc;
}

const rel = (file) => path.relative(SRC_DIR, file).replace(/\\/g, '/');

const vueAndCssFiles = walk(SRC_DIR, ['.vue', '.css']);
const vueFiles = vueAndCssFiles.filter((f) => f.endsWith('.vue'));

const definedTokens = new Set();
for (const match of fs.readFileSync(TOKENS_FILE, 'utf8').matchAll(VAR_DEF_REGEX)) {
  definedTokens.add(match[1]);
}

describe('Design System Guardrails', () => {
  it('loads frontend source files and tokens.css', () => {
    expect(vueFiles.length).toBeGreaterThan(20);
    expect(definedTokens.size).toBeGreaterThan(20);
  });

  it('forbids hardcoded hex colors outside src/styles/tokens.css', () => {
    const violations = [];
    for (const file of vueAndCssFiles) {
      if (path.resolve(file) === TOKENS_FILE) continue;
      fs.readFileSync(file, 'utf8')
        .split(/\r?\n/)
        .forEach((line, idx) => {
          const matches = line.match(HEX_REGEX);
          if (matches) violations.push(`${rel(file)}:${idx + 1} (${matches.join(', ')})`);
        });
    }
    expect(violations).toEqual([]);
  });

  it('forbids raw rgb()/rgba()/hsl() color functions outside src/styles/tokens.css', () => {
    const violations = [];
    for (const file of vueAndCssFiles) {
      if (path.resolve(file) === TOKENS_FILE) continue;
      fs.readFileSync(file, 'utf8')
        .split(/\r?\n/)
        .forEach((line, idx) => {
          if (RAW_COLOR_FN_REGEX.test(line)) violations.push(`${rel(file)}:${idx + 1}`);
        });
    }
    expect(violations).toEqual([]);
  });

  it('forbids raw Unicode emojis in Vue SFCs (use @lucide/vue icons)', () => {
    const violations = [];
    for (const file of vueFiles) {
      fs.readFileSync(file, 'utf8')
        .split(/\r?\n/)
        .forEach((line, idx) => {
          if (EMOJI_REGEX.test(line)) violations.push(`${rel(file)}:${idx + 1}`);
        });
    }
    expect(violations).toEqual([]);
  });

  it('ensures all var(--*) CSS custom property references are defined in tokens.css', () => {
    const violations = [];
    for (const file of vueAndCssFiles) {
      fs.readFileSync(file, 'utf8')
        .split(/\r?\n/)
        .forEach((line, idx) => {
          for (const match of line.matchAll(VAR_REF_REGEX)) {
            const varName = match[1];
            if (!varName.startsWith('--reka-') && !definedTokens.has(varName)) {
              violations.push(`${rel(file)}:${idx + 1} (${varName})`);
            }
          }
        });
    }
    expect(violations).toEqual([]);
  });

  it(`keeps all Vue SFCs at or under ${MAX_SFC_LINES} lines`, () => {
    const violations = [];
    for (const file of vueFiles) {
      const lineCount = fs.readFileSync(file, 'utf8').split(/\r?\n/).length;
      if (lineCount > MAX_SFC_LINES) violations.push(`${rel(file)} (${lineCount} lines)`);
    }
    expect(violations).toEqual([]);
  });

  it('forbids <style> blocks, legacy button/modal CSS classes, and raw <dialog> outside src/components/ui/', () => {
    const violations = [];
    for (const file of vueFiles) {
      const isUiPrimitive = path.resolve(file).startsWith(UI_DIR);
      const content = fs.readFileSync(file, 'utf8');
      if (/<style\b/i.test(content)) {
        violations.push(`${rel(file)} contains a <style> block (use Design System Tailwind tokens)`);
      }
      content.split(/\r?\n/).forEach((line, idx) => {
        const legacyMatch = line.match(LEGACY_UI_CLASS_REGEX);
        if (legacyMatch) {
          violations.push(`${rel(file)}:${idx + 1} uses legacy class "${legacyMatch[1]}"`);
        }
        if (!isUiPrimitive && /<dialog\b/i.test(line)) {
          violations.push(`${rel(file)}:${idx + 1} uses raw <dialog> (use UiModal/UiConfirmDialog)`);
        }
      });
    }
    expect(violations).toEqual([]);
  });
});
