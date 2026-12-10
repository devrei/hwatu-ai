// Reads the design tokens from src/styles/tokens.css, so the design system
// page shows the values the site really uses, and computes contrast ratios.

export const THEMES = ["gold", "jade", "white"] as const;
export type Theme = (typeof THEMES)[number];

export type Tokens = { themes: Record<Theme, Record<string, string>>; shared: Record<string, string> };

/** "--bg: #0b0b0c;" lines, block by block: each theme's own, and the shared :root block. */
export function parseTokens(css: string): Tokens {
  const themes = { gold: {}, jade: {}, white: {} } as Record<Theme, Record<string, string>>;
  const shared: Record<string, string> = {};
  const clean = css.replace(/\/\*[\s\S]*?\*\//g, "");
  for (const [, selector, body] of clean.matchAll(/([^{}]+)\{([^}]*)\}/g)) {
    const vars: Record<string, string> = {};
    for (const [, name, value] of body.matchAll(/--([\w-]+):\s*([^;]+);/g)) vars[name] = value.trim();
    const theme = THEMES.find((t) => selector.includes(`[data-theme="${t}"]`));
    Object.assign(theme ? themes[theme] : shared, vars);
  }
  return { themes, shared };
}

/** WCAG relative luminance of a #rrggbb colour. */
function luminance(hex: string): number {
  const [r, g, b] = [1, 3, 5].map((i) => {
    const c = parseInt(hex.slice(i, i + 2), 16) / 255;
    return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

/** WCAG contrast ratio between two #rrggbb colours, from 1 to 21. */
export function contrast(a: string, b: string): number {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (hi + 0.05) / (lo + 0.05);
}

/** The pairs every theme promises to keep readable: text on its backgrounds, and text on the accents. */
export const PAIRS: [fg: string, bg: string][] = [
  ["text", "bg"],
  ["text", "surface"],
  ["text", "table"],
  ["muted", "bg"],
  ["muted", "surface"],
  ["muted", "table"],
  ["on-accent", "accent"],
  ["on-accent-2", "accent-2"],
];
