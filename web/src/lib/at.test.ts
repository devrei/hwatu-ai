import { expect, test } from "vitest";

import { at } from "./at";

test("at returns the item, or throws for an index out of range", () => {
  expect(at(["a", "b"], 1)).toBe("b");
  expect(() => at(["a", "b"], 2)).toThrow("index 2 is outside 0..1");
  expect(() => at([], 0)).toThrow(RangeError);
});
