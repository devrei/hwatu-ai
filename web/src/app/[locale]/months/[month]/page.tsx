import Link from "next/link";
import { notFound } from "next/navigation";
import { getTranslations, setRequestLocale } from "next-intl/server";

import { Card } from "@/components/Card";
import { routing } from "@/i18n/routing";
import { KIND_ORDER, parseCard, RAIN_BRIGHT, SWING_ANIMAL } from "@/lib/cards";
import { monthCards } from "@/lib/load";
import { pageMetadata } from "@/lib/meta";
import {
  CHECKED,
  citedSources,
  HISTORY,
  MONTH_PAGES,
  MONTH_STORY,
  type Paragraph,
  SOURCES,
  type SourceKey,
} from "@/lib/months";

import styles from "./page.module.css";

/** One page per month that has its story written, in each language. */
export function generateStaticParams() {
  return routing.locales.flatMap((locale) =>
    MONTH_PAGES.map((m) => ({ locale, month: String(m) })),
  );
}

export async function generateMetadata({
  params,
}: PageProps<"/[locale]/months/[month]">) {
  const { locale, month } = await params;
  const t = await getTranslations({ locale });
  if (!MONTH_STORY[Number(month)]) return {};
  return pageMetadata({
    locale,
    path: `months/${month}/`,
    title: `${t(`months.${month}.name`)} · ${t(`months.${month}.flower`)} — ${t("meta.title")}`,
    description: t(`months.${month}.lead`),
    siteName: t("meta.title"),
    image: `/${locale}/months/${month}/og.png`,
  });
}

/** A month's four cards, what each counts for, its story and the deck's history, with sources. */
export default async function MonthPage({
  params,
}: PageProps<"/[locale]/months/[month]">) {
  const { locale, month } = await params;
  const n = Number(month);
  const story = MONTH_STORY[n];
  if (!story) notFound();
  setRequestLocale(locale);
  const t = await getTranslations();
  const m = (key: string) => t(`months.${n}.${key}`);
  const at = MONTH_PAGES.indexOf(n);
  const prev = MONTH_PAGES[at - 1];
  const next = MONTH_PAGES[at + 1];

  // Sources are numbered by first citation across the whole page.
  const sources = citedSources([...story, ...HISTORY]);
  const cite = (p: Paragraph) => (
    <>
      {p.sources.map((s) => {
        const i = sources.indexOf(s) + 1;
        return (
          <sup key={s} className={styles.cite}>
            <a href={`#source-${s}`} aria-label={t("months.cite", { n: i })}>
              [{i}]
            </a>
          </sup>
        );
      })}
    </>
  );

  return (
    <main className={styles.page}>
      <Link href={`/${locale}/months/`} className={styles.back}>
        ← {t("months.back")}
      </Link>
      <header className={styles.head}>
        {/* In Korean a month's name is its number ("1월"): no need to say it twice. */}
        {t("months.eyebrow", { n }) !== m("name") && <p className={styles.eyebrow}>{t("months.eyebrow", { n })}</p>}
        <h1 className={styles.title}>
          {m("name")} · {m("flower")}
        </h1>
        <p className={styles.korean} lang="ko">
          {m("korean")}
        </p>
        <p className={styles.lead}>{m("lead")}</p>
      </header>

      <section aria-labelledby="cards" className={styles.section}>
        <h2 id="cards" className={styles.heading}>
          {t("months.cardsTitle")}
        </h2>
        <ul className={styles.cards}>
          {monthCards(n)
            .sort(
              (a, b) =>
                KIND_ORDER.indexOf(parseCard(a).kind) -
                KIND_ORDER.indexOf(parseCard(b).kind),
            )
            .map((id) => {
              const { kind } = parseCard(id);
              return (
                <li key={id} className={styles.card}>
                  <Card id={id} locale={locale} large />
                  <div className={styles.cardText}>
                    <p>{m(`cards.${kind}`)}</p>
                    <p className={styles.counts}>
                      <span className={styles.countsLabel}>
                        {t("months.counts")}
                      </span>{" "}
                      {t(`rules.deck.about.${kind}`)}
                      {id === RAIN_BRIGHT && <> {t("rules.deck.about.rain")}</>}
                      {id === SWING_ANIMAL && <> {t("rules.deck.about.swing")}</>}
                    </p>
                  </div>
                </li>
              );
            })}
        </ul>
      </section>

      <section aria-labelledby="story" className={styles.section}>
        <h2 id="story" className={styles.heading}>
          {m("storyTitle")}
        </h2>
        {story.map((p) => (
          <p key={p.key} className={styles.text}>
            {m(`story.${p.key}`)}
            {cite(p)}
          </p>
        ))}
      </section>

      <section aria-labelledby="history" className={styles.section}>
        <h2 id="history" className={styles.heading}>
          {t("months.historyTitle")}
        </h2>
        {HISTORY.map((p) => (
          <p key={p.key} className={styles.text}>
            {t(`months.history.${p.key}`)}
            {cite(p)}
          </p>
        ))}
      </section>

      <section aria-labelledby="sources" className={styles.section}>
        <h2 id="sources" className={styles.heading}>
          {t("months.sourcesTitle")}
        </h2>
        <ol className={styles.sources}>
          {sources.map((s: SourceKey) => (
            <li key={s} id={`source-${s}`}>
              <a href={SOURCES[s].url} rel="noreferrer">
                {SOURCES[s].title}
              </a>{" "}
              — {SOURCES[s].work}
            </li>
          ))}
        </ol>
        <p className={styles.note}>{t("months.checked", { date: CHECKED })}</p>
      </section>

      {(prev || next) && (
        <nav aria-label={t("months.nav")} className={styles.months}>
          {prev ? (
            <Link
              href={`/${locale}/months/${prev}/`}
              className={styles.monthLink}
            >
              <span className={styles.monthDir}>← {t("months.prev")}</span>
              {t(`months.${prev}.name`)} · {t(`months.${prev}.flower`)}
            </Link>
          ) : (
            <span />
          )}
          {next && (
            <Link
              href={`/${locale}/months/${next}/`}
              className={`${styles.monthLink} ${styles.monthNext}`}
            >
              <span className={styles.monthDir}>{t("months.next")} →</span>
              {t(`months.${next}.name`)} · {t(`months.${next}.flower`)}
            </Link>
          )}
        </nav>
      )}
    </main>
  );
}
