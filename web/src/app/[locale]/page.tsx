import Link from "next/link";
import { getTranslations, setRequestLocale } from "next-intl/server";

import { ReplayViewer } from "@/components/ReplayViewer";
import { loadReplay, replayIds } from "@/lib/load";

import styles from "./page.module.css";

// The game the landing page plays: gogo's two go calls and the go-bak that
// follows show the most of the game in one replay.
const FEATURED = "2026-12-10-gogo-vs-imo";

export default async function Home({ params }: PageProps<"/[locale]">) {
  const { locale } = await params;
  setRequestLocale(locale);
  const t = await getTranslations();
  const ids = replayIds();
  const featured = ids.includes(FEATURED) ? FEATURED : ids[0];
  return (
    <main className={styles.page}>
      <section className={styles.hero}>
        <p className={styles.kicker}>{t("home.kicker")}</p>
        <h1 className={styles.title}>{t("home.heading")}</h1>
        <p className={styles.lead}>{t("home.lead")}</p>
        <div className={styles.actions}>
          <a href="#demo" className={styles.primary}>
            {t("home.watch")}
          </a>
          <Link href={`/${locale}/rules/`} className={styles.secondary}>
            {t("home.learn")}
          </Link>
        </div>
      </section>

      {featured && (
        <section id="demo" className={styles.demo} aria-labelledby="demo-title">
          <div className={styles.sectionHead}>
            <h2 id="demo-title" className={styles.heading}>
              {t("home.demoTitle")}
            </h2>
            <p className={styles.sectionLead}>{t("home.demoLead")}</p>
          </div>
          <ReplayViewer replay={loadReplay(featured)} id={featured} embedded />
        </section>
      )}
    </main>
  );
}
