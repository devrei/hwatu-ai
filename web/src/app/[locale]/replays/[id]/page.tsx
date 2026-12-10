import { getTranslations, setRequestLocale } from "next-intl/server";

import { ReplayViewer } from "@/components/ReplayViewer";
import { routing } from "@/i18n/routing";
import { loadReplay, replayIds } from "@/lib/load";
import { pageMetadata } from "@/lib/meta";
import { replayFacts } from "@/lib/replay";

/** One page per replay file and language, written when the site is built. */
export function generateStaticParams() {
  return routing.locales.flatMap((locale) => replayIds().map((id) => ({ locale, id })));
}

/** "gogo vs imo": who won, on a card showing the winner's best captures. */
export async function generateMetadata({ params }: PageProps<"/[locale]/replays/[id]">) {
  const { locale, id } = await params;
  const t = await getTranslations({ locale });
  const { names, winner, points } = replayFacts(loadReplay(id));
  const title = t("games.vs", { a: names[0], b: names[1] });
  return pageMetadata({
    locale,
    path: `replays/${id}/`,
    title: `${title} — ${t("meta.title")}`,
    description: winner ? `${t("games.won", { winner, points })}. ${t("games.lead")}` : `${t("result.nagari")} ${t("games.lead")}`,
    siteName: t("meta.title"),
    image: `/${locale}/replays/${id}/og.png`,
  });
}

export default async function ReplayPage({ params }: PageProps<"/[locale]/replays/[id]">) {
  const { locale, id } = await params;
  setRequestLocale(locale);
  return <ReplayViewer replay={loadReplay(id)} id={id} />;
}
