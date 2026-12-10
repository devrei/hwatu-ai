import Link from "next/link";
import { getTranslations, setRequestLocale } from "next-intl/server";

import { Card } from "@/components/Card";
import { KIND_ORDER, parseCard } from "@/lib/cards";
import { monthCards } from "@/lib/load";
import { MONTH_PAGES } from "@/lib/months";
import { messageMetadata } from "@/lib/meta";

import styles from "./page.module.css";

export async function generateMetadata({ params }: PageProps<"/[locale]/months">) {
  return messageMetadata((await params).locale, "months/", "months.indexTitle", "months.indexLead");
}

/** The twelve months, each with its four cards, leading to the month's own page. */
export default async function Months({ params }: PageProps<"/[locale]/months">) {
  const { locale } = await params;
  setRequestLocale(locale);
  const t = await getTranslations("months");
  return (
    <main className={styles.page}>
      <header className={styles.head}>
        <h1 className={styles.title}>{t("indexTitle")}</h1>
        <p className={styles.lead}>{t("indexLead")}</p>
      </header>
      <ul className={styles.months}>
        {MONTH_PAGES.map((n) => {
          // Same order as on the month's page: brights first, junk last.
          const cards = monthCards(n).sort(
            (a, b) => KIND_ORDER.indexOf(parseCard(a).kind) - KIND_ORDER.indexOf(parseCard(b).kind),
          );
          return (
            <li key={n}>
              <Link href={`/${locale}/months/${n}/`} className={styles.month}>
                {/* In Korean a month's name is its number ("1월"): no need to say it twice. */}
                {t("eyebrow", { n }) !== t(`${n}.name`) && (
                  <span className={styles.eyebrow}>{t("eyebrow", { n })}</span>
                )}
                <span className={styles.name}>
                  {t(`${n}.name`)} · {t(`${n}.flower`)}
                </span>
                <span className={styles.cards}>
                  {cards.map((id) => (
                    <Card key={id} id={id} locale={locale} />
                  ))}
                </span>
              </Link>
            </li>
          );
        })}
      </ul>
    </main>
  );
}
