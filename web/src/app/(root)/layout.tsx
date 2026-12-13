import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";

import { routing } from "@/i18n/routing";
import { withBase } from "@/lib/base";
import { ICONS, pageMetadata, SITE_URL } from "@/lib/meta";

/** The English home page's tags, so a link to the bare address still shares with a title and image. */
export async function generateMetadata(): Promise<Metadata> {
  const locale = routing.defaultLocale;
  const t = await getTranslations({ locale, namespace: "meta" });
  return {
    metadataBase: new URL(SITE_URL),
    icons: ICONS,
    ...pageMetadata({ locale, path: "", title: t("title"), description: t("description"), siteName: t("title") }),
  };
}

// The site's front door ("/") only sends visitors on to the English pages.
// Each language has its own root layout under [locale].
export default function RootRedirectLayout({ children }: { children: React.ReactNode }) {
  const target = withBase("/en/");
  return (
    <html lang="en">
      <head>
        <meta httpEquiv="refresh" content={`0; url=${target}`} />
      </head>
      <body>{children}</body>
    </html>
  );
}
