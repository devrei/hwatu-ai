// The Go engine, compiled to WebAssembly (engine/cmd/wasm), running in the
// browser. The rules page and the practice game use the very code the arena
// tests, rather than a second copy of the rules written in TypeScript.
//
// Loading takes two files from public/engine/: wasm_exec.js, Go's small
// loader, and hwatu.wasm. The engine then lives on globalThis.hwatu, whose
// functions take and return JSON text; this file wraps them in typed calls.

import { withBase } from "./base";
import type { CardKind } from "./cards";
import type { GameEvent, Move, Result } from "./replay";

export type DeckCard = {
  id: string;
  month: number;
  monthName: string;
  kind: CardKind;
  set?: "red poem" | "blue" | "grass";
  bird?: boolean;
  rain?: boolean;
  swing?: boolean;
};

export type Points = {
  brights: number;
  animals: number;
  ribbons: number;
  junk: number;
  godori: number;
  redPoem: number;
  blue: number;
  grass: number;
  swingAsJunk: boolean;
  total: number;
};

export type LegalMove = { id: string; move: Move; text: string };

export type Seen = {
  hand: string[];
  table: string[];
  myPile: string[];
  theirPile: string[];
  theirHandCount: number;
  drawCount: number;
  myScore: number;
  theirScore: number;
  myGos: number;
  theirGos: number;
  flipped?: string;
};

export type GameState = {
  seed: number;
  seat: number;
  view: Seen;
  moves: LegalMove[];
  events: GameEvent[];
  over: boolean;
  winner?: string;
  result?: Result;
};

/** One game against the greedy bot. A page may hold several at once. */
export type Game = {
  /** The state right after dealing, including the bot's first turn if it moved first. */
  start: GameState;
  play(moveId: string): GameState;
  /** Lets the engine forget the game. */
  end(): void;
};

/** What one typed command printed, and the moves the player may make next. */
export type ShellReply = {
  text: string;
  moves: { id: string; label: string; move: Move }[];
  /** What the player sees, for drawing the cards; missing before the first deal. */
  view?: Seen;
  over?: boolean;
  error?: boolean;
  /** The player typed quit. */
  quit?: boolean;
};

/** A terminal session: the same commands as `go run ./cmd/hwatu`. */
export type Shell = {
  run(line: string): ShellReply;
  /** Lets the engine forget the session. */
  end(): void;
};

export type Engine = {
  deck(): DeckCard[];
  score(ids: string[]): Points;
  newGame(seed: number, goFirst: boolean): Game;
  newShell(): Shell;
};

type Raw = {
  deck(): string;
  score(ids: string): string;
  newGame(seed: number, goFirst: boolean): string;
  play(game: number, id: string): string;
  endGame(game: number): string;
  newShell(): string;
  shell(shell: number, line: string): string;
  endShell(shell: number): string;
};

declare global {
  // Set by wasm_exec.js and by the engine itself.
  var Go: new () => { importObject: WebAssembly.Imports; run(instance: WebAssembly.Instance): Promise<void> };
  var hwatu: Raw | undefined;
}

/** Reads the engine's JSON reply, turning {"error": ...} into a thrown Error. */
export function parse<T>(text: string): T {
  const value = JSON.parse(text) as T | { error: string };
  if (value && typeof value === "object" && "error" in value && Object.keys(value).length === 1) {
    throw new Error(value.error);
  }
  return value as T;
}

function wrap(raw: Raw): Engine {
  return {
    deck: () => parse(raw.deck()),
    score: (ids) => parse(raw.score(JSON.stringify(ids))),
    newGame: (seed, goFirst) => {
      const { game, state } = parse<{ game: number; state: GameState }>(raw.newGame(seed, goFirst));
      return {
        start: state,
        play: (id) => parse(raw.play(game, id)),
        end: () => void raw.endGame(game),
      };
    },
    newShell: () => {
      const { shell } = parse<{ shell: number }>(raw.newShell());
      return {
        run: (line) => parse(raw.shell(shell, line)),
        end: () => void raw.endShell(shell),
      };
    },
  };
}

function loadScript(src: string): Promise<void> {
  return new Promise((resolve, reject) => {
    const s = document.createElement("script");
    s.src = src;
    s.onload = () => resolve();
    s.onerror = () => reject(new Error(`could not load ${src}`));
    document.head.appendChild(s);
  });
}

let loading: Promise<Engine> | null = null;

/** Loads the engine once per page; later calls share the same promise. */
export function loadEngine(): Promise<Engine> {
  loading ??= (async () => {
    // Already running on this page (the tests start it themselves).
    if (globalThis.hwatu) return wrap(globalThis.hwatu);
    const base = withBase("/engine");
    if (!globalThis.Go) await loadScript(`${base}/wasm_exec.js`);
    const go = new globalThis.Go();
    const { instance } = await WebAssembly.instantiateStreaming(fetch(`${base}/hwatu.wasm`), go.importObject);
    void go.run(instance); // resolves only if the Go program exits, which it never does
    if (!globalThis.hwatu) throw new Error("the engine did not start");
    return wrap(globalThis.hwatu);
  })();
  loading.catch(() => (loading = null)); // a failed load can be tried again
  return loading;
}
