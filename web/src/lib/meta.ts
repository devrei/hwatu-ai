import "server-only";

import type { Metadata } from "next";
import { hasLocale } from "next-intl";
import { getTranslations } from "next-intl/server";

import { type Locale, routing } from "@/i18n/routing";
import { BASE_PATH, withBase } from "@/lib/base";

// Where the site is published. Share images and links must be full
// addresses, so the build needs it; GitHub Pages puts the site under its
// base path. SITE_URL overrides it for any other host.
export const SITE_URL = process.env.SITE_URL ?? `https://devrei.github.io${BASE_PATH}`;

/** Open Graph wants a language and a region. */
const OG_LOCALE: Record<Locale, string> = { en: "en_GB", ko: "ko_KR", "es-MX": "es_MX" };

/**
 * A page's title, description and share card. `path` is the page's address
 * after the language ("rules/"); `image` its share image, by default the
 * site's. Every page also names its copies in the other languages.
 */
export function pageMetadata(opts: {
  locale: string;
  path: string;
  title: string;
  description: string;
  siteName: string;
  image?: string;
  imageAlt?: string;
}): Metadata {
  const { locale, path, title, description, siteName } = opts;
  const url = `/${locale}/${path}`;
  const image = { url: opts.image ?? `/${locale}/og.png`, width: 1200, height: 630, alt: opts.imageAlt ?? title };
  return {
    title,
    description,
    alternates: {
      canonical: url,
      languages: { ...Object.fromEntries(routing.locales.map((l) => [l, `/${l}/${path}`])), "x-default": `/en/${path}` },
    },
    openGraph: {
      type: "website",
      siteName,
      title,
      description,
      url,
      locale: OG_LOCALE[hasLocale(routing.locales, locale) ? locale : routing.defaultLocale],
      alternateLocale: routing.locales.filter((l) => l !== locale).map((l) => OG_LOCALE[l]),
      images: [image],
    },
    twitter: { card: "summary_large_image", title, description, images: [image] },
  };
}

/** pageMetadata for a page whose title and description are messages. */
export async function messageMetadata(locale: string, path: string, titleKey: string, descriptionKey: string) {
  const t = await getTranslations({ locale });
  const siteName = t("meta.title");
  return pageMetadata({ locale, path, title: `${t(titleKey)} — ${siteName}`, description: t(descriptionKey), siteName });
}

/**
 * The site icon, for every page including the front door. Icon links are not
 * built on the site's address like share links, so they carry the base path.
 */
export const ICONS: Metadata["icons"] = {
  icon: [{ url: withBase("/icon.png"), type: "image/png", sizes: "512x512" }],
  apple: [{ url: withBase("/apple-icon.png"), sizes: "180x180" }],
};
