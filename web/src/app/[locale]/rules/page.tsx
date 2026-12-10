import { getTranslations, setRequestLocale } from "next-intl/server";

import { DeckExplorer } from "@/components/rules/DeckExplorer";
import { MatchingDemo } from "@/components/rules/MatchingDemo";

import styles from "./page.module.css";

/** How to play, step by step, run by the real engine in the browser. */
export default async function Rules({ params }: PageProps<"/[locale]/rules">) {
  const { locale } = await params;
  setRequestLocale(locale);
  const t = await getTranslations("rules");
  return (
    <main className={styles.page}>
      <h1 className={styles.heading}>{t("title")}</h1>
      <p className={styles.intro}>{t("intro")}</p>
      <section className={styles.step} aria-labelledby="deck">
        <h2 id="deck" className={styles.stepTitle}>
          <span className={styles.stepNo}>1</span>
          {t("deck.title")}
        </h2>
        <p className={styles.lead}>{t("deck.lead")}</p>
        <DeckExplorer />
      </section>
      <section className={styles.step} aria-labelledby="matching">
        <h2 id="matching" className={styles.stepTitle}>
          <span className={styles.stepNo}>2</span>
          {t("matching.title")}
        </h2>
        <p className={styles.lead}>{t("matching.lead")}</p>
        <MatchingDemo />
      </section>
    </main>
  );
}
