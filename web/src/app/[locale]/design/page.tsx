import { getTranslations, setRequestLocale } from "next-intl/server";

import { messageMetadata } from "@/lib/meta";

import { ContentSection, ControlsSection, NavigationSection } from "./Components";
import { DesignNav, type NavItem } from "./DesignNav";
import { BreakpointsSection, ColourSection, ShapeSection, SpaceSection, TypeSection } from "./Foundations";
import styles from "./page.module.css";

const PRINCIPLES = ["cards", "forecasts", "labelled", "tokens", "breathe", "readable"] as const;

export async function generateMetadata({ params }: PageProps<"/[locale]/design">) {
  return messageMetadata((await params).locale, "design/", "design.title", "design.lead");
}

/**
 * The design system, read top-down: principles, components, foundations.
 * Every example uses the real component or its real CSS Module; every value
 * is read from tokens.css when the site is built. The sections live in
 * Components.tsx and Foundations.tsx.
 */
export default async function Design({ params }: PageProps<"/[locale]/design">) {
  const { locale } = await params;
  setRequestLocale(locale);
  const t = await getTranslations("design");

  const nav: NavItem[] = [
    { id: "start", label: t("nav.start") },
    { group: t("nav.components") },
    { id: "navigation", label: t("nav.navigation") },
    { id: "controls", label: t("nav.controls") },
    { id: "content", label: t("nav.content") },
    { group: t("nav.foundations") },
    { id: "colour", label: t("nav.colour") },
    { id: "type", label: t("nav.type") },
    { id: "space", label: t("nav.space") },
    { id: "shape", label: t("nav.shape") },
    { id: "breakpoints", label: t("nav.breakpoints") },
  ];

  return (
    <div className={styles.ds}>
      <DesignNav items={nav} label={t("contents")} />

      <main className={styles.body}>
        <section id="start" className={styles.section}>
          <p className={styles.eyebrow}>{t("title")}</p>
          <h1 className={styles.title}>{t("heading")}</h1>
          <p className={styles.lede}>{t("lead")}</p>
          <ul className={styles.principles}>
            {PRINCIPLES.map((k) => (
              <li key={k}>
                <b>{t(`principles.${k}.title`)}</b>
                <span>{t(`principles.${k}.body`)}</span>
              </li>
            ))}
          </ul>
        </section>

        <NavigationSection locale={locale} />
        <ControlsSection />
        <ContentSection locale={locale} />
        <ColourSection />
        <TypeSection />
        <SpaceSection />
        <ShapeSection />
        <BreakpointsSection />
      </main>
    </div>
  );
}
