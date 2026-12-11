import assert from "node:assert/strict";
import { test } from "vitest";

import { at } from "./at.ts";
import { narrate } from "./narrate.ts";
import type { EventKind, GameEvent, Seat } from "./replay.ts";

const ev = (turn: number, player: Seat, kind: EventKind, cards?: string[]): GameEvent =>
  cards ? { turn, player, kind, cards } : { turn, player, kind };

test("a matched play captures; an unmatched flip stays", () => {
  const steps = narrate(
    [ev(1, 0, "play", ["03-ribbon"]), ev(1, 0, "flip", ["07-junk-1"]), ev(1, 0, "capture", ["03-ribbon", "03-bright"])],
    0,
  );
  assert.deepEqual(
    steps.map((s) => s.key),
    ["play", "flipStays", "capture"],
  );
  assert.equal(at(steps, 0).who, "you");
});

test("the opponent's moves are theirs, and a missed play stays", () => {
  const steps = narrate([ev(2, 1, "play", ["05-junk-1"]), ev(2, 1, "flip", ["09-junk-1"]), ev(2, 1, "capture", ["09-junk-1", "09-animal"])], 0);
  assert.deepEqual(
    steps.map((s) => `${s.who} ${s.key}`),
    ["them playStays", "them flip", "them capture"],
  );
});

test("ppeok: nothing stays alone, and a waiting flip is a choice", () => {
  const ppeok = narrate([ev(3, 0, "play", ["04-junk-1"]), ev(3, 0, "flip", ["04-junk-2"]), ev(3, 0, "ppeok")], 0);
  assert.deepEqual(
    ppeok.map((s) => s.key),
    ["play", "flip", "ppeok"],
  );
  const waiting = narrate([ev(4, 0, "play", ["06-junk-1"]), ev(4, 0, "flip", ["02-junk-1"])], 0, "02-junk-1");
  assert.equal(at(waiting, 1).key, "flipChoice");
});
