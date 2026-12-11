import type { Decision, Move } from "./replay";

// The questions a player asked the engine before moving, read from the replay.
// The engine's answers name cards as "02-ribbon (month 2 plum, ribbon, …)":
// only the id before the space is kept, so the page can name it in its own language.

export type Asked =
  | { tool: "score_if"; move: Move | null; captures: string[]; now: number; after: number }
  | { tool: "unseen_cards"; month: number; unseen: string[] }
  | { tool: "other"; name: string };

/** "08-bright (month 8 pampas, bright)" → "08-bright". */
const cardId = (s: string) => s.split(" ", 1)[0] ?? s;

/** Moves are offered to the model as m1, m2…, in the order of the decision's options. */
function optionFor(d: Decision, ref: unknown): Move | null {
  const n = typeof ref === "string" ? Number(ref.replace(/^m/, "")) : NaN;
  return d.options[n - 1] ?? null;
}

/** Every question asked in this decision, in order. play_move is the move itself, so it is left out. */
export function askedBefore(d: Decision): Asked[] {
  const out: Asked[] = [];
  for (const attempt of d.why?.attempts ?? []) {
    for (const call of attempt.tools ?? []) {
      if (call.name === "play_move") continue;
      let answer: Record<string, unknown> = {};
      try {
        answer = JSON.parse(call.result ?? "{}");
      } catch {
        // An answer that is not JSON still counts as a question asked.
      }
      if (call.name === "score_if") {
        out.push({
          tool: "score_if",
          move: optionFor(d, call.args.move),
          captures: ((answer.captures as string[]) ?? []).map(cardId),
          now: Number(answer.score_now ?? 0),
          after: Number(answer.score_after ?? 0),
        });
      } else if (call.name === "unseen_cards") {
        out.push({
          tool: "unseen_cards",
          month: Number(answer.month ?? call.args.month),
          unseen: ((answer.unseen as string[]) ?? []).map(cardId),
        });
      } else {
        out.push({ tool: "other", name: call.name });
      }
    }
  }
  return out;
}
