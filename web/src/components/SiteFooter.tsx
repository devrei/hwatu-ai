import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";

import styles from "./SiteFooter.module.css";

/** What every page owes the reader: where the AI output comes from, and the credits. */
export function SiteFooter() {
  const t = useTranslations("footer");
  const locale = useLocale();
  return (
    <footer className={styles.footer}>
      <div className={styles.inner}>
        <p className={styles.brand}>
          <span className={styles.brandKo}>화투</span> Hwatu Arena
        </p>
        <p className={styles.recorded}>{t("recorded")}</p>
        <nav className={styles.links} aria-label={t("about")}>
          <Link href={`/${locale}/tech/`}>{t("tech")}</Link>
          <Link href={`/${locale}/design/`}>{t("design")}</Link>
        </nav>
        <p className={styles.small}>
          {t("cards")} {t("licence")}
        </p>
      </div>
    </footer>
  );
}
