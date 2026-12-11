import { readFileSync } from "node:fs";
import path from "node:path";

import { expect, test } from "vitest";

import { at } from "./at";
import type { Replay } from "./replay";
import { askedBefore } from "./tools";

// A real published game in which professor played with tools.
const replay = JSON.parse(
  readFileSync(path.join(process.cwd(), "..", "replays", "2026-12-10-professor-tools-vs-greedy.json"), "utf8"),
) as Replay;

test("reads score_if with the move it was asked about and the cards it would capture", () => {
  const [first] = askedBefore(at(replay.decisions, 0));
  expect(first).toEqual({
    tool: "score_if",
    move: { action: "play", card: "02-junk-2" },
    captures: ["02-junk-2", "02-ribbon"],
    now: 0,
    after: 0,
  });
});

test("reads unseen_cards as the month and its unseen cards", () => {
  expect(askedBefore(at(replay.decisions, 8))).toContainEqual({ tool: "unseen_cards", month: 9, unseen: ["09-ribbon"] });
});

test("leaves out play_move, and the bot that asked nothing", () => {
  const all = replay.decisions.flatMap(askedBefore);
  expect(all).toHaveLength(11); // 5 score_if + 6 unseen_cards in this game
  expect(all.some((a) => a.tool === "other")).toBe(false);
  expect(replay.decisions.filter((d) => d.seat === 1).flatMap(askedBefore)).toEqual([]);
});
