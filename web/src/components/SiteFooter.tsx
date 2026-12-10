import { useTranslations } from "next-intl";

import styles from "./SiteFooter.module.css";

/** What every page owes the reader: where the AI output comes from, and the credits. */
export function SiteFooter() {
  const t = useTranslations("footer");
  return (
    <footer className={styles.footer}>
      <div className={styles.inner}>
        <p className={styles.brand}>
          <span className={styles.brandKo}>화투</span> Hwatu Arena
        </p>
        <p className={styles.recorded}>{t("recorded")}</p>
        <p className={styles.small}>
          {t("cards")} {t("licence")}
        </p>
      </div>
    </footer>
  );
}
