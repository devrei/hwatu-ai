import { readFileSync } from "node:fs";
import path from "node:path";

import { fireEvent, screen } from "@testing-library/react";
import { describe, expect, test } from "vitest";

import type { Replay } from "@/lib/replay";
import { renderIn } from "@/test/render";

import { MovePanel } from "./MovePanel";

const load = (id: string) =>
  JSON.parse(readFileSync(path.join(process.cwd(), "..", "replays", `${id}.json`), "utf8")) as Replay;
const withTools = load("2026-12-10-professor-tools-vs-greedy");
const names: [string, string] = ["professor", "greedy"];

describe("MovePanel", () => {
  test("the chat shows every turn so far, newest last", () => {
    renderIn(<MovePanel replay={withTools} step={3} names={names} />);
    // The chat's own messages: the opening line, then one per turn.
    const messages = [...document.querySelectorAll("ol > li")].slice(1);
    expect(messages.map((m) => m.firstChild?.textContent)).toEqual(["professor", "greedy", "professor"]);
    // The name is above each message, so the message itself leaves it out.
    expect(screen.getByText("Plays the July ribbon.")).toBeTruthy();
  });

  test("a turn's tools sit under its message: what was asked, and the answer", () => {
    renderIn(<MovePanel replay={withTools} step={1} names={names} />);
    expect(screen.getByText("Used 1 tool")).toBeTruthy();
    expect(screen.getByText("Score if: February junk")).toBeTruthy();
    expect(screen.getByText(/Captures February junk, February ribbon\. Score 0 now, 0 after/)).toBeTruthy();
  });

  test("names the month and its unseen cards, in Korean too", () => {
    renderIn(<MovePanel replay={withTools} step={9} names={names} />, "ko");
    expect(screen.getByText("아직 안 나온 카드: 9월")).toBeTruthy();
    expect(screen.getByText(/→ 9월 띠/)).toBeTruthy();
  });

  test("in Spanish, the card follows \"la carta\" and the tools are named", () => {
    renderIn(<MovePanel replay={withTools} step={3} names={names} />, "es-MX");
    expect(screen.getByText("Juega la carta listón de julio.")).toBeTruthy();
    expect(screen.getAllByText(/^Usó \d+ herramientas?$/).length).toBeGreaterThan(0);
  });

  test("no tools line when none were used", () => {
    renderIn(<MovePanel replay={load("2026-12-10-gogo-vs-imo")} step={4} names={["gogo", "imo"]} />);
    expect(screen.queryByText(/Used \d+ tools?/)).toBeNull();
  });

  test("this-move view shows one move in detail", () => {
    renderIn(<MovePanel replay={withTools} step={1} names={names} />);
    fireEvent.click(screen.getByRole("button", { name: "This move" }));
    expect(screen.getByRole("button", { name: "This move" }).getAttribute("aria-pressed")).toBe("true");
    expect(screen.getByText("professor said:")).toBeTruthy();
    expect(screen.queryByText("Used 1 tool")).toBeNull();
  });

  test("screen readers hear the newest move from one live region, in either view", () => {
    renderIn(<MovePanel replay={withTools} step={3} names={names} />);
    const live = document.querySelectorAll("[aria-live]");
    expect(live).toHaveLength(1);
    expect(live[0]?.textContent).toBe("professor plays the July ribbon.");
    fireEvent.click(screen.getByRole("button", { name: "This move" }));
    expect(document.querySelectorAll("[aria-live]")).toHaveLength(1);
  });
});
