import { readFileSync } from "node:fs";
import path from "node:path";

import { fireEvent, screen } from "@testing-library/react";
import { act } from "react";
import { describe, expect, test, vi } from "vitest";

import type { Replay } from "@/lib/replay";
import { renderIn } from "@/test/render";

import { ReplayViewer } from "./ReplayViewer";

// A real published game, the same file the site shows.
const ID = "2026-12-10-gogo-vs-imo";
const replay = JSON.parse(readFileSync(path.join(process.cwd(), "..", "replays", `${ID}.json`), "utf8")) as Replay;
const total = replay.frames.length - 1;

// The slider keeps one name ("Move") and says where it is in its value text.
const position = () => screen.getByRole("slider", { name: "Move" }).getAttribute("aria-valuetext");

describe("ReplayViewer", () => {
  test("starts at the deal and steps with the buttons", () => {
    renderIn(<ReplayViewer replay={replay} id={ID} />);
    expect(position()).toBe(`Move 0 of ${total}`);
    fireEvent.click(screen.getByRole("button", { name: "Next move" }));
    fireEvent.click(screen.getByRole("button", { name: "Next move" }));
    expect(position()).toBe(`Move 2 of ${total}`);
    fireEvent.click(screen.getByRole("button", { name: "End" }));
    expect(position()).toBe(`Move ${total} of ${total}`);
    expect(screen.getByRole("button", { name: "Next move" }).hasAttribute("disabled")).toBe(true);
  });

  test("labels the game as a recorded run with its model and date", () => {
    renderIn(<ReplayViewer replay={replay} id={ID} />);
    expect(screen.getByText(`Recorded run · gpt-oss:20b · ${replay.recorded.slice(0, 10)}`)).toBeTruthy();
  });

  test("on its own page, the arrow keys work anywhere", () => {
    renderIn(<ReplayViewer replay={replay} id={ID} />);
    fireEvent.keyDown(document.body, { key: "ArrowRight" });
    expect(position()).toBe(`Move 1 of ${total}`);
  });

  test("embedded, the arrow keys work only inside the player", () => {
    renderIn(<ReplayViewer replay={replay} id={ID} embedded />);
    fireEvent.keyDown(document.body, { key: "ArrowRight" });
    expect(position()).toBe(`Move 0 of ${total}`);
    fireEvent.keyDown(screen.getByRole("region", { name: "gogo vs imo" }), { key: "ArrowRight" });
    expect(position()).toBe(`Move 1 of ${total}`);
  });

  test("arrows still step while a button has focus", () => {
    renderIn(<ReplayViewer replay={replay} id={ID} embedded />);
    fireEvent.keyDown(screen.getByRole("button", { name: "Next move" }), { key: "ArrowRight" });
    expect(position()).toBe(`Move 1 of ${total}`);
  });

  test("speed sets how fast auto-play moves: 1× is a move every 1.6 s, 4× every 0.4 s", () => {
    vi.useFakeTimers();
    try {
      renderIn(<ReplayViewer replay={replay} id={ID} />);
      fireEvent.click(screen.getByRole("button", { name: "Play" }));
      act(() => vi.advanceTimersByTime(1600));
      expect(position()).toBe(`Move 1 of ${total}`);
      fireEvent.click(screen.getByRole("button", { name: "4×" }));
      expect(screen.getByRole("button", { name: "4×" }).getAttribute("aria-pressed")).toBe("true");
      act(() => vi.advanceTimersByTime(400));
      expect(position()).toBe(`Move 2 of ${total}`);
      act(() => vi.advanceTimersByTime(400));
      expect(position()).toBe(`Move 3 of ${total}`);
    } finally {
      vi.useRealTimers();
    }
  });

  test("on its own page, it leads back to all games", () => {
    renderIn(<ReplayViewer replay={replay} id={ID} />);
    expect(screen.getByRole("link", { name: /All games/ }).getAttribute("href")).toMatch(/^\/en\/games\/?$/);
  });

  test("embedded, it links to the full page instead of back", () => {
    renderIn(<ReplayViewer replay={replay} id={ID} embedded />);
    expect(screen.getByRole("link", { name: /Open the full page/ }).getAttribute("href")).toMatch(new RegExp(`^/en/replays/${ID}/?$`));
    expect(screen.queryByRole("link", { name: /All games/ })).toBeNull();
  });

  test("space on the lobby's summary opens it, and does not start playback", () => {
    renderIn(<ReplayViewer replay={replay} id={ID} />);
    const summary = document.querySelector("summary");
    expect(summary).toBeTruthy();
    fireEvent.keyDown(summary!, { key: " " });
    expect(screen.getByRole("button", { name: "Play" })).toBeTruthy();
  });

  test("space at the last move plays again from the deal, like the button", () => {
    renderIn(<ReplayViewer replay={replay} id={ID} />);
    fireEvent.click(screen.getByRole("button", { name: "End" }));
    fireEvent.keyDown(document.body, { key: " " });
    expect(position()).toBe(`Move 0 of ${total}`);
    expect(screen.getByRole("button", { name: "Pause" })).toBeTruthy();
  });
});
