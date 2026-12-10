import { setRequestLocale } from "next-intl/server";

import { ReplayViewer } from "@/components/ReplayViewer";
import { routing } from "@/i18n/routing";
import { loadReplay, replayIds } from "@/lib/load";

/** One page per replay file and language, written when the site is built. */
export function generateStaticParams() {
  return routing.locales.flatMap((locale) => replayIds().map((id) => ({ locale, id })));
}

export default async function ReplayPage({ params }: PageProps<"/[locale]/replays/[id]">) {
  const { locale, id } = await params;
  setRequestLocale(locale);
  return <ReplayViewer replay={loadReplay(id)} id={id} />;
}
