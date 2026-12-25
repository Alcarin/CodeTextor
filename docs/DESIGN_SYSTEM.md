# CodeTextor Design System

This document defines the visual language, semantic tokens, UI primitives, and architectural guardrails for the CodeTextor desktop frontend (`Vue 3` + `Vite 5` + `TypeScript`).

## 1. Stack & Principles

- **Styling:** Tailwind CSS v4 (`@tailwindcss/vite`) with CSS-first `@theme` tokens in [tokens.css](../frontend/src/styles/tokens.css).
- **Accessible Primitives:** [Reka UI](https://reka-ui.com/) wrapped into composable, styled components under `frontend/src/components/ui/`.
- **Variant Composition:** `class-variance-authority` (`cva`) + `cn()` helper ([cn.ts](../frontend/src/lib/cn.ts)) powered by `clsx` + `tailwind-merge`.
- **Icons:** `@lucide/vue` SVG icons (tree-shaken, crisp across Windows/macOS/Linux).
- **Functional Utilities:** `@vueuse/core` (`useStorage`, `useDebounceFn`, `useClipboard`, `onKeyStroke`) and `vue-sonner` for toast notifications.

### Core Rules
1. **No hardcoded hex colors** in Vue SFCs or feature CSS. Always use semantic token classes (`bg-surface-panel`, `text-text-secondary`, `border-border-default`, `bg-accent`, etc.).
2. **No raw Unicode emojis as UI icons.** Import vector icons from `@lucide/vue`.
3. **Composition over configuration.** Prefer slots (`#header`, `#default`, `#footer`) over deeply nested prop bags.
4. **Modularity (< 250 lines per file).** Views orchestrate layout and delegate state to composables (`src/composables/use*.ts`) and domain sections to sub-components.
5. **Accessibility (WCAG 2.1 AA).** Every interactive element must be keyboard-accessible, carry a visible `:focus-visible` ring, and never communicate status through color alone (pair icon + label).

---

## 2. Semantic Color Tokens

Defined in [frontend/src/styles/tokens.css](../frontend/src/styles/tokens.css) and exposed as Tailwind utility classes.

### Surfaces
| Token | Tailwind Class Example | Role |
|---|---|---|
| `--color-surface-canvas` | `bg-surface-canvas` | Deepest midnight-slate canvas (`#0f1219`) |
| `--color-surface-sidebar` | `bg-surface-sidebar` | Navigation bar & secondary panes (`#141923`) |
| `--color-surface-panel` | `bg-surface-panel` | Primary cards, views, panels (`#19202e`) |
| `--color-surface-elevated` | `bg-surface-elevated` | Modals, popovers, dropdowns, hovered rows (`#212a3b`) |
| `--color-surface-input` | `bg-surface-input` | Text inputs, textareas, code blocks (`#111620`) |
| `--color-surface-subtle` | `bg-surface-subtle` | Secondary buttons, neutral badges, active pills (`#263146`) |

### Borders
| Token | Tailwind Class Example | Role |
|---|---|---|
| `--color-border-subtle` | `border-border-subtle` | Hairline dividers and subtle card outlines |
| `--color-border-default` | `border-border-default` | Standard borders on inputs, panels, tables |
| `--color-border-strong` | `border-border-strong` | Emphasized hover borders and active split handles |

### Text Hierarchy
| Token | Tailwind Class Example | Role |
|---|---|---|
| `--color-text-primary` | `text-text-primary` | Primary headings, labels, body copy (≥ 14:1 contrast) |
| `--color-text-secondary` | `text-text-secondary` | Supporting copy, table metadata (≥ 7:1 contrast) |
| `--color-text-muted` | `text-text-muted` | Placeholders, timestamps, disabled hints (≥ 4.6:1 contrast) |
| `--color-text-inverse` | `text-text-inverse` | Text on solid accent/status fills |

### Accent & Status
| Group | Tokens | Usage |
|---|---|---|
| **Accent** | `accent`, `accent-hover`, `accent-active`, `accent-subtle`, `accent-border` | Primary CTAs, active nav items, focus rings |
| **Success** | `success`, `success-hover`, `success-subtle`, `success-text` | Indexed status, healthy server, confirmation |
| **Warning** | `warning`, `warning-subtle`, `warning-text` | Partial index, unsaved state, caution notices |
| **Danger** | `danger`, `danger-hover`, `danger-subtle`, `danger-text` | Destructive actions, errors, failed jobs |
| **Info** | `info`, `info-subtle`, `info-text` | Neutral highlights, active indexing notices |

---

## 3. Typography, Spacing & Radius

- **Fonts:** `--font-sans` (bundled `Nunito` + system UI stack) for interface text; `--font-mono` for file paths, code chunks, AST symbols, and CLI snippets.
- **Type Scale:**
  - Page title (`h1`): `text-xl font-semibold tracking-tight`
  - Section title (`h2`): `text-base font-semibold`
  - Subsection / Card title (`h3`): `text-sm font-semibold`
  - Body: `text-sm`
  - Metadata / helper: `text-xs text-text-secondary`
- **Spacing Scale:** Standard Tailwind 4px grid (`gap-1` = 4px, `gap-2` = 8px, `gap-3` = 12px, `gap-4` = 16px, `p-4` = 16px, `p-6` = 24px). Avoid arbitrary pixel values (`p-[13px]`).
- **Corner Radii:** `rounded-xs` (4px) for badges/code, `rounded-sm` (6px) for buttons/inputs, `rounded-md` (8px) for cards/panels, `rounded-lg` (12px) for modals, `rounded-full` for pills/avatars.

---

## 4. UI Primitives Catalog (`frontend/src/components/ui/`)

All views compose from the centralized primitives exported by [index.ts](../frontend/src/components/ui/index.ts):

- **Actions & Surfaces:** `UiButton`, `UiBadge`, `UiCard`, `UiSpinner`
- **Forms:** `UiInput`, `UiTextarea`, `UiSelect`, `UiSwitch`, `UiFormField`
- **Overlays & Feedback:** `UiModal`, `UiConfirmDialog`, `UiEmptyState`, `UiAlert`, global `<Toaster />` (`vue-sonner`)
- **Layout & Data:** `UiSplitPane`, `UiTabs`, `UiTooltip`, `UiProgressBar`

---

## 5. Quality Verification & Guardrails

Before merging frontend changes, run from `frontend/`:

```bash
npm run lint:ui
npm run type-check
npm run test:unit
npm run build
```

`npm run lint:ui` and `src/tests/designSystemGuardrails.test.js` (executed automatically with `npm test`) enforce:
- Zero hardcoded hex or `rgb()`/`hsl()` colors outside `src/styles/tokens.css`
- Zero raw Unicode emojis in `.vue` files
- Zero undefined `var(--*)` CSS custom properties
- Zero Vue SFCs exceeding 250 lines
- Zero `<style>` blocks, legacy `.btn-*`/`.modal-*` classes, or raw `<dialog>` outside `src/components/ui/`
