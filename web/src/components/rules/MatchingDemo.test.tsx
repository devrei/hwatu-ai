import { fireEvent, screen } from "@testing-library/react";
import { beforeAll, describe, expect, test } from "vitest";

import { startEngine } from "@/test/engine";
import { renderIn } from "@/test/render";

import { MatchingDemo } from "./MatchingDemo";

beforeAll(startEngine);

// Hand cards are the toggle buttons; the first one the engine allows.
const handCards = () => screen.getAllByRole("button", { pressed: false }).concat(screen.queryAllByRole("button", { pressed: true }));
const firstPlayable = () => handCards().find((b) => !b.hasAttribute("disabled"))!;

describe("MatchingDemo (a real game against the greedy bot)", () => {
  test("deals ten cards and waits for the first play", async () => {
    renderIn(<MatchingDemo />);
    expect(await screen.findByText("Play a card from your hand.")).toBeTruthy();
    expect(handCards()).toHaveLength(10);
  });

  test("playing a card shows what happened and leaves nine in hand", async () => {
    renderIn(<MatchingDemo />);
    await screen.findByText("Play a card from your hand.");
    fireEvent.click(firstPlayable());
    // With two matching table cards the engine asks which to take.
    const choose = screen.queryByText(/choose which to take/);
    if (choose) fireEvent.click(screen.getAllByRole("button").find((b) => !b.hasAttribute("aria-pressed") && b.querySelector("img"))!);
    expect(screen.queryByText("Play a card from your hand.")).toBeNull();
    expect(screen.getAllByText(/played/).length).toBeGreaterThan(0);
    expect(handCards()).toHaveLength(9);
  });

  test("deal again starts a fresh game", async () => {
    renderIn(<MatchingDemo />);
    await screen.findByText("Play a card from your hand.");
    fireEvent.click(firstPlayable());
    fireEvent.click(screen.getByRole("button", { name: "Deal again" }));
    expect(await screen.findByText("Play a card from your hand.")).toBeTruthy();
    expect(handCards()).toHaveLength(10);
  });
});
