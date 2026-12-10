import Link from "next/link";
import { getTranslations, setRequestLocale } from "next-intl/server";

import { loadReplay, replayIds } from "@/lib/load";
import { modelOf, shortName } from "@/lib/replay";

import styles from "./page.module.css";

export default async function Home({ params }: PageProps<"/[locale]">) {
  const { locale } = await params;
  setRequestLocale(locale);
  const t = await getTranslations();
  const games = replayIds().map((id) => ({ id, r: loadReplay(id) }));
  return (
    <main className={styles.page}>
      <p className={styles.tagline}>{t("header.tagline")}</p>
      <h1 className={styles.heading}>{t("home.title")}</h1>
      <div className={styles.list}>
        {games.map(({ id, r }) => {
          const [a, b] = r.seats.map(shortName);
          const winner = r.result.winner >= 0 ? shortName(r.seats[r.result.winner]) : null;
          return (
            <Link key={id} href={`/${locale}/replays/${id}/`} className={styles.game}>
              <span className={styles.players}>{t("home.vs", { a, b })}</span>
              <span className={styles.meta}>
                {winner ? t("home.won", { winner, points: r.result.points }) : t("result.nagari")}
              </span>
              <span className={styles.meta}>
                {t("replay.recorded", { model: modelOf(r.seats[0]), date: r.recorded.slice(0, 10) })}
              </span>
              <span className={styles.open}>{t("home.open")} →</span>
            </Link>
          );
        })}
      </div>
    </main>
  );
}
