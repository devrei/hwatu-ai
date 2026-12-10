import { getTranslations } from "next-intl/server";

import { routing } from "@/i18n/routing";
import { KIND_ORDER, parseCard } from "@/lib/cards";
import { loadReplay, replayIds } from "@/lib/load";
import { CardFan, cardImage, OgFrame, ogColours, ogResponse, WRAP } from "@/lib/og";
import { modelOf, shortName } from "@/lib/replay";

// A replay's share image: who played, who won, and the winner's best cards,
// labelled as a recorded run like everywhere else on the site.
export const dynamic = "force-static";

export function generateStaticParams() {
  return routing.locales.flatMap((locale) => replayIds().map((id) => ({ locale, id })));
}

export async function GET(_: Request, { params }: RouteContext<"/[locale]/replays/[id]/og.png">) {
  const { locale, id } = await params;
  const t = await getTranslations({ locale });
  const c = ogColours();
  const r = loadReplay(id);
  const names = r.seats.map(shortName);
  const w = r.result.winner;
  const title = t("games.vs", { a: names[0], b: names[1] });
  const result = w >= 0 ? t("games.won", { winner: names[w], points: r.result.points }) : t("result.nagari");
  const model = r.seats.map(modelOf).find(Boolean) ?? "";
  const foot = t("replay.recorded", { model, date: r.recorded.slice(0, 10) });
  // The winner's captured cards, best kinds first; after a nagari, the first player's.
  const pile = r.frames[r.frames.length - 1].piles[Math.max(w, 0)];
  const best = [...pile].sort((a, b) => KIND_ORDER.indexOf(parseCard(a).kind) - KIND_ORDER.indexOf(parseCard(b).kind)).slice(0, 5);
  const cards = await Promise.all(best.map((cid) => cardImage(cid, 132)));
  return ogResponse(
    <OgFrame foot={foot}>
      <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between" }}>
        <div style={{ display: "flex", flexDirection: "column", gap: 20, width: 500 }}>
          <div style={{ fontSize: 72, fontWeight: 700, lineHeight: 1.1, ...WRAP }}>{title}</div>
          <div style={{ fontSize: 36, color: c.accent, fontWeight: 700, ...WRAP }}>{result}</div>
        </div>
        <CardFan srcs={cards} width={132} />
      </div>
    </OgFrame>,
    title + result + foot,
  );
}
