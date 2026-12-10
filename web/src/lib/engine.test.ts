import assert from "node:assert/strict";
import { test } from "node:test";

import { parse } from "./engine.ts";

test("parse returns values and throws engine errors", () => {
  assert.deepEqual(parse<number[]>("[1,2]"), [1, 2]);
  assert.equal(parse<{ total: number }>('{"total":2}').total, 2);
  assert.throws(() => parse('{"error":"card \\"x\\" named twice"}'), /named twice/);
});
