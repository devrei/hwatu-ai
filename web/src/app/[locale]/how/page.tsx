import { getTranslations, setRequestLocale } from "next-intl/server";
import { messageMetadata } from "@/lib/meta";

import styles from "./page.module.css";

// The parts of the project, in the order a visitor meets them.
const PARTS = ["tools", "mcp", "commentary", "forecasts", "engine"] as const;

export async function generateMetadata({ params }: PageProps<"/[locale]/how">) {
  return messageMetadata((await params).locale, "how/", "how.title", "how.lead");
}

/** How it works: what runs behind each recorded game. */
export default async function How({ params }: PageProps<"/[locale]/how">) {
  const { locale } = await params;
  setRequestLocale(locale);
  const t = await getTranslations("how");
  return (
    <main className={styles.page}>
      <header className={styles.head}>
        <h1 className={styles.title}>{t("title")}</h1>
        <p className={styles.lead}>{t("lead")}</p>
      </header>
      <ul className={styles.how}>
        {PARTS.map((k) => (
          <li key={k} className={styles.howItem}>
            <h2 className={styles.howTitle}>{t(`parts.${k}.title`)}</h2>
            <p className={styles.howBody}>{t(`parts.${k}.body`)}</p>
          </li>
        ))}
      </ul>
    </main>
  );
}
