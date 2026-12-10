import Link from "next/link";
import { getTranslations, setRequestLocale } from "next-intl/server";

import { DeckExplorer } from "@/components/rules/DeckExplorer";
import { MatchingDemo } from "@/components/rules/MatchingDemo";
import { PointsCalculator } from "@/components/rules/PointsCalculator";
import { messageMetadata } from "@/lib/meta";

import styles from "./page.module.css";

export async function generateMetadata({ params }: PageProps<"/[locale]/rules">) {
  return messageMetadata((await params).locale, "rules/", "rules.title", "rules.intro");
}

/** How to play, step by step, run by the real engine in the browser. */
export default async function Rules({ params }: PageProps<"/[locale]/rules">) {
  const { locale } = await params;
  setRequestLocale(locale);
  const t = await getTranslations("rules");
  return (
    <main className={styles.page}>
      <header className={styles.head}>
        <h1 className={styles.heading}>{t("title")}</h1>
        <p className={styles.intro}>{t("intro")}</p>
      </header>
      <section className={styles.step} aria-labelledby="deck">
        <h2 id="deck" className={styles.stepTitle}>
          <span className={styles.stepNo}>1</span>
          {t("deck.title")}
        </h2>
        <p className={styles.lead}>{t("deck.lead")}</p>
        <DeckExplorer />
        <Link href={`/${locale}/months/`} className={styles.more}>
          {t("deck.allMonths")} →
        </Link>
      </section>
      <section className={styles.step} aria-labelledby="matching">
        <h2 id="matching" className={styles.stepTitle}>
          <span className={styles.stepNo}>2</span>
          {t("matching.title")}
        </h2>
        <p className={styles.lead}>{t("matching.lead")}</p>
        <MatchingDemo />
      </section>
      <section className={styles.step} aria-labelledby="points">
        <h2 id="points" className={styles.stepTitle}>
          <span className={styles.stepNo}>3</span>
          {t("points.title")}
        </h2>
        <p className={styles.lead}>{t("points.lead")}</p>
        <PointsCalculator />
      </section>
    </main>
  );
}
