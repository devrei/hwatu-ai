import Link from "next/link";
import { getTranslations, setRequestLocale } from "next-intl/server";

import { loadReplay, replayIds } from "@/lib/load";
import { modelOf, shortName } from "@/lib/replay";
import { messageMetadata } from "@/lib/meta";

import styles from "./page.module.css";

export async function generateMetadata({ params }: PageProps<"/[locale]/games">) {
  return messageMetadata((await params).locale, "games/", "games.title", "games.lead");
}

/** Every recorded game, each leading to its replay. */
export default async function Games({ params }: PageProps<"/[locale]/games">) {
  const { locale } = await params;
  setRequestLocale(locale);
  const t = await getTranslations();
  const games = replayIds().map((id) => ({ id, r: loadReplay(id) }));
  return (
    <main className={styles.page}>
      <header className={styles.head}>
        <h1 className={styles.title}>{t("games.title")}</h1>
        <p className={styles.lead}>{t("games.lead")}</p>
      </header>
      <div className={styles.list}>
        {games.map(({ id, r }) => {
          const [a, b] = r.seats.map(shortName);
          const winner = r.result.winner >= 0 ? shortName(r.seats[r.result.winner]) : null;
          const model = r.seats.map(modelOf).find(Boolean) ?? "";
          return (
            <Link key={id} href={`/${locale}/replays/${id}/`} className={styles.game}>
              <span className={styles.players}>{t("games.vs", { a, b })}</span>
              <span className={styles.meta}>
                {winner ? t("games.won", { winner, points: r.result.points }) : t("result.nagari")}
              </span>
              <span className={styles.meta}>{t("replay.recorded", { model, date: r.recorded.slice(0, 10) })}</span>
              <span className={styles.open}>{t("games.open")} →</span>
            </Link>
          );
        })}
      </div>
    </main>
  );
}
