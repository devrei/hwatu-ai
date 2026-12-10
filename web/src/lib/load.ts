import "server-only";

import { readdirSync, readFileSync } from "node:fs";
import path from "node:path";

import { routing } from "@/i18n/routing";

import { MONTH_PAGES } from "./months";
import type { Replay } from "./replay";
import { parseTokens, type Tokens } from "./tokens";

// Replays are read from the repo's replays/ folder when the site is built,
// and written into each page: the static site needs no fetch at run time.
const DIR = path.join(process.cwd(), "..", "replays");

/** File names without ".json", newest first (they start with the date). */
export function replayIds(): string[] {
  return readdirSync(DIR)
    .filter((f) => f.endsWith(".json"))
    .map((f) => f.slice(0, -5))
    .sort()
    .reverse();
}

export function loadReplay(id: string): Replay {
  return JSON.parse(readFileSync(path.join(DIR, `${id}.json`), "utf8")) as Replay;
}

// The card art, read from the repo's assets when the site is built.
const CARDS = path.join(process.cwd(), "..", "assets", "cards", "small");

/** A month's card ids, as the art files name them: "01-bright", "01-junk-1"… */
export function monthCards(month: number): string[] {
  const prefix = `${String(month).padStart(2, "0")}-`;
  return readdirSync(CARDS)
    .filter((f) => f.startsWith(prefix) && f.endsWith(".webp"))
    .map((f) => f.slice(0, -5))
    .sort();
}

/** The design tokens as the site uses them, read from the stylesheet itself. */
export function loadTokens(): Tokens {
  return parseTokens(readFileSync(path.join(process.cwd(), "src", "styles", "tokens.css"), "utf8"));
}

// Every static page is built once per language. A page and its share image
// list the same addresses, so both take them from here.

/** { locale, id } for every replay in every language. */
export function replayParams() {
  return routing.locales.flatMap((locale) => replayIds().map((id) => ({ locale, id })));
}

/** { locale, month } for every month page in every language. */
export function monthParams() {
  return routing.locales.flatMap((locale) => MONTH_PAGES.map((month) => ({ locale, month: String(month) })));
}
