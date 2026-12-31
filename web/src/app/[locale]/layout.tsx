import "../globals.css";

import type { Metadata } from "next";
import { Black_Han_Sans, Noto_Sans_KR } from "next/font/google";
import { notFound } from "next/navigation";
import Script from "next/script";
import { hasLocale, NextIntlClientProvider } from "next-intl";
import { getTranslations, setRequestLocale } from "next-intl/server";

import { PlayTerminal } from "@/components/PlayTerminal";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";
import { routing } from "@/i18n/routing";
import { ICONS, pageMetadata, SITE_URL } from "@/lib/meta";

// One family for English and Korean text, and a bold display face for the brand.
const sans = Noto_Sans_KR({ variable: "--font-sans", subsets: ["latin"], weight: ["400", "500", "700"] });
const display = Black_Han_Sans({ variable: "--font-display", subsets: ["latin"], weight: "400" });

// Sets the saved theme before the page paints, so it never flashes the default.
const themeScript = `try{var t=localStorage.getItem("hwatu.theme");if(t)document.documentElement.dataset.theme=t}catch(e){}`;

/** Build one static copy of the site per language. */
export function generateStaticParams() {
  return routing.locales.map((locale) => ({ locale }));
}

/** The home page's tags, and the site's address, which every share link is built on. */
export async function generateMetadata({ params }: LayoutProps<"/[locale]">): Promise<Metadata> {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: "meta" });
  return {
    metadataBase: new URL(SITE_URL),
    icons: ICONS,
    ...pageMetadata({ locale, path: "", title: t("title"), description: t("description"), siteName: t("title") }),
  };
}

export default async function LocaleLayout({ children, params }: LayoutProps<"/[locale]">) {
  const { locale } = await params;
  if (!hasLocale(routing.locales, locale)) notFound();
  setRequestLocale(locale);
  const t = await getTranslations({ locale });
  return (
    <html lang={locale} data-theme="gold" className={`${sans.variable} ${display.variable}`} suppressHydrationWarning>
      <body>
        <NextIntlClientProvider>
          <a href="#content" className="skip-link">
            {t("header.skip")}
          </a>
          <SiteHeader />
          {/* Where the skip link lands: just before the page's own content. */}
          <span id="content" tabIndex={-1} />
          {children}
          <SiteFooter />
          <PlayTerminal />
        </NextIntlClientProvider>
      </body>
      <Script id="hwatu-theme" strategy="beforeInteractive">
        {themeScript}
      </Script>
    </html>
  );
}
