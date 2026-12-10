"use client";

import { useTranslations } from "next-intl";

import { type Replay, shortName } from "@/lib/replay";

import styles from "./LobbyPanel.module.css";
import panel from "./Panel.module.css";

/** Before the game: each agent's chosen role and its reason, folded away by default. */
export function LobbyPanel({ lobby }: { lobby: NonNullable<Replay["lobby"]> }) {
  const t = useTranslations("lobby");
  return (
    <details className={panel.panel}>
      <summary className={panel.title}>{t("title")}</summary>
      <p className={panel.note}>{t("note")}</p>
      <div className={panel.list}>
        {lobby.map((c) => (
          <div key={c.name} className={styles.lobbyRow}>
            <span>
              <strong>{shortName(c.name)}</strong> · <span className={styles.role}>{t(c.given as "player")}</span>
            </span>
            <span className={panel.note} lang="en">
              “{c.reason}”
            </span>
          </div>
        ))}
      </div>
    </details>
  );
}
