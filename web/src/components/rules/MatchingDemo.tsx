"use client";

import { useLocale, useTranslations } from "next-intl";
import { useEffect, useRef, useState } from "react";

import { Card } from "@/components/Card";
import { cardName, parseCard } from "@/lib/cards";
import { type Game, type GameState, loadEngine } from "@/lib/engine";
import { narrate, type Step } from "@/lib/narrate";

import styles from "./MatchingDemo.module.css";

// A deal whose first hand shows every case: cards with no match, with one
// (the March ribbon can take the March bright) and with two (plum).
const SEED = 1;

/**
 * A real game against the greedy bot, from a deal chosen to show matching.
 * Pointing at a card in your hand lights the table cards of its month;
 * playing it shows, step by step, what the engine did.
 */
export function MatchingDemo() {
  const t = useTranslations("rules.matching");
  const locale = useLocale();
  const game = useRef<Game | null>(null);
  const [state, setState] = useState<GameState | null>(null);
  const [steps, setSteps] = useState<Step[]>([]);
  const [pointed, setPointed] = useState<string | null>(null);
  const [pending, setPending] = useState<string | null>(null); // a hand card with two possible targets
  const [failed, setFailed] = useState(false);

  // False once the demo has left the page, so a late engine load starts no game.
  const mounted = useRef(false);

  function deal() {
    loadEngine()
      .then((e) => {
        if (!mounted.current) return;
        game.current?.end();
        game.current = e.newGame(SEED, true);
        setState(game.current.start);
        setSteps([]);
        setPending(null);
      })
      .catch(() => setFailed(true));
  }
  useEffect(() => {
    mounted.current = true;
    deal();
    return () => {
      mounted.current = false;
      game.current?.end();
      game.current = null;
    };
  }, []);

  if (failed) return <p className={styles.status}>{t("failed")}</p>;
  if (!state) return <p className={styles.status}>{t("loading")}</p>;

  const { view } = state;
  const month = (id: string) => parseCard(id).month;
  const play = (moveId: string) => {
    const next = game.current!.play(moveId);
    setState(next);
    setSteps(narrate(next.events, next.seat, next.view.flipped));
    setPending(null);
    setPointed(null);
  };

  const playsOf = (card: string) => state.moves.filter((m) => m.move.action === "play" && m.move.card === card);
  const takes = state.moves.filter((m) => m.move.action === "take");
  const calls = state.moves.filter((m) => m.move.action === "go" || m.move.action === "stop");
  // Table cards that can be chosen right now, and the move each one makes.
  const targets = new Map<string, string>();
  if (pending) for (const m of playsOf(pending)) targets.set(m.move.target!, m.id);
  for (const m of takes) targets.set(m.move.target!, m.id);

  function chooseHand(card: string) {
    const ms = playsOf(card);
    const [only, ...more] = ms;
    if (only && more.length === 0) play(only.id);
    else if (only) setPending(card);
  }

  const lit = (id: string) =>
    targets.has(id) || (!!pointed && month(id) === month(pointed)) || (!!view.flipped && month(id) === month(view.flipped));
  const names = (ids: string[]) => ids.map((id) => cardName(id, locale)).join(", ");

  return (
    <div className={styles.demo}>
      <ul className={styles.rule}>
        {(["none", "one", "two", "three", "flip"] as const).map((k) => (
          <li key={k}>{t(`rule.${k}`)}</li>
        ))}
      </ul>

      <div className={styles.felt}>
        <div className={styles.zone}>
          <span className={styles.label}>
            {t("table")} · {t("drawLeft", { n: view.drawCount })}
          </span>
          <div className={styles.row}>
            {view.table.map((id) =>
              targets.has(id) ? (
                <button key={id} type="button" className={styles.cardButton} onClick={() => play(targets.get(id)!)}>
                  <Card id={id} locale={locale} lit />
                </button>
              ) : (
                <Card key={id} id={id} locale={locale} lit={lit(id)} />
              ),
            )}
            {view.flipped && (
              <span className={styles.flipped}>
                <Card id={view.flipped} locale={locale} lit />
                <span className={styles.label}>{t("flipped")}</span>
              </span>
            )}
          </div>
        </div>

        <div className={styles.zone}>
          <span className={styles.label}>{t("hand")}</span>
          <div className={styles.row}>
            {view.hand.map((id) => {
              const playable = playsOf(id).length > 0;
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
        </div>
      </div>

      <div className={styles.side}>
        {pending && <p className={styles.prompt}>{t("chooseTarget", { card: cardName(pending, locale) })}</p>}
        {takes.length > 0 && <p className={styles.prompt}>{t("chooseFlip")}</p>}
        {calls.length > 0 && (
          <div className={styles.calls}>
            {calls.map((m) => (
              <button key={m.id} type="button" className={styles.button} onClick={() => play(m.id)}>
                {t(m.move.action as "go" | "stop")}
              </button>
            ))}
          </div>
        )}

        <h3 className={styles.title}>{t("happened")}</h3>
        {steps.length === 0 ? (
          <p className={styles.status}>{t("start")}</p>
        ) : (
          <ol className={styles.steps} aria-live="polite">
            {steps.map((s, i) => (
              <li key={i} className={styles.step} data-who={s.who}>
                <span className={styles.cards}>
                  {s.cards.map((id) => (
                    <Card key={id} id={id} locale={locale} small />
                  ))}
                </span>
                <span>{t(`steps.${s.key}`, { who: t(s.who), side: s.who, cards: names(s.cards), score: s.score ?? 0 })}</span>
              </li>
            ))}
          </ol>
        )}
        {state.over && (
          <p className={styles.prompt}>
            {state.winner ? t("over", { winner: state.winner === "you" ? t("you") : t("them"), side: state.winner, points: state.result!.points }) : t("steps.nagari")}
          </p>
        )}
        <p className={styles.score}>{t("score", { me: view.myScore, them: view.theirScore })}</p>
        <button type="button" className={styles.button} onClick={deal}>
          {t("again")}
        </button>
      </div>
    </div>
  );
}
