import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { beforeAll, describe, expect, test } from "vitest";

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
    fireEvent.click(moves.getAllByRole("button", { hidden: true })[0]);
    expect(log.textContent).toContain("hwatu> m1");
    expect(log.textContent).toContain("What happened:");

    type("card 8-bright");
    expect(log.textContent).toContain("08-bright (month 8 pampas, bright)");

    type("quit");
    expect(dialog.open).toBe(false);
  });

  test("speaks Korean around the engine's English", () => {
    renderIn(<PlayTerminal />, "ko");
    expect(screen.getByRole("button", { name: "한 판 하기" })).toBeTruthy();
  });
});
