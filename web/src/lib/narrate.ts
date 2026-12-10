// Turns the engine's event log into steps a learner can read: who did what,
// with which cards. The engine logs a capture but not a miss, so a played or
// flipped card that nobody captured that turn is marked as staying on the table.

import type { GameEvent } from "./replay";

export type StepKey =
  | "play"
  | "playStays"
  | "flip"
  | "flipStays"
  | "flipChoice"
  | "capture"
  | "jjok"
  | "ppeok"
  | "ttadak"
  | "ppeokTaken"
  | "sseul"
  | "steal"
  | "go"
  | "stop"
  | "nagari";

export type Step = { who: "you" | "them"; key: StepKey; cards: string[]; score?: number };

const DIRECT: Record<string, StepKey> = {
  capture: "capture",
  jjok: "jjok",
  ppeok: "ppeok",
  ttadak: "ttadak",
  ppeok_taken: "ppeokTaken",
  sseul: "sseul",
  steal: "steal",
  go: "go",
  stop: "stop",
  nagari: "nagari",
};

/**
 * events: what happened since the last call, in order. seat: the reader's
 * seat. waitingFlip: a flipped card waiting for the reader to choose which
 * of two table cards it takes; it has not stayed anywhere yet.
 */
export function narrate(events: GameEvent[], seat: number, waitingFlip?: string): Step[] {
  const captured = new Set<string>();
  const ppeokTurns = new Set<number>();
  for (const e of events) {
    if (e.kind === "capture") for (const c of e.cards ?? []) captured.add(`${e.turn}:${c}`);
    if (e.kind === "ppeok") ppeokTurns.add(e.turn);
  }
  const steps: Step[] = [];
  for (const e of events) {
    const who = e.player === seat ? "you" : "them";
    const cards = e.cards ?? [];
    let key: StepKey | undefined = DIRECT[e.kind];
    if (e.kind === "play" || e.kind === "flip") {
      const card = cards[0];
      const stays = !captured.has(`${e.turn}:${card}`) && !ppeokTurns.has(e.turn);
      if (e.kind === "flip" && card === waitingFlip) key = "flipChoice";
      else key = stays ? (e.kind === "play" ? "playStays" : "flipStays") : e.kind;
    }
    if (key) steps.push({ who, key, cards, ...(e.score ? { score: e.score } : {}) });
  }
  return steps;
}
