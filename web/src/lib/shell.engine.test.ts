import { beforeAll, expect, test } from "vitest";

import { startEngine } from "@/test/engine";

import { at } from "./at";
import { loadEngine } from "./engine";

beforeAll(startEngine);

// The Go shell is tested in engine/shell; this checks the page reaches it.
test("a shell session deals, plays and looks things up", async () => {
  const shell = (await loadEngine()).newShell();
  const dealt = shell.run("new 421362599");
  expect(dealt.text).toContain("seed 421362599");
  expect(dealt.moves[0]).toMatchObject({ id: "m1", label: "02-ribbon → 02-junk-2", move: { card: "02-ribbon" } });
  expect(dealt.view?.hand).toHaveLength(10);

  const played = shell.run(at(dealt.moves, 0).id);
  expect(played.text).toMatch(/^What happened:\n {2}you: play 02-ribbon/);

  expect(shell.run("card 8-bright").text).toContain("this game:  your hand");
  expect(shell.run("dance")).toMatchObject({ error: true });
  expect(shell.run("quit")).toMatchObject({ quit: true });
  shell.end();
});
