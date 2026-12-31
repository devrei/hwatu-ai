"use client";

import { useLocale, useTranslations } from "next-intl";

import { groupPile } from "@/lib/cards";
import type { Frame } from "@/lib/replay";

import styles from "./Board.module.css";
import { Card } from "./Card";

/**
 * The whole table at one frame. A replay is watched after the game, so both
 * hands are shown face up, sorted by month so matching cards sit together.
 * `lit` holds the cards that moved in this step.
 */
export function Board({ frame, names, lit, over }: { frame: Frame; names: [string, string]; lit: Set<string>; over: boolean }) {
  const t = useTranslations("replay");
  const locale = useLocale();
  const seat = (s: 0 | 1) => (
    <section className={`${styles.seat} ${s === 0 ? styles.seat0 : styles.seat1}`} aria-label={names[s]}>
      <div className={styles.seatBar}>
        <span className={styles.avatar} aria-hidden>
          {names[s][0]}
        </span>
        <span className={styles.name}>{names[s]}</span>
        <span className={styles.badge}>{t("points", { n: frame.scores[s] })}</span>
        {frame.gos[s] > 0 && <span className={`${styles.badge} ${styles.go}`}>{t("gos", { n: frame.gos[s] })}</span>}
        {!over && frame.turn === s && <span className={styles.toMove}>● {t("turn")}</span>}
      </div>
      <div className={styles.row} role="group" aria-label={t("hand", { name: names[s] })}>
        {[...frame.hands[s]].sort().map((id) => (
          <Card key={id} id={id} locale={locale} lit={lit.has(id)} />
        ))}
      </div>
      <Pile ids={frame.piles[s]} label={t("pile", { name: names[s] })} lit={lit} />
    </section>
  );

  return (
    <div className={styles.board}>
      {seat(1)}
      <section className={styles.middle} aria-label={t("table")}>
        <div className={styles.middleBar}>
          <span>{t("table")}</span>
          <span>{t("draw", { n: frame.drawCount })}</span>
        </div>
        <div className={styles.row}>
          {[...frame.table].sort().map((id) => (
            <Card key={id} id={id} locale={locale} lit={lit.has(id)} />
          ))}
        </div>
        {frame.flipped && (
          <div className={styles.flipped}>
            <Card id={frame.flipped} locale={locale} small lit />
            {t("flipped")}
          </div>
        )}
      </section>
      {seat(0)}
    </div>
  );
}

/** A captured pile, grouped by kind. The practice terminal shows piles this way too. */
export function Pile({ ids, label, lit }: { ids: string[]; label: string; lit: Set<string> }) {
  const t = useTranslations("replay");
  const locale = useLocale();
  const groups = groupPile(ids);
  return (
    <div className={styles.pile} role="group" aria-label={label}>
      {(["bright", "animal", "ribbon", "junk"] as const).map((k) => (
        <div key={k} className={styles.group}>
          <span className={styles.groupLabel}>
            {t(`kinds.${k}`)} · {groups[k].length}
          </span>
          <div className={styles.groupCards}>
            {groups[k].map((id) => (
              <Card key={id} id={id} locale={locale} small lit={lit.has(id)} />
            ))}
          </div>
        </div>
      ))}
    </div>
  );
}
