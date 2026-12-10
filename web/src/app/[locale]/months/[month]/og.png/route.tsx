import { getTranslations } from "next-intl/server";

import { routing } from "@/i18n/routing";
import { KIND_ORDER, parseCard } from "@/lib/cards";
import { monthCards } from "@/lib/load";
import { MONTH_PAGES } from "@/lib/months";
import { cardImage, OgFrame, ogColours, ogResponse, WRAP } from "@/lib/og";

// A month's share image: its name and flower, and its four cards side by side.
export const dynamic = "force-static";

export function generateStaticParams() {
  return routing.locales.flatMap((locale) => MONTH_PAGES.map((month) => ({ locale, month: String(month) })));
}

export async function GET(_: Request, { params }: RouteContext<"/[locale]/months/[month]/og.png">) {
  const { locale, month } = await params;
  const t = await getTranslations({ locale });
  const c = ogColours();
  const n = Number(month);
  const name = t(`months.${n}.name`);
  const flower = t(`months.${n}.flower`);
  const korean = t(`months.${n}.korean`);
  const foot = t("months.indexTitle");
  const ids = monthCards(n).sort((a, b) => KIND_ORDER.indexOf(parseCard(a).kind) - KIND_ORDER.indexOf(parseCard(b).kind));
  const cards = await Promise.all(ids.map((id) => cardImage(id, 120)));
  return ogResponse(
    <OgFrame foot={foot}>
      <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between" }}>
        <div style={{ display: "flex", flexDirection: "column", gap: 16, width: 480 }}>
          <div style={{ fontSize: 72, fontWeight: 700, lineHeight: 1.1, ...WRAP }}>{name}</div>
          <div style={{ fontSize: 36, color: c.accent, fontWeight: 700, ...WRAP }}>{flower}</div>
          {/* In Korean the flower already is the Korean name. */}
          {!korean.startsWith(flower) && <div style={{ fontSize: 26, color: c.muted, ...WRAP }}>{korean}</div>}
        </div>
        <div style={{ display: "flex", gap: 16 }}>
          {cards.map((src, i) => (
            // eslint-disable-next-line @next/next/no-img-element -- the image renderer takes plain <img>
            <img key={i} src={src} width={120} height={180} alt="" style={{ borderRadius: 8, boxShadow: c.shadow }} />
          ))}
        </div>
      </div>
    </OgFrame>,
    name + flower + korean + foot,
  );
}
