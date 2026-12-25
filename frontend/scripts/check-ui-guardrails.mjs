#!/usr/bin/env node
/**
 * CodeTextor Frontend UI Guardrails
 *
 * Verifies Design System compliance across frontend/src:
 * 1. No hardcoded hex colors outside src/styles/tokens.css
 * 2. No raw Unicode emojis in .vue files (use @lucide/vue icons)
 * 3. No undefined CSS custom properties in var(--*) references
 * 4. No Vue SFC exceeding 250 lines
 */

import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const SRC_DIR = path.resolve(__dirname, '../src');
const TOKENS_FILE = path.resolve(SRC_DIR, 'styles/tokens.css');
const MAX_SFC_LINES = 250;

const HEX_REGEX = /#[0-9a-fA-F]{3,8}\b/g;
const EMOJI_REGEX = /[\u2600-\u27BF]|[\uD83C-\uDBFF][\uDC00-\uDFFF]/u;
const VAR_DEF_REGEX = /(--[a-zA-Z0-9_-]+)\s*:/g;
const VAR_REF_REGEX = /var\(\s*(--[a-zA-Z0-9_-]+)/g;

function walk(dir, files = []) {
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      walk(full, files);
    } else if (entry.name.endsWith('.vue') || entry.name.endsWith('.css')) {
      files.push(full);
    }
  }
  return files;
}

const definedVars = new Set();
if (fs.existsSync(TOKENS_FILE)) {
  const tokenSrc = fs.readFileSync(TOKENS_FILE, 'utf8');
  for (const match of tokenSrc.matchAll(VAR_DEF_REGEX)) {
    definedVars.add(match[1]);
  }
}

const files = walk(SRC_DIR);
const violations = [];
let vueCount = 0;

for (const file of files) {
  const rel = path.relative(path.resolve(__dirname, '..'), file).replace(/\\/g, '/');
  const content = fs.readFileSync(file, 'utf8');
  const lines = content.split(/\r?\n/);
  const isTokens = path.resolve(file) === TOKENS_FILE;
  const isVue = file.endsWith('.vue');

  if (isVue) {
    vueCount++;
    if (lines.length > MAX_SFC_LINES) {
      violations.push(`[size] ${rel}: ${lines.length} lines (max ${MAX_SFC_LINES})`);
    }
  }

  lines.forEach((line, idx) => {
    const lineNum = idx + 1;

    if (!isTokens) {
      const hexMatches = line.match(HEX_REGEX);
      if (hexMatches) {
        violations.push(`[hex] ${rel}:${lineNum} hardcoded color(s): ${hexMatches.join(', ')}`);
      }
    }

    if (isVue && EMOJI_REGEX.test(line)) {
      violations.push(`[emoji] ${rel}:${lineNum} raw emoji found (use @lucide/vue)`);
    }

    for (const match of line.matchAll(VAR_REF_REGEX)) {
      const varName = match[1];
      if (!varName.startsWith('--reka-') && !definedVars.has(varName)) {
        violations.push(`[css-var] ${rel}:${lineNum} undefined CSS variable ${varName}`);
      }
    }
  });
}

if (violations.length > 0) {
  console.error(`\nUI guardrail check failed with ${violations.length} violation(s):\n`);
  for (const v of violations) {
    console.error(`  - ${v}`);
  }
  process.exit(1);
}

console.log(
  `UI guardrails passed (${vueCount} Vue SFCs checked: 0 hex outside tokens.css, 0 emojis, 0 undefined CSS vars, 0 SFCs > ${MAX_SFC_LINES} lines).`
);
