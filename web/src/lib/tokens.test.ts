import { readFileSync } from "node:fs";
import path from "node:path";

import { expect, test } from "vitest";

import { contrast, PAIRS, parseTokens, THEMES } from "./tokens";

const css = readFileSync(path.join(process.cwd(), "src", "styles", "tokens.css"), "utf8");
const tokens = parseTokens(css);

test("contrast matches the WCAG formula at its ends", () => {
  expect(contrast("#000000", "#ffffff")).toBeCloseTo(21, 5);
  expect(contrast("#777777", "#777777")).toBe(1);
});

test("reads every theme's colours and the shared scale", () => {
  expect(tokens.themes.gold.bg).toBe("#0b0b0c");
  expect(tokens.themes.white.accent).toBe("#1f6b58");
  expect(tokens.shared["space-20"]).toBe("5rem");
  expect(tokens.shared["radius-pill"]).toBe("999px");
});

test("every theme keeps its readable pairs at 4.5:1 or more", () => {
  for (const theme of THEMES) {
    for (const [fg, bg] of PAIRS) {
      const ratio = contrast(tokens.themes[theme][fg], tokens.themes[theme][bg]);
      expect(ratio, `${theme}: ${fg} on ${bg}`).toBeGreaterThanOrEqual(4.5);
    }
  }
});
