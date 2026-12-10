"use client";

import { useLocale, useTranslations } from "next-intl";
import { useEffect, useState } from "react";

import { Card } from "@/components/Card";
import { type DeckCard, type Engine, loadEngine, type Points } from "@/lib/engine";

import styles from "./PointsCalculator.module.css";

const GROUPS = ["bright", "animal", "ribbon", "junk"] as const;
type Group = (typeof GROUPS)[number];
const groupOf = (c: DeckCard): Group => (c.kind === "double-junk" ? "junk" : c.kind);

const ROWS = ["brights", "animals", "ribbons", "junk", "godori", "redPoem", "blue", "grass"] as const;
type Row = (typeof ROWS)[number];

const PRESETS = ["brights", "rain", "godori", "redPoem", "junk", "swing"] as const;
type Preset = (typeof PRESETS)[number];

/** Each preset picks its cards from the engine's own deck data. */
function preset(deck: DeckCard[], p: Preset): string[] {
  const ids = (cards: DeckCard[]) => cards.map((c) => c.id);
  const brights = deck.filter((c) => c.kind === "bright");
  const junk = deck.filter((c) => c.kind === "junk");
  switch (p) {
    case "brights":
      return ids(brights.filter((c) => !c.rain).slice(0, 3));
    case "rain":
      return ids([...brights.filter((c) => !c.rain).slice(0, 2), ...brights.filter((c) => c.rain)]);
    case "godori":
      return ids(deck.filter((c) => c.bird));
    case "redPoem":
      return ids(deck.filter((c) => c.set === "red poem"));
    case "junk":
      return ids(junk.slice(0, 10));
    case "swing":
      return ids([...junk.slice(0, 9), ...deck.filter((c) => c.swing)]);
  }
}

/**
 * Build a captured pile and watch the engine score it. Only captured cards
 * score in Go-Stop, and 7 points lets a player stop and win.
 */
export function PointsCalculator() {
  const t = useTranslations("rules.points");
  const locale = useLocale();
  const [engine, setEngine] = useState<Engine | null>(null);
  const [deck, setDeck] = useState<DeckCard[]>([]);
  const [pile, setPile] = useState<string[]>([]);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    loadEngine()
      .then((e) => {
        setEngine(e);
        setDeck(e.deck());
      })
      .catch(() => setFailed(true));
  }, []);

  if (failed) return <p className={styles.status}>{t("failed")}</p>;
  if (!engine) return <p className={styles.status}>{t("loading")}</p>;

  const points: Points = engine.score(pile);
  const inPile = new Set(pile);
  const toggle = (id: string) => setPile((p) => (p.includes(id) ? p.filter((x) => x !== id) : [...p, id]));
  const count = (g: Group) => deck.filter((c) => inPile.has(c.id) && groupOf(c) === g).length;

  return (
    <div className={styles.calc}>
      <div className={styles.presets} role="group" aria-label={t("presetsLabel")}>
        {PRESETS.map((p) => (
          <button key={p} type="button" className={styles.preset} onClick={() => setPile(preset(deck, p))}>
            {t(`presets.${p}`)}
          </button>
        ))}
        <button type="button" className={styles.preset} onClick={() => setPile([])}>
          {t("clear")}
        </button>
      </div>

      <div className={styles.picker}>
        {GROUPS.map((g) => (
          <div key={g} className={styles.group}>
            <span className={styles.groupName}>
              {t(`groups.${g}`)} <span className={styles.muted}>{t("picked", { n: count(g) })}</span>
            </span>
            <div className={styles.groupCards}>
              {deck
                .filter((c) => groupOf(c) === g)
                .map((c) => (
                  <button
                    key={c.id}
                    type="button"
                    className={styles.cardButton}
                    aria-pressed={inPile.has(c.id)}
                    onClick={() => toggle(c.id)}
                  >
                    <Card id={c.id} locale={locale} small />
                  </button>
                ))}
            </div>
          </div>
        ))}
      </div>

      <div className={styles.score}>
        <table className={styles.table}>
          <tbody>
            {ROWS.map((r: Row) => (
              <tr key={r} data-scores={points[r] > 0 || undefined}>
                <th scope="row">{t(`rows.${r}.name`)}</th>
                <td className={styles.rule}>{t(`rows.${r}.rule`)}</td>
                <td className={styles.value}>{points[r]}</td>
              </tr>
            ))}
          </tbody>
          <tfoot>
            <tr>
              <th scope="row">{t("total")}</th>
              <td />
              <td className={styles.value}>{points.total}</td>
            </tr>
          </tfoot>
        </table>
        {pile.some((id) => deck.find((c) => c.id === id)?.swing) && (
          <p className={styles.note}>{points.swingAsJunk ? t("swing.junk") : t("swing.animal")}</p>
        )}
        <div className={styles.meter} role="img" aria-label={t("meter", { total: points.total })}>
          <div className={styles.fill} style={{ width: `${Math.min(points.total / 7, 1) * 100}%` }} />
        </div>
        <p className={styles.note}>{points.total >= 7 ? t("canStop") : t("toGo", { n: 7 - points.total })}</p>
      </div>
    </div>
  );
}
