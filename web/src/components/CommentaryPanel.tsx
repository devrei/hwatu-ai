"use client";

import { useLocale, useTranslations } from "next-intl";
import { useState } from "react";

import type { CommentaryLine } from "@/lib/replay";

import styles from "./CommentaryPanel.module.css";
import panel from "./Panel.module.css";

/**
 * The commentator's lines so far, newest first. Lines are recorded in English
 * and Korean: a Korean page shows Korean first, every other page English,
 * and the other language can be shown under it.
 */
export function CommentaryPanel(props: { lines: CommentaryLine[]; commentator: string; judge?: string | undefined }) {
  const { lines, commentator, judge } = props;
  const t = useTranslations("commentary");
  const locale = useLocale();
  const [both, setBoth] = useState(true);
  const korean = locale === "ko";
  const first = (l: CommentaryLine) => (korean ? l.ko : l.en);
  const second = (l: CommentaryLine) => (korean ? l.en : l.ko);
  return (
    <section className={panel.panel}>
      <div className={panel.titleRow}>
        <h2 className={panel.title}>{t("title")}</h2>
        <span className={panel.note}>{t("by", { name: commentator })}</span>
      </div>
      <label className={styles.toggle}>
        <input type="checkbox" checked={both} onChange={(e) => setBoth(e.target.checked)} />
        {korean ? t("english") : t("korean")}
      </label>
      <div className={panel.list} aria-live="polite">
        {lines.length === 0 && <p className={panel.note}>{t("waiting")}</p>}
        {[...lines].reverse().map((l, i) => (
          <div key={l.beat} className={`${styles.line} ${i === 0 ? styles.latest : ""}`}>
            <span lang={korean ? "ko" : "en"}>{first(l)}</span>
            {both && (
              <span className={styles.second} lang={korean ? "en" : "ko"}>
                {second(l)}
              </span>
            )}
          </div>
        ))}
      </div>
      {judge && <p className={panel.note}>{t("checked", { judge })}</p>}
    </section>
  );
}
