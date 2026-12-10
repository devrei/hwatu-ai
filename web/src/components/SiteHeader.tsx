"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useLocale, useTranslations } from "next-intl";
import { useEffect, useSyncExternalStore } from "react";

import { LANGUAGES, routing } from "@/i18n/routing";

import styles from "./SiteHeader.module.css";

const THEMES = ["gold", "jade", "white"] as const; // Spotlight Gold is the default
type Theme = (typeof THEMES)[number];

// The theme lives on <html data-theme>, set before paint by the layout's
// inline script; components read it from there and hear about changes.
const EVENT = "hwatu-theme";
function subscribe(onChange: () => void) {
  window.addEventListener(EVENT, onChange);
  return () => window.removeEventListener(EVENT, onChange);
}
const readTheme = (): Theme => {
  const t = document.documentElement.dataset.theme;
  return (THEMES as readonly string[]).includes(t ?? "") ? (t as Theme) : "gold";
};

/** Brand, language picker and theme picker. The theme is kept in this browser. */
export function SiteHeader() {
  const t = useTranslations("header");
  const locale = useLocale();
  const router = useRouter();
  const pathname = usePathname();
  // The tab for the section this page is in, e.g. a month page is under Cards.
  const current = (section: string) => (pathname.startsWith(`/${locale}/${section}/`) ? ("page" as const) : undefined);
  const theme = useSyncExternalStore(subscribe, readTheme, () => "gold" as Theme);

  // Switching language swaps the whole <html>, and with it the default
  // theme; the layout's script only runs on a full page load. So apply the
  // saved theme again whenever the header mounts.
  useEffect(() => {
    let saved: string | null = null;
    try {
      saved = localStorage.getItem("hwatu.theme");
    } catch {
      return; // Private browsing: nothing was saved.
    }
    if ((THEMES as readonly string[]).includes(saved ?? "") && document.documentElement.dataset.theme !== saved) {
      document.documentElement.dataset.theme = saved!;
      window.dispatchEvent(new Event(EVENT));
    }
  }, [locale]);

  function chooseTheme(next: Theme) {
    document.documentElement.dataset.theme = next;
    window.dispatchEvent(new Event(EVENT));
    try {
      localStorage.setItem("hwatu.theme", next);
    } catch {
      // Private browsing: the theme just is not remembered.
    }
  }

  // Keep the same page, in the other language, with its ?move= and #section.
  // The router adds the base path itself, so strip it from the current address first.
  function chooseLanguage(next: string) {
    const base = process.env.NEXT_PUBLIC_BASE_PATH ?? "";
    const rest = window.location.pathname.slice(base.length).split("/").slice(2).join("/");
    router.push(`/${next}/${rest}${window.location.search}${window.location.hash}`);
  }

  return (
    <header className={styles.header}>
      <Link href={`/${locale}/`} className={styles.brand}>
        <span className={styles.brandKo}>화투</span>
        <span className={styles.brandEn}>Hwatu Arena</span>
      </Link>
      <nav className={styles.nav} aria-label={t("nav")}>
        <Link href={`/${locale}/games/`} className={styles.navLink} aria-current={current("games")}>
          {t("games")}
        </Link>
        <Link href={`/${locale}/rules/`} className={styles.navLink} aria-current={current("rules")}>
          {t("rules")}
        </Link>
        <Link href={`/${locale}/months/`} className={styles.navLink} aria-current={current("months")}>
          {t("cards")}
        </Link>
        <Link href={`/${locale}/how/`} className={styles.navLink} aria-current={current("how")}>
          {t("how")}
        </Link>
      </nav>
      <div className={styles.controls}>
        <label className={styles.field}>
          {t("language")}
          <select className={styles.select} value={locale} onChange={(e) => chooseLanguage(e.target.value)}>
            {routing.locales.map((l) => (
              <option key={l} value={l} lang={l}>
                {LANGUAGES[l]}
              </option>
            ))}
          </select>
        </label>
        <label className={styles.field}>
          {t("theme")}
          <select className={styles.select} value={theme} onChange={(e) => chooseTheme(e.target.value as Theme)}>
            {THEMES.map((th) => (
              <option key={th} value={th}>
                {t(th)}
              </option>
            ))}
          </select>
        </label>
      </div>
    </header>
  );
}
