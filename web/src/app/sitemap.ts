import type { MetadataRoute } from "next";

import { routing } from "@/i18n/routing";
import { replayIds } from "@/lib/load";
import { SITE_URL } from "@/lib/meta";
import { MONTH_PAGES } from "@/lib/months";

const staticPaths = ["", "games/", "how/", "months/", "rules/", "tech/"];

export const dynamic = "force-static";

export default function sitemap(): MetadataRoute.Sitemap {
  const paths = [
    ...staticPaths,
    ...MONTH_PAGES.map((month) => `months/${month}/`),
    ...replayIds().map((id) => `replays/${id}/`),
  ];
  const url = (locale: string, path: string) => `${SITE_URL}/${locale}/${path}`;

  return paths.flatMap((path) => {
    const languages = {
      ...Object.fromEntries(routing.locales.map((locale) => [locale, url(locale, path)])),
      "x-default": url(routing.defaultLocale, path),
    };
    return routing.locales.map((locale) => ({
      url: url(locale, path),
      alternates: { languages },
    }));
  });
}
