/**
 * Reads semantic design tokens from CSS custom properties for ECharts styling.
 * Avoids hardcoded hex values outside src/styles/tokens.css.
 */

export interface ChartThemeColors {
  surfacePanel: string;
  surfaceElevated: string;
  borderSubtle: string;
  borderDefault: string;
  textPrimary: string;
  textSecondary: string;
  textMuted: string;
  accent: string;
  accentHover: string;
  info: string;
  success: string;
  warning: string;
  danger: string;
  fontSans: string;
  fontMono: string;
  palette: string[];
}

function readVar(styles: CSSStyleDeclaration, name: string, fallback: string): string {
  const val = styles.getPropertyValue(name).trim();
  return val || fallback;
}

export function getChartThemeColors(): ChartThemeColors {
  if (typeof window === 'undefined' || typeof document === 'undefined') {
    return {
      surfacePanel: 'transparent',
      surfaceElevated: 'transparent',
      borderSubtle: 'currentColor',
      borderDefault: 'currentColor',
      textPrimary: 'currentColor',
      textSecondary: 'currentColor',
      textMuted: 'currentColor',
      accent: 'currentColor',
      accentHover: 'currentColor',
      info: 'currentColor',
      success: 'currentColor',
      warning: 'currentColor',
      danger: 'currentColor',
      fontSans: 'sans-serif',
      fontMono: 'monospace',
      palette: [],
    };
  }

  const styles = getComputedStyle(document.documentElement);
  const accent = readVar(styles, '--color-accent', 'currentColor');
  const accentHover = readVar(styles, '--color-accent-hover', accent);
  const info = readVar(styles, '--color-info', accent);
  const infoText = readVar(styles, '--color-info-text', info);
  const success = readVar(styles, '--color-success', accent);
  const warning = readVar(styles, '--color-warning', accent);
  const warningText = readVar(styles, '--color-warning-text', warning);
  const danger = readVar(styles, '--color-danger', accent);
  const successText = readVar(styles, '--color-success-text', success);

  return {
    surfacePanel: readVar(styles, '--color-surface-panel', 'transparent'),
    surfaceElevated: readVar(styles, '--color-surface-elevated', 'transparent'),
    borderSubtle: readVar(styles, '--color-border-subtle', 'currentColor'),
    borderDefault: readVar(styles, '--color-border-default', 'currentColor'),
    textPrimary: readVar(styles, '--color-text-primary', 'currentColor'),
    textSecondary: readVar(styles, '--color-text-secondary', 'currentColor'),
    textMuted: readVar(styles, '--color-text-muted', 'currentColor'),
    accent,
    accentHover,
    info,
    success,
    warning,
    danger,
    fontSans: readVar(styles, '--font-sans', 'sans-serif'),
    fontMono: readVar(styles, '--font-mono', 'monospace'),
    palette: [accent, info, success, warning, danger, accentHover, infoText, successText, warningText],
  };
}
