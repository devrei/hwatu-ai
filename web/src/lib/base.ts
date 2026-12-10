// On GitHub Pages the site lives under /<repo-name>/. Next.js adds that base
// path to its own links and router; anything else (plain <a>, images loaded by
// URL, the engine file, icons) adds it here. next.config.ts sets it.
export const BASE_PATH = process.env.NEXT_PUBLIC_BASE_PATH ?? "";

/** "/en/" → "/hwatu-ai/en/" on GitHub Pages, "/en/" elsewhere. */
export function withBase(path: string): string {
  return `${BASE_PATH}${path}`;
}
