// The shape of a replay file written by `go run ./cmd/replay` (format hwatu-replay/1).
// Field names follow the Go structs' JSON tags.

import { at } from "./at";

/** A player: 0 moved first. */
export type Seat = 0 | 1;

/** The other player. */
export const other = (seat: Seat): Seat => (seat === 0 ? 1 : 0);

/** game.Action in the engine. */
export type Action = "play" | "take" | "go" | "stop";

export type Move = { action: Action; card?: string; target?: string };

// A function call the model made during one attempt; result is the engine's
// answer as JSON text (play_move, the move itself, has none).
export type ToolCall = { name: string; args: Record<string, unknown>; result?: string };

export type Attempt = { reply: string; problem?: string; ms: number; tools?: ToolCall[] };

export type Decision = {
  seat: Seat;
  eventSeq: number;
  options: Move[];
  chosen: Move;
  legal: boolean;
  why?: { model: string; reason: string; attempts: Attempt[] };
};

/** game.EventKind in the engine. */
export type EventKind =
  | "play"
  | "flip"
  | "capture"
  | "jjok"
  | "ppeok"
  | "ttadak"
  | "ppeok_taken"
  | "sseul"
  | "steal"
  | "go"
  | "stop"
  | "nagari";

export type GameEvent = { turn: number; player: Seat; kind: EventKind; cards?: string[]; score?: number };

export type Frame = {
  eventSeq: number;
  turn: number;
  hands: [string[], string[]];
  table: string[];
  piles: [string[], string[]];
  drawCount: number;
  scores: [number, number];
  gos: [number, number];
  flipped?: string;
};

export type LobbyChoice = { name: string; asked: string; given: string; reason: string; attempts: number; drafted: boolean };

export type CommentaryLine = {
  beat: string;
  en: string;
  ko: string;
  eventSeq: number;
  facts: string[];
  status: "ok" | "rewritten" | "dropped";
  problems?: string[];
};

export type Prediction = { spectator: string; eventSeq: number; winner: string; confidence: number; reason: string };

/** winner is -1 after a nagari, when nobody won. */
export type Result = { winner: Seat | -1; points: number; base: number; gos: number; piBak: boolean; gwangBak: boolean; goBak: boolean };

export type Replay = {
  format: string;
  gameId: number;
  recorded: string;
  seats: [string, string];
  result: Result;
  illegal: [number, number];
  lobby?: LobbyChoice[];
  events: GameEvent[];
  decisions: Decision[];
  frames: Frame[];
  commentary?: { commentator: string; model: string; judgeModel?: string; lines: CommentaryLine[] };
  predictions?: Prediction[];
};

/** "gogo (v2, gpt-oss:20b)" → "gogo". */
export function shortName(seat: string): string {
  const i = seat.indexOf(" (");
  return i > 0 ? seat.slice(0, i) : seat;
}

/**
 * The model in a player's name: "gogo (v2, gpt-oss:20b)" → "gpt-oss:20b",
 * and "professor (v2, gpt-oss:20b, tools)" → "gpt-oss:20b" too. Bots have none.
 */
export function modelOf(seat: string): string {
  const inside = seat.match(/\(([^)]*)\)$/)?.[1];
  if (!inside) return "";
  return inside.split(", ").find((part) => !/^v\d+$/.test(part) && part !== "tools") ?? "";
}

/**
 * What every page says about a replay, worked out in one place: the players'
 * short names, the winner (null after a nagari) and the points paid, and the
 * model and the day it was recorded.
 */
export function replayFacts(r: Replay) {
  const names: [string, string] = [shortName(r.seats[0]), shortName(r.seats[1])];
  return {
    names,
    winner: r.result.winner === -1 ? null : names[r.result.winner],
    points: r.result.points,
    model: r.seats.map(modelOf).find(Boolean) ?? "",
    date: r.recorded.slice(0, 10),
  };
}

/** Commentary lines the viewer may show: dropped lines failed the fact check. */
export function shownLines(r: Replay): CommentaryLine[] {
  return (r.commentary?.lines ?? []).filter((l) => l.status !== "dropped");
}

/**
 * Whether something tied to an event (a commentary line, a prediction) has
 * happened by this frame. Lines about the result (eventSeq = all events)
 * appear on the last frame.
 */
export function reached(eventSeq: number, frame: Frame, isLast: boolean): boolean {
  return eventSeq === 0 || eventSeq < frame.eventSeq || isLast;
}

/** The cards that moved in a step: everything its events name. Step 0, the deal, moved none. */
export function movedAt(r: Replay, step: number): Set<string> {
  const from = step === 0 ? 0 : at(r.frames, step - 1).eventSeq;
  return new Set(r.events.slice(from, at(r.frames, step).eventSeq).flatMap((e) => e.cards ?? []));
}

/**
 * The spectators' forecasts on screen at a step: those from the latest
 * moment they were asked about (before the game, or after a go call) that
 * the replay has reached, and the turn of that moment (null before the game).
 */
export function forecastsAt(r: Replay, step: number): { predictions: Prediction[]; turn: number | null } {
  const frame = at(r.frames, step);
  const isLast = step === r.frames.length - 1;
  const all = r.predictions ?? [];
  const moments = [...new Set(all.map((p) => p.eventSeq))].filter((s) => reached(s, frame, isLast));
  const moment = moments.length ? Math.max(...moments) : null;
  return {
    predictions: all.filter((p) => p.eventSeq === moment),
    turn: moment ? (r.events[moment]?.turn ?? null) : null,
  };
}
