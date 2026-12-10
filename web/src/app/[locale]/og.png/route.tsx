import { getTranslations } from "next-intl/server";

import { routing } from "@/i18n/routing";
import { CardFan, cardImage, OgFrame, ogColours, ogResponse, WRAP } from "@/lib/og";

// The site's share image, one per language: what it is, and the five brights.
// Written as a real .png file so any static host serves it as an image.
export const dynamic = "force-static";

export function generateStaticParams() {
  return routing.locales.map((locale) => ({ locale }));
}

const BRIGHTS = ["01-bright", "03-bright", "08-bright", "11-bright", "12-bright"];

export async function GET(_: Request, { params }: RouteContext<"/[locale]/og.png">) {
  const { locale } = await params;
  const t = await getTranslations({ locale });
  const c = ogColours();
  const [kicker, heading, foot] = [t("home.kicker"), t("home.heading"), t("og.foot")];
  const cards = await Promise.all(BRIGHTS.map((id) => cardImage(id, 132)));
  return ogResponse(
    <OgFrame foot={foot}>
      <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between" }}>
        <div style={{ display: "flex", flexDirection: "column", gap: 20, width: 500 }}>
          <div style={{ fontSize: 26, color: c.accent, fontWeight: 700 }}>{kicker}</div>
          <div style={{ fontSize: 64, fontWeight: 700, lineHeight: 1.15, ...WRAP }}>{heading}</div>
        </div>
        <CardFan srcs={cards} width={132} />
      </div>
    </OgFrame>,
    kicker + heading + foot,
  );
}
