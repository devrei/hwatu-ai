import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { beforeAll, describe, expect, test } from "vitest";

import { at } from "@/lib/at";
import { cardName } from "@/lib/cards";
import { startEngine } from "@/test/engine";
import { renderIn } from "@/test/render";

import { PlayTerminal } from "./PlayTerminal";

beforeAll(async () => {
  // jsdom has no modal dialogs and no media queries; these do just enough.
  HTMLDialogElement.prototype.showModal = function (this: HTMLDialogElement) {
    this.open = true;
  };
  HTMLDialogElement.prototype.close = function (this: HTMLDialogElement) {
    this.open = false;
  };
  window.matchMedia = () => ({ matches: false }) as MediaQueryList;
  Element.prototype.scrollIntoView = () => {};
  await startEngine();
});

function type(command: string) {
  fireEvent.change(screen.getByRole("textbox", { name: "Command" }), { target: { value: command } });
  fireEvent.click(screen.getByRole("button", { name: "Run" }));
}

describe("PlayTerminal", () => {
  test("opens on a dealt game that can be played by tapping or typing", async () => {
    renderIn(<PlayTerminal />);
    fireEvent.click(screen.getByRole("button", { name: "Play a game" }));
    const dialog = screen.getByRole("dialog", { hidden: true }) as HTMLDialogElement;
    expect(dialog.open).toBe(true);

    const log = screen.getByRole("log", { hidden: true });
    await waitFor(() => expect(log.textContent).toMatch(/New game, seed \d+, against greedy/));

    const moves = within(screen.getByRole("group", { name: "Your moves", hidden: true }));
    fireEvent.click(at(moves.getAllByRole("button", { hidden: true }), 0));
    expect(log.textContent).toContain("hwatu> m1");
    expect(log.textContent).toContain("What happened:");

    type("card 8-bright");
    expect(log.textContent).toContain("08-bright (month 8 pampas, bright)");

    type("quit");
    expect(dialog.open).toBe(false);
  });

  test("draws the game as cards that play when tapped, never showing the bot's hand", async () => {
    renderIn(<PlayTerminal />);
    fireEvent.click(screen.getByRole("button", { name: "Play a game" }));
    const log = screen.getByRole("log", { hidden: true });
    await waitFor(() => expect(log.textContent).toMatch(/New game/));
    type("new 421362599"); // the hand holds both plums the table lacks; two plum junk lie on the table

    const name = (id: string) => cardName(id, "en");
    const hand = within(screen.getByRole("group", { name: "Your hand", hidden: true }));
    expect(hand.getAllByRole("img", { hidden: true })).toHaveLength(10);
    const tableZone = within(screen.getByRole("region", { name: "Table", hidden: true }));

    // Each choice shows its cards with their names under them, to learn by.
    const choices = screen.getByRole("group", { name: "Your moves", hidden: true });
    expect(choices.textContent).toContain(`m1${name("02-ribbon")}→${name("02-junk-2")}`);

    // The plum ribbon matches two table cards: pick it, then the card to take.
    fireEvent.click(hand.getByRole("button", { name: name("02-ribbon"), hidden: true }));
    expect(screen.getByText(/Two table cards match/)).toBeTruthy();
    // The two plum junk cards share a name (they are the same card); 02-junk-1 lies second.
    fireEvent.click(at(tableZone.getAllByRole("button", { name: name("02-junk-1"), hidden: true }), 1));
    expect(log.textContent).toContain("hwatu> m2");
    expect(log.textContent).toContain("you: capture 02-ribbon, 02-junk-1");

    // The flip, the cherry bright, matches both cherry junk: tap one to take.
    expect(screen.getByText(/The flipped card matches two/)).toBeTruthy();
    fireEvent.click(at(tableZone.getAllByRole("button", { name: name("03-junk-1"), hidden: true }), 0));
    expect(log.textContent).toContain("you: capture 03-bright, 03-junk-1");

    // Only the player's own cards and the open ones are drawn; the bot's hand is backs.
    const bot = within(screen.getByRole("region", { name: "The bot", hidden: true }));
    expect(bot.getByText("9 cards in hand")).toBeTruthy();
    const drawn = screen.getAllByRole("img", { hidden: true }).map((img) => img.getAttribute("alt"));
    const open = [...log.textContent!.matchAll(/\b\d\d-[a-z-]+\d?\b/g)].map((m) => name(m[0]));
    for (const alt of drawn) expect(open).toContain(alt);
  });

  test("speaks Korean around the engine's English", () => {
    renderIn(<PlayTerminal />, "ko");
    expect(screen.getByRole("button", { name: "한 판 하기" })).toBeTruthy();
  });

  test("limits terminal commands before they reach the engine", () => {
    renderIn(<PlayTerminal />);
    const command = screen.getByRole("textbox", { name: "Command", hidden: true }) as HTMLInputElement;
    expect(command.maxLength).toBe(256);
    fireEvent.change(command, { target: { value: "x".repeat(300) } });
    expect(command.value).toHaveLength(256);
  });
});
