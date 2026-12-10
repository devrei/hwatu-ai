"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { useEffect, useState } from "react";

import { Card } from "@/components/Card";
import { cardName } from "@/lib/cards";
import { type DeckCard, loadEngine } from "@/lib/engine";
import { MONTH_PAGES } from "@/lib/months";

import styles from "./DeckExplorer.module.css";

const FILTERS = ["all", "bright", "animal", "ribbon", "junk"] as const;
type Filter = (typeof FILTERS)[number];

const matches = (c: DeckCard, f: Filter) => f === "all" || c.kind === f || (f === "junk" && c.kind === "double-junk");

/**
 * The 48 cards, month by month, as the engine knows them. A filter lights up
 * one kind; choosing a card says what it is worth.
 */
export function DeckExplorer() {
  const t = useTranslations("rules.deck");
  const tm = useTranslations("months");
  const locale = useLocale();
  const [deck, setDeck] = useState<DeckCard[] | null>(null);
  const [failed, setFailed] = useState(false);
  const [filter, setFilter] = useState<Filter>("all");
  const [chosen, setChosen] = useState<DeckCard | null>(null);

  useEffect(() => {
    loadEngine()
      .then((e) => setDeck(e.deck()))
      .catch(() => setFailed(true));
  }, []);

  if (failed) return <p className={styles.status}>{t("failed")}</p>;
  if (!deck) return <p className={styles.status}>{t("loading")}</p>;

  const months = Array.from({ length: 12 }, (_, i) => deck.filter((c) => c.month === i + 1));
  const count = (f: Filter) => deck.filter((c) => matches(c, f)).length;

  return (
    <div className={styles.explorer}>
      <div className={styles.filters} role="group" aria-label={t("filter")}>
        {FILTERS.map((f) => (
          <button key={f} type="button" className={styles.filter} aria-pressed={filter === f} onClick={() => setFilter(f)}>
            {t(`kinds.${f}`)} <span className={styles.count}>{count(f)}</span>
          </button>
        ))}
      </div>

      <div className={styles.months}>
        {months.map((cards, i) => (
          <div key={i} className={styles.month}>
            <div className={styles.monthName}>
              <span>{t("month", { n: i + 1 })}</span>
              <span className={styles.flower}>{t(`flowers.${i + 1}`)}</span>
            </div>
            <div className={styles.monthCards}>
              {cards.map((c) => (
                <button
                  key={c.id}
                  type="button"
                  className={styles.cardButton}
                  data-dim={!matches(c, filter) || undefined}
                  aria-pressed={chosen?.id === c.id}
                  onClick={() => setChosen(c)}
                >
                  <Card id={c.id} locale={locale} small />
                </button>
              ))}
            </div>
          </div>
        ))}
      </div>

      <div className={styles.detail} aria-live="polite">
        {chosen ? (
          <>
            <Card id={chosen.id} locale={locale} />
            <div className={styles.detailText}>
              <h3 className={styles.detailTitle}>{cardName(chosen.id, locale)}</h3>
              <p>{t(`about.${chosen.kind}`)}</p>
              {chosen.rain && <p>{t("about.rain")}</p>}
              {chosen.bird && <p>{t("about.bird")}</p>}
              {chosen.swing && <p>{t("about.swing")}</p>}
              {chosen.set && <p>{t(`about.set`, { set: t(`sets.${chosen.set.replace(" ", "")}`) })}</p>}
              {MONTH_PAGES.includes(chosen.month) && (
                <Link href={`/${locale}/months/${chosen.month}/`} className={styles.monthLink}>
                  {tm("link", { month: tm(`${chosen.month}.name`) })} →
                </Link>
              )}
            </div>
          </>
        ) : (
          <p className={styles.status}>{t("pick")}</p>
        )}
      </div>
    </div>
  );
}
