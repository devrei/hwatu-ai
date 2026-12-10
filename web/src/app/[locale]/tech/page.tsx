import { getTranslations, setRequestLocale } from "next-intl/server";
import { messageMetadata } from "@/lib/meta";

import styles from "./page.module.css";

const SHORT = ["referee", "recorded", "static"] as const;
const FLOW = ["play", "record", "check", "export", "show"] as const;
const STACK = ["engine", "storage", "models", "mcp", "site", "languages", "styling"] as const;
const DECISIONS = ["referee", "tools", "replays", "engine", "facts", "server"] as const;
const TESTS = ["engine", "components", "browser", "ci"] as const;
const LIMITS = ["oneModel", "small", "reasons", "korean", "spanish"] as const;

export async function generateMetadata({ params }: PageProps<"/[locale]/tech">) {
  return messageMetadata((await params).locale, "tech/", "tech.title", "tech.lead");
}

/** How the project is built: what runs where, the decisions behind it, and how it is tested. */
export default async function Tech({ params }: PageProps<"/[locale]/tech">) {
  const { locale } = await params;
  setRequestLocale(locale);
  const t = await getTranslations("tech");
  return (
    <main className={styles.page}>
      <header className={styles.head}>
        <h1 className={styles.title}>{t("title")}</h1>
        <p className={styles.lead}>{t("lead")}</p>
      </header>

      <section className={styles.section} aria-labelledby="short">
        <h2 id="short" className={styles.heading}>{t("shortTitle")}</h2>
        <ul className={styles.short}>
          {SHORT.map((k) => (
            <li key={k}>{t(`short.${k}`)}</li>
          ))}
        </ul>
      </section>

      <section className={styles.section} aria-labelledby="flow">
        <h2 id="flow" className={styles.heading}>{t("flowTitle")}</h2>
        <ol className={styles.flow}>
          {FLOW.map((k, i) => (
            <li key={k} className={styles.step}>
              <span className={styles.stepNo}>{i + 1}</span>
              <h3 className={styles.stepTitle}>{t(`flow.${k}.title`)}</h3>
              <p className={styles.body}>{t(`flow.${k}.body`)}</p>
            </li>
          ))}
        </ol>
      </section>

      <section className={styles.section} aria-labelledby="stack">
        <h2 id="stack" className={styles.heading}>{t("stackTitle")}</h2>
        <div className={styles.tableWrap}>
          <table className={styles.table}>
            <thead>
              <tr>
                <th scope="col">{t("stackHead.part")}</th>
                <th scope="col">{t("stackHead.what")}</th>
                <th scope="col">{t("stackHead.why")}</th>
              </tr>
            </thead>
            <tbody>
              {STACK.map((k) => (
                <tr key={k}>
                  <th scope="row">{t(`stack.${k}.part`)}</th>
                  <td className={styles.what}>{t(`stack.${k}.what`)}</td>
                  <td>{t(`stack.${k}.why`)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>

      <section className={styles.section} aria-labelledby="decisions">
        <h2 id="decisions" className={styles.heading}>{t("decisionsTitle")}</h2>
        <ul className={styles.cards}>
          {DECISIONS.map((k) => (
            <li key={k} className={styles.card}>
              <h3 className={styles.cardTitle}>{t(`decisions.${k}.title`)}</h3>
              <p className={styles.body}>{t(`decisions.${k}.body`)}</p>
            </li>
          ))}
        </ul>
      </section>

      <section className={styles.section} aria-labelledby="tests">
        <h2 id="tests" className={styles.heading}>{t("testsTitle")}</h2>
        <ul className={styles.list}>
          {TESTS.map((k) => (
            <li key={k}>{t(`tests.${k}`)}</li>
          ))}
        </ul>
      </section>

      <section className={styles.section} aria-labelledby="limits">
        <h2 id="limits" className={styles.heading}>{t("limitsTitle")}</h2>
        <ul className={styles.list}>
          {LIMITS.map((k) => (
            <li key={k}>{t(`limits.${k}`)}</li>
          ))}
        </ul>
      </section>
    </main>
  );
}
