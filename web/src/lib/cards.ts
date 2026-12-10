// Card names for screen readers and captions, in the viewer's language.
// IDs look like "01-bright", "11-double-junk", "02-junk-1".

const MONTHS_EN = ["", "January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"];

const KIND_EN: Record<string, string> = { bright: "bright", animal: "animal", ribbon: "ribbon", junk: "junk", "double-junk": "double junk" };
const KIND_KO: Record<string, string> = { bright: "광", animal: "열끗", ribbon: "띠", junk: "피", "double-junk": "쌍피" };

export type CardKind = "bright" | "animal" | "ribbon" | "junk" | "double-junk";

export function parseCard(id: string): { month: number; kind: CardKind } {
  const month = Number(id.slice(0, 2));
  const rest = id.slice(3).replace(/-\d$/, "");
  return { month, kind: rest as CardKind };
}

/** "08-animal" → "August animal" or "8월 열끗". */
export function cardName(id: string, locale: string): string {
  const { month, kind } = parseCard(id);
  if (locale === "ko") return `${month}월 ${KIND_KO[kind] ?? kind}`;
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

export function groupPile(ids: string[]): Record<"bright" | "animal" | "ribbon" | "junk", string[]> {
  const g = { bright: [] as string[], animal: [] as string[], ribbon: [] as string[], junk: [] as string[] };
  for (const id of ids) {
    const k = parseCard(id).kind;
    g[k === "double-junk" ? "junk" : k].push(id);
  }
  return g;
}
