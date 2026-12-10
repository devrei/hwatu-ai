import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { test } from "vitest";

import { cardName, groupPile, parseCard, sortByKind } from "./cards.ts";
import { modelOf, reached, replayFacts, shortName } from "./replay.ts";

test("card names in English, Korean and Spanish", () => {
  assert.equal(cardName("08-animal", "en"), "August animal");
  assert.equal(cardName("11-double-junk", "ko"), "11월 쌍피");
  assert.equal(cardName("02-junk-1", "en"), "February junk");
  assert.equal(cardName("11-double-junk", "es-MX"), "basura doble de noviembre");
  assert.equal(cardName("05-ribbon", "es-MX"), "listón de mayo");
  assert.deepEqual(parseCard("12-bright"), { month: 12, kind: "bright" });
});

test("piles are grouped by kind, double junk with junk", () => {
  const g = groupPile(["01-bright", "02-junk-1", "11-double-junk", "05-ribbon"]);
  assert.deepEqual(g, { bright: ["01-bright"], animal: [], ribbon: ["05-ribbon"], junk: ["02-junk-1", "11-double-junk"] });
});

test("seat names and models", () => {
  assert.equal(shortName("gogo (v2, gpt-oss:20b)"), "gogo");
  assert.equal(modelOf("gogo (v2, gpt-oss:20b)"), "gpt-oss:20b");
  assert.equal(modelOf("professor (v2, gpt-oss:20b, tools)"), "gpt-oss:20b");
  assert.equal(modelOf("halmeoni (gpt-oss:20b)"), "gpt-oss:20b");
  assert.equal(modelOf("greedy"), "");
  assert.equal(shortName("greedy"), "greedy");
});

test("lines appear once their moment has started, result lines at the end", () => {
  const frame = { eventSeq: 31 } as Parameters<typeof reached>[1];
  assert.equal(reached(0, frame, false), true); // before the game
  assert.equal(reached(30, frame, false), true);
  assert.equal(reached(31, frame, false), false);
  assert.equal(reached(65, frame, true), true);
});

test("a replay's facts: short names, winner, points, model and day", () => {
  const r = JSON.parse(readFileSync(join(process.cwd(), "..", "replays", "2026-12-10-gogo-vs-imo.json"), "utf8"));
  assert.deepEqual(replayFacts(r), { names: ["gogo", "imo"], winner: "imo", points: 16, model: "gpt-oss:20b", date: "2026-12-10" });
  assert.equal(replayFacts({ ...r, result: { ...r.result, winner: -1 } }).winner, null);
});

test("cards sort brights first and junk last, without changing the input", () => {
  const ids = ["01-junk-1", "01-ribbon", "11-double-junk", "01-bright"];
  assert.deepEqual(sortByKind(ids), ["01-bright", "01-ribbon", "11-double-junk", "01-junk-1"]);
  assert.equal(ids[0], "01-junk-1");
});
