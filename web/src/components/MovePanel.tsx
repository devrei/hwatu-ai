"use client";

import { useLocale, useTranslations } from "next-intl";

import { cardName } from "@/lib/cards";
import type { Replay } from "@/lib/replay";

import styles from "./Panel.module.css";

/** What happened in this step, and what the player said about it. */
export function MovePanel({ replay, step, names }: { replay: Replay; step: number; names: [string, string] }) {
  const t = useTranslations("move");
  const locale = useLocale();
  if (step === 0) {
    return (
      <section className={styles.panel}>
        <h2 className={styles.title}>{t("title")}</h2>
        <p className={styles.text}>{t("opening", { first: names[0] })}</p>
      </section>
    );
  }
  const d = replay.decisions[step - 1];
  const name = names[d.seat];
  const m = d.chosen;
  const card = m.card ? cardName(m.card, locale) : "";
  const target = m.target ? cardName(m.target, locale) : "";
  let text: string;
  switch (m.action) {
    case "play":
      text = target ? t("playOn", { name, card, target }) : t("play", { name, card });
      break;
    case "take":
      text = t("take", { name, target });
      break;
    case "go":
      text = t("go", { name });
      break;
    default:
      text = t("stop", { name });
  }
  const tries = d.why?.attempts ?? [];
  const refused = tries.filter((a) => a.problem).length;
  const ms = tries.reduce((s, a) => s + a.ms, 0);
  return (
    <section className={styles.panel} aria-live="polite">
      <h2 className={styles.title}>{t("title")}</h2>
      <p className={styles.text}>{text}</p>
      {d.options.length === 1 ? (
        <p className={styles.note}>{t("forced")}</p>
      ) : (
        d.why?.reason && (
          <>
            <p className={`${styles.note}`}>{t("said", { name })}</p>
            <blockquote className={styles.quote} lang="en">
              {d.why.reason}
            </blockquote>
            <p className={styles.note}>
              {t("time", { s: (ms / 1000).toFixed(1) })}
              {refused > 0 && <> · {t("tries", { n: refused })}</>}
            </p>
          </>
        )
      )}
      {!d.legal && <p className={styles.note}>{t("illegal")}</p>}
    </section>
  );
}
