import { readFileSync } from "node:fs";
import { join } from "node:path";

import { describe, expect, test } from "vitest";

import { forecastsAt, movedAt, type Replay } from "./replay";

const replay = JSON.parse(
  readFileSync(join(process.cwd(), "..", "replays", "2026-12-10-gogo-vs-imo.json"), "utf8"),
) as Replay;
const last = replay.frames.length - 1;

describe("movedAt", () => {
  test("the deal moves no cards", () => {
    expect(movedAt(replay, 0).size).toBe(0);
  });

  test("a step lights the cards its events name: played, flipped and captured", () => {
    expect([...movedAt(replay, 1)].sort()).toEqual(["02-animal", "02-junk-1", "06-junk-1", "06-ribbon"]);
  });
});

describe("forecastsAt", () => {
  test("before any go call, the forecasts made before the game", () => {
    const f = forecastsAt(replay, 0);
    expect(f.turn).toBeNull();
    expect(f.predictions.length).toBeGreaterThan(0);
    expect(f.predictions.every((p) => p.eventSeq === 0)).toBe(true);
  });

  test("after a go call, the forecasts made then, with its turn", () => {
    const step = replay.frames.findIndex((fr) => fr.eventSeq > 27);
    expect(forecastsAt(replay, step).turn).toBe(9);
    expect(forecastsAt(replay, step - 1).turn).toBeNull();
  });

  test("at the end, the forecasts after the last go call", () => {
    expect(forecastsAt(replay, last).turn).toBe(17);
  });
});
