import Link from "next/link";
import { getTranslations, setRequestLocale } from "next-intl/server";

import { ReplayViewer } from "@/components/ReplayViewer";
import { loadReplay, replayIds } from "@/lib/load";
import { modelOf, shortName } from "@/lib/replay";

import styles from "./page.module.css";

// The game the landing page plays: gogo's two go calls and the go-bak that
// follows show the most of the game in one replay.
const FEATURED = "2026-12-10-gogo-vs-imo";

// The parts of the project, in the order a visitor meets them.
const HOW = ["tools", "mcp", "commentary", "forecasts", "engine"] as const;

export default async function Home({ params }: PageProps<"/[locale]">) {
  const { locale } = await params;
  setRequestLocale(locale);
  const t = await getTranslations();
  const ids = replayIds();
  const featured = ids.includes(FEATURED) ? FEATURED : ids[0];
  const games = ids.map((id) => ({ id, r: loadReplay(id) }));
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

      <section id="how" className={styles.section} aria-labelledby="how-title">
        <h2 id="how-title" className={styles.heading}>
          {t("home.howTitle")}
        </h2>
        <ul className={styles.how}>
          {HOW.map((k) => (
            <li key={k} className={styles.howItem}>
              <h3 className={styles.howTitle}>{t(`home.how.${k}.title`)}</h3>
              <p className={styles.howBody}>{t(`home.how.${k}.body`)}</p>
            </li>
          ))}
        </ul>
      </section>

      <section id="games" className={styles.section} aria-labelledby="games-title">
        <h2 id="games-title" className={styles.heading}>
          {t("home.title")}
        </h2>
        <div className={styles.list}>
          {games.map(({ id, r }) => {
            const [a, b] = r.seats.map(shortName);
            const winner = r.result.winner >= 0 ? shortName(r.seats[r.result.winner]) : null;
            const model = r.seats.map(modelOf).find(Boolean) ?? "";
            return (
              <Link key={id} href={`/${locale}/replays/${id}/`} className={styles.game}>
                <span className={styles.players}>{t("home.vs", { a, b })}</span>
                <span className={styles.meta}>
                  {winner ? t("home.won", { winner, points: r.result.points }) : t("result.nagari")}
                </span>
                <span className={styles.meta}>{t("replay.recorded", { model, date: r.recorded.slice(0, 10) })}</span>
                <span className={styles.open}>{t("home.open")} →</span>
              </Link>
            );
          })}
        </div>
      </section>
    </main>
  );
}
