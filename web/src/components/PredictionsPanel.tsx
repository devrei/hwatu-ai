"use client";

import { useTranslations } from "next-intl";

import type { Prediction } from "@/lib/replay";

import panel from "./Panel.module.css";
import styles from "./PredictionsPanel.module.css";

/** The spectators' latest forecasts: who they think wins, and how sure they are. */
export function PredictionsPanel({ predictions, turn }: { predictions: Prediction[]; turn: number | null }) {
  const t = useTranslations("predictions");
  if (predictions.length === 0) return null;
  return (
    <section className={panel.panel}>
      <div className={panel.titleRow}>
        <h2 className={panel.title}>{t("title")}</h2>
        <span className={panel.note}>{turn === null ? t("at0") : t("atGo", { turn })}</span>
      </div>
      <div className={panel.list}>
        {predictions.map((p) => (
          <div key={p.spectator} className={styles.row}>
            <div className={styles.who}>
              <span className={styles.name}>{p.spectator}</span>
              <span className={styles.pick}>
                {p.winner ? t("pick", { winner: p.winner, pct: Math.round(p.confidence * 100) }) : t("none")}
              </span>
            </div>
            {p.reason && (
              <span className={styles.reason} lang="en">
                “{p.reason}”
              </span>
            )}
          </div>
        ))}
      </div>
      <p className={panel.note}>{t("note")}</p>
    </section>
  );
}
