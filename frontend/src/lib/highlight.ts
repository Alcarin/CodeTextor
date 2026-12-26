import hljs from 'highlight.js/lib/core';
import type { LanguageFn } from 'highlight.js';

const EXTENSION_LANGUAGE_MAP: Record<string, string> = {
  ts: 'typescript',
  tsx: 'typescript',
  mts: 'typescript',
  cts: 'typescript',
  js: 'javascript',
  jsx: 'javascript',
  mjs: 'javascript',
  cjs: 'javascript',
  vue: 'xml',
  html: 'xml',
  htm: 'xml',
  svg: 'xml',
  xml: 'xml',
  css: 'css',
  scss: 'scss',
  go: 'go',
  py: 'python',
  rs: 'rust',
  java: 'java',
  kt: 'kotlin',
  c: 'c',
  h: 'c',
  cpp: 'cpp',
  cc: 'cpp',
  hpp: 'cpp',
  cs: 'csharp',
  php: 'php',
  rb: 'ruby',
  swift: 'swift',
  sql: 'sql',
  json: 'json',
  yaml: 'yaml',
  yml: 'yaml',
  toml: 'ini',
  md: 'markdown',
  sh: 'bash',
  bash: 'bash',
  ps1: 'powershell',
};

const LANGUAGE_LOADERS: Record<string, () => Promise<{ default: LanguageFn }>> = {
  typescript: () => import('highlight.js/lib/languages/typescript'),
  javascript: () => import('highlight.js/lib/languages/javascript'),
  xml: () => import('highlight.js/lib/languages/xml'),
  css: () => import('highlight.js/lib/languages/css'),
  scss: () => import('highlight.js/lib/languages/scss'),
  go: () => import('highlight.js/lib/languages/go'),
  python: () => import('highlight.js/lib/languages/python'),
  rust: () => import('highlight.js/lib/languages/rust'),
  java: () => import('highlight.js/lib/languages/java'),
  kotlin: () => import('highlight.js/lib/languages/kotlin'),
  c: () => import('highlight.js/lib/languages/c'),
  cpp: () => import('highlight.js/lib/languages/cpp'),
  csharp: () => import('highlight.js/lib/languages/csharp'),
  php: () => import('highlight.js/lib/languages/php'),
  ruby: () => import('highlight.js/lib/languages/ruby'),
  swift: () => import('highlight.js/lib/languages/swift'),
  sql: () => import('highlight.js/lib/languages/sql'),
  json: () => import('highlight.js/lib/languages/json'),
  yaml: () => import('highlight.js/lib/languages/yaml'),
  ini: () => import('highlight.js/lib/languages/ini'),
  markdown: () => import('highlight.js/lib/languages/markdown'),
  bash: () => import('highlight.js/lib/languages/bash'),
  powershell: () => import('highlight.js/lib/languages/powershell'),
};

const pendingLoads = new Map<string, Promise<boolean>>();

export function escapeHtml(text: string): string {
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;');
}

export function resolveHighlightLanguage(language?: string, filePath?: string): string | undefined {
  if (language) {
    const normalized = language.toLowerCase().trim();
    if (LANGUAGE_LOADERS[normalized]) return normalized;
    const mapped = EXTENSION_LANGUAGE_MAP[normalized];
    if (mapped && LANGUAGE_LOADERS[mapped]) return mapped;
  }

  if (filePath) {
    const ext = filePath.split('.').pop()?.toLowerCase() ?? '';
    const mapped = EXTENSION_LANGUAGE_MAP[ext];
    if (mapped && LANGUAGE_LOADERS[mapped]) return mapped;
  }

  return undefined;
}

export async function ensureHighlightLanguage(lang: string): Promise<boolean> {
  if (hljs.getLanguage(lang)) return true;
  const existing = pendingLoads.get(lang);
  if (existing) return existing;

  const loader = LANGUAGE_LOADERS[lang];
  if (!loader) return false;

  const promise = loader()
    .then((mod) => {
      if (!hljs.getLanguage(lang)) hljs.registerLanguage(lang, mod.default);
      return true;
    })
    .catch(() => false)
    .finally(() => {
      pendingLoads.delete(lang);
    });

  pendingLoads.set(lang, promise);
  return promise;
}

/**
 * Splits highlight.js HTML output into standalone per-line HTML strings,
 * properly closing and reopening open <span> tags across line breaks.
 */
function splitHtmlLines(html: string): string[] {
  const rawLines = html.split('\n');
  const openTags: string[] = [];

  return rawLines.map((line) => {
    const prefix = openTags.join('');
    const tagRegex = /<span[^>]*>|<\/span>/g;
    let match: RegExpExecArray | null;
    while ((match = tagRegex.exec(line)) !== null) {
      if (match[0] === '</span>') {
        openTags.pop();
      } else {
        openTags.push(match[0]);
      }
    }
    const suffix = '</span>'.repeat(openTags.length);
    return `${prefix}${line}${suffix}`;
  });
}

export function highlightCodeLinesSync(
  code: string,
  language?: string,
  filePath?: string
): string[] {
  if (!code) return [];
  const resolved = resolveHighlightLanguage(language, filePath);
  if (!resolved || !hljs.getLanguage(resolved)) {
    return escapeHtml(code).split('\n');
  }
  try {
    const highlighted = hljs.highlight(code, { language: resolved, ignoreIllegals: true }).value;
    return splitHtmlLines(highlighted);
  } catch {
    return escapeHtml(code).split('\n');
  }
}

export async function highlightCodeLinesAsync(
  code: string,
  language?: string,
  filePath?: string
): Promise<string[]> {
  if (!code) return [];
  const resolved = resolveHighlightLanguage(language, filePath);
  if (resolved) {
    await ensureHighlightLanguage(resolved);
  }
  return highlightCodeLinesSync(code, language, filePath);
}
