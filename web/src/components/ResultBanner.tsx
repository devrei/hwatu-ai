"use client";

import { useTranslations } from "next-intl";

import { other, type Replay } from "@/lib/replay";

import styles from "./ResultBanner.module.css";

/** Who won and what the loser pays, with each penalty that doubled it. */
export function ResultBanner({ replay, names }: { replay: Replay; names: [string, string] }) {
  const t = useTranslations("result");
  const r = replay.result;
  if (r.winner === -1) {
    return (
      <div className={styles.result} role="status">
        <span className={styles.resultMain}>{t("nagari")}</span>
      </div>
    );
  }
  const winner = names[r.winner];
  const loser = names[other(r.winner)];
  return (
    <div className={styles.result} role="status">
      <span className={styles.resultMain}>{t("won", { winner, loser, points: r.points })}</span>
      <span className={styles.resultNote}>{t("base", { base: r.base })}</span>
      {r.goBak && <span className={styles.resultNote}>{t("goBak", { loser })}</span>}
      {r.piBak && <span className={styles.resultNote}>{t("piBak", { loser })}</span>}
      {r.gwangBak && <span className={styles.resultNote}>{t("gwangBak", { loser })}</span>}
    </div>
  );
}
