import assert from "node:assert/strict";
import { readdirSync, readFileSync } from "node:fs";
import path from "node:path";
import { test } from "vitest";

import { HISTORY, MONTH_PAGES, MONTH_STORY, SOURCES, citedSources } from "./months.ts";

const messages = (loc: string) => JSON.parse(readFileSync(path.join(process.cwd(), "messages", `${loc}.json`), "utf8"));

// The kinds of card a month has, from the art files ("02-junk-1" → "junk",
// "11-double-junk" → "double-junk": it looks different, so it has its own line).
const monthKinds = (n: number) => {
  const dir = path.join(process.cwd(), "..", "assets", "cards", "small");
  const prefix = `${String(n).padStart(2, "0")}-`;
  const kinds = readdirSync(dir)
    .filter((f) => f.startsWith(prefix))
    .map((f) => f.slice(3, -5).replace(/-\d$/, ""));
  return [...new Set(kinds)];
};

test("every month page has its text in both languages", () => {
  for (const loc of ["en", "ko"]) {
    const m = messages(loc).months;
    for (const n of MONTH_PAGES) {
      const story = MONTH_STORY[n];
      assert.ok(story, `month ${n} has a story`);
      for (const p of story) assert.ok(m[n].story[p.key], `${loc} month ${n} ${p.key}`);
      for (const k of ["name", "flower", "korean", "lead", "storyTitle"]) assert.ok(m[n][k], `${loc} month ${n} ${k}`);
      // Every kind of card the month has needs its own line.
      for (const kind of monthKinds(n)) assert.ok(m[n].cards[kind], `${loc} month ${n} cards.${kind}`);
    }
    for (const p of HISTORY) assert.ok(m.history[p.key], `${loc} history ${p.key}`);
  }
});

test("every paragraph cites at least one known source", () => {
  for (const p of [...Object.values(MONTH_STORY).flat(), ...HISTORY]) {
    assert.ok(p.sources.length > 0, p.key);
    for (const s of p.sources) assert.ok(SOURCES[s], s);
  }
});

test("sources are numbered in the order they are first cited", () => {
  assert.deepEqual(citedSources([{ key: "a", sources: ["wikiHanafuda"] }, { key: "b", sources: ["encyHwatu", "wikiHanafuda"] }]), [
    "wikiHanafuda",
    "encyHwatu",
  ]);
});
