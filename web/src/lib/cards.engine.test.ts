import { beforeAll, expect, test } from "vitest";

import { startEngine } from "@/test/engine";

import { RAIN_BRIGHT, SWING_ANIMAL } from "./cards";
import { loadEngine } from "./engine";

beforeAll(startEngine);

// The month pages are built without the engine, so they name these two
// cards by id; the engine's deck must agree.
test("the special cards named in cards.ts are the engine's", async () => {
  const deck = (await loadEngine()).deck();
  expect(deck.filter((c) => c.rain).map((c) => c.id)).toEqual([RAIN_BRIGHT]);
  expect(deck.filter((c) => c.swing).map((c) => c.id)).toEqual([SWING_ANIMAL]);
});
