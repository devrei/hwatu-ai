import { fireEvent, screen } from "@testing-library/react";
import { beforeAll, describe, expect, test } from "vitest";

import { startEngine } from "@/test/engine";
import { renderIn } from "@/test/render";

import { DeckExplorer } from "./DeckExplorer";

beforeAll(startEngine);

// The deck explorer's buttons, by the card each one shows.
const cardButton = (name: string) => screen.getByRole("button", { name });

describe("DeckExplorer", () => {
  test("counts each kind from the engine's own deck", async () => {
    renderIn(<DeckExplorer />);
    const group = await screen.findByRole("group", { name: "Show one kind" });
    const labels = [...group.querySelectorAll("button")].map((b) => b.textContent);
    expect(labels).toEqual(["All 48", "Brights 5", "Animals 9", "Ribbons 10", "Junk 24"]);
  });

  test("a filter dims the cards of other kinds", async () => {
    renderIn(<DeckExplorer />);
    fireEvent.click(await screen.findByRole("button", { name: /^Brights/ }));
    expect(cardButton("January bright").hasAttribute("data-dim")).toBe(false);
    expect(cardButton("January ribbon").hasAttribute("data-dim")).toBe(true);
  });

  test("choosing a card says what it is worth", async () => {
    renderIn(<DeckExplorer />);
    fireEvent.click(await screen.findByRole("button", { name: "December bright" }));
    const detail = screen.getByText(/The rain bright \(비광\) is weaker/);
    expect(detail).toBeTruthy();
  });

  test("links to the card's month when that month has a page", async () => {
    renderIn(<DeckExplorer />);
    fireEvent.click(await screen.findByRole("button", { name: "February animal" }));
    expect(screen.getByRole("link", { name: /More about February/ }).getAttribute("href")).toMatch(/^\/en\/months\/2\/?$/);
  });

  test("the last month links to its page too", async () => {
    renderIn(<DeckExplorer />);
    fireEvent.click(await screen.findByRole("button", { name: "December bright" }));
    expect(screen.getByRole("link", { name: /More about December/ }).getAttribute("href")).toMatch(/^\/en\/months\/12\/?$/);
  });
});
