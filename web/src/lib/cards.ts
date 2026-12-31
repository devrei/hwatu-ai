// Card names for screen readers and captions, in the viewer's language.
// IDs look like "01-bright", "11-double-junk", "02-junk-1".

import type { CardKind } from "./engine.gen";

export type { CardKind } from "./engine.gen";

const MONTHS_EN = ["", "January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"];

const KIND_EN: Record<CardKind, string> = { bright: "bright", animal: "animal", ribbon: "ribbon", junk: "junk", "double-junk": "double junk" };
const MONTHS_ES = ["", "enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"];
const KIND_ES: Record<CardKind, string> = { bright: "brillante", animal: "animal", ribbon: "listón", junk: "basura", "double-junk": "basura doble" };
const KIND_KO: Record<CardKind, string> = { bright: "광", animal: "열끗", ribbon: "띠", junk: "피", "double-junk": "쌍피" };


export function parseCard(id: string): { month: number; kind: CardKind } {
  const month = Number(id.slice(0, 2));
  const rest = id.slice(3).replace(/-\d$/, "");
  return { month, kind: rest as CardKind };
}

/**
 * "08-animal" → "August animal", "8월 열끗" or "animal de agosto". The Spanish
 * name reads after "la carta" ("juega la carta animal de agosto"), so it
 * starts lower case; a heading capitalises it with CSS.
 */
export function cardName(id: string, locale: string): string {
  const { month, kind } = parseCard(id);
  if (locale === "ko") return `${month}월 ${KIND_KO[kind] ?? kind}`;
  if (locale.startsWith("es")) return `${KIND_ES[kind] ?? kind} de ${MONTHS_ES[month] ?? month}`;
  return `${MONTHS_EN[month] ?? month} ${KIND_EN[kind] ?? kind}`;
}

/**
 * The two cards with a scoring rule of their own. The engine knows them
 * (its deck marks them rain and swing); pages built without the engine use
 * these ids, and a test checks they still match the engine.
 */
export const RAIN_BRIGHT = "12-bright";
export const SWING_ANIMAL = "09-animal";

/** Display order inside a captured pile: brights, animals, ribbons, junk. */
export const KIND_ORDER: CardKind[] = ["bright", "animal", "ribbon", "double-junk", "junk"];

/** Card ids in display order, brights first and junk last; the input is left as it was. */
export function sortByKind(ids: string[]): string[] {
  return [...ids].sort((a, b) => KIND_ORDER.indexOf(parseCard(a).kind) - KIND_ORDER.indexOf(parseCard(b).kind));
}

export function groupPile(ids: string[]): Record<"bright" | "animal" | "ribbon" | "junk", string[]> {
  const g = { bright: [] as string[], animal: [] as string[], ribbon: [] as string[], junk: [] as string[] };
  for (const id of ids) {
    const k = parseCard(id).kind;
    g[k === "double-junk" ? "junk" : k].push(id);
  }
  return g;
}
