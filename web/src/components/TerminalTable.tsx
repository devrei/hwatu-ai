"use client";

import { useLocale, useTranslations } from "next-intl";
import { useState } from "react";

import { parseCard } from "@/lib/cards";
import type { ShellReply } from "@/lib/engine";

import { Pile } from "./Board";
import { Card } from "./Card";
import styles from "./TerminalTable.module.css";

type Props = {
  view: NonNullable<ShellReply["view"]>;
  moves: ShellReply["moves"];
  over: boolean;
  /** Runs a move id through the shell, as if it had been typed. */
  onMove(id: string): void;
};

const NONE = new Set<string>();

/**
 * The practice game drawn as cards: the bot's hand face down, the table,
 * your hand and both piles. Tapping a card makes the move it stands for;
 * the shell does the rest, so the text log and the cards never disagree.
 */
export function TerminalTable({ view, moves, over, onMove }: Props) {
  const t = useTranslations("terminal");
  const locale = useLocale();
  const [pending, setPending] = useState<string | null>(null); // a hand card with two possible targets
  const [pointed, setPointed] = useState<string | null>(null);

  const month = (id: string) => parseCard(id).month;
  const playsOf = (card: string) => moves.filter((m) => m.move.action === "play" && m.move.card === card);
  const takes = moves.filter((m) => m.move.action === "take");
  // Table cards that can be tapped right now, and the move each one makes.
  const targets = new Map<string, string>();
  if (pending) for (const m of playsOf(pending)) if (m.move.target) targets.set(m.move.target, m.id);
  for (const m of takes) targets.set(m.move.target!, m.id);
  const lit = (id: string) => targets.has(id) || (!!pointed && month(id) === month(pointed));

  function move(id: string) {
    setPending(null);
    setPointed(null);
    onMove(id);
  }

  function chooseHand(card: string) {
    const ms = playsOf(card);
    const [only, ...more] = ms;
    if (only && more.length === 0) move(only.id);
    else if (only) setPending(pending === card ? null : card);
  }

  return (
    <div className={styles.felt}>
      <section className={styles.zone} aria-label={t("bot")}>
        <div className={styles.bar}>
          <span className={styles.name}>greedy</span>
          <span className={styles.badge}>{t("points", { n: view.theirScore })}</span>
          {view.theirGos > 0 && <span className={styles.badge}>{t("gos", { n: view.theirGos })}</span>}
          <span className={styles.muted}>{t("botHand", { n: view.theirHandCount })}</span>
        </div>
        <div className={styles.backs} aria-hidden="true">
          {Array.from({ length: view.theirHandCount }, (_, i) => (
            <span key={i} className={styles.back} />
          ))}
        </div>
        <Pile ids={view.theirPile} label={t("botPile")} lit={NONE} />
      </section>

      <section className={styles.zone} aria-label={t("table")}>
        <div className={styles.bar}>
          <span className={styles.name}>{t("table")}</span>
          <span className={styles.muted}>{t("drawLeft", { n: view.drawCount })}</span>
        </div>
        <div className={styles.row}>
          {view.table.map((id) =>
            targets.has(id) ? (
              <button key={id} type="button" className={styles.cardButton} onClick={() => move(targets.get(id)!)}>
                <Card id={id} locale={locale} lit />
              </button>
            ) : (
              <Card key={id} id={id} locale={locale} lit={lit(id)} />
            ),
          )}
          {view.flipped && (
            <span className={styles.flipped}>
              <Card id={view.flipped} locale={locale} lit />
              <span className={styles.muted}>{t("flipped")}</span>
            </span>
          )}
        </div>
        {pending && <p className={styles.prompt}>{t("chooseTarget")}</p>}
        {takes.length > 0 && <p className={styles.prompt}>{t("chooseFlip")}</p>}
      </section>

      <section className={styles.zone} aria-label={t("you")}>
        <div className={styles.bar}>
          <span className={styles.name}>{t("you")}</span>
          <span className={`${styles.badge} ${styles.mine}`}>{t("points", { n: view.myScore })}</span>
          {view.myGos > 0 && <span className={styles.badge}>{t("gos", { n: view.myGos })}</span>}
        </div>
        <div className={styles.row} role="group" aria-label={t("hand")}>
          {view.hand.map((id) => {
            const playable = !over && playsOf(id).length > 0;
            return (
              <button
                key={id}
                type="button"
                className={styles.cardButton}
                disabled={!playable}
                aria-pressed={pending === id}
                onMouseEnter={() => setPointed(id)}
                onMouseLeave={() => setPointed(null)}
                onFocus={() => setPointed(id)}
                onBlur={() => setPointed(null)}
                onClick={() => chooseHand(id)}
              >
                <Card id={id} locale={locale} />
              </button>
            );
          })}
        </div>
        <Pile ids={view.myPile} label={t("yourPile")} lit={NONE} />
      </section>
    </div>
  );
}
