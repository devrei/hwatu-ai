"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { useMemo, useRef } from "react";

import { at } from "@/lib/at";
import { forecastsAt, movedAt, reached, type Replay, replayFacts, shownLines } from "@/lib/replay";

import { Board } from "./Board";
import { CommentaryPanel } from "./CommentaryPanel";
import { LobbyPanel } from "./LobbyPanel";
import { MovePanel } from "./MovePanel";
import { PredictionsPanel } from "./PredictionsPanel";
import { ResultBanner } from "./ResultBanner";

import styles from "./ReplayViewer.module.css";
import { ShareMove } from "./ShareMove";
import { SPEEDS, usePlayback } from "./usePlayback";

/**
 * Plays a recorded game one decision at a time. Step 0 is the deal; step n
 * is the board after the n-th decision. Everything shown comes from the
 * replay file: no move, line or forecast is generated here.
 *
 * embedded: shown inside another page (the landing page's demo). Then the
 * arrow keys work only while the player has focus, so they never take over
 * the page's scrolling, and a link leads to the full page.
 */
export function ReplayViewer({ replay, id, embedded = false }: { replay: Replay; id: string; embedded?: boolean }) {
  const t = useTranslations("replay");
  const tGames = useTranslations("games");
  const locale = useLocale();
  const { names, model, date } = replayFacts(replay);
  const title = tGames("vs", { a: names[0], b: names[1] });
  const last = replay.frames.length - 1;
  const root = useRef<HTMLElement>(null);
  const { step, go, isPlaying, togglePlay, speed, setSpeed } = usePlayback(last, embedded, root);

  const frame = at(replay.frames, step);
  const isLast = step === last;
  const lit = useMemo(() => movedAt(replay, step), [replay, step]);
  const lines = shownLines(replay).filter((l) => reached(l.eventSeq, frame, isLast));
  const forecasts = forecastsAt(replay, step);

  const Root = embedded ? "section" : "main";
  return (
    <Root
      ref={root}
      className={embedded ? styles.embedded : styles.page}
      tabIndex={embedded ? -1 : undefined}
      aria-label={embedded ? title : undefined}
    >
      <div className={styles.top}>
        <div>
          {!embedded && (
            <Link href={`/${locale}/games/`} className={styles.back}>
              ← {t("back")}
            </Link>
          )}
          {embedded ? <h3 className={styles.title}>{title}</h3> : <h1 className={styles.title}>{title}</h1>}
        </div>
        <span className={styles.recorded}>{t("recorded", { model, date })}</span>
        {embedded && (
          <Link href={`/${locale}/replays/${id}/`} className={styles.fullPage}>
            {t("fullPage")} →
          </Link>
        )}
      </div>

      <div className={styles.playback}>
        {/* The controls sit above both columns: on screen without scrolling, and the board and the chat still start level. */}
        <div className={styles.controls}>
          <button type="button" className={styles.button} onClick={() => go(0)} disabled={step === 0} aria-label={t("start")}>
            ⏮
          </button>
          <button type="button" className={styles.button} onClick={() => go(step - 1)} disabled={step === 0} aria-label={t("prev")}>
            ◀
          </button>
          <button
            type="button"
            className={`${styles.button} ${styles.primary}`}
            onClick={togglePlay}
          >
            {isPlaying ? t("pause") : t("play")}
          </button>
          <button type="button" className={styles.button} onClick={() => go(step + 1)} disabled={isLast} aria-label={t("next")}>
            ▶
          </button>
          <button type="button" className={styles.button} onClick={() => go(last)} disabled={isLast} aria-label={t("end")}>
            ⏭
          </button>
          <input
            type="range"
            className={styles.slider}
            min={0}
            max={last}
            value={step}
            onChange={(e) => go(Number(e.target.value))}
            aria-label={t("slider")}
            aria-valuetext={t("step", { n: step, total: last })}
          />
          <span className={styles.step}>{t("step", { n: step, total: last })}</span>
          <div className={styles.speeds} role="group" aria-label={t("speed")}>
            {SPEEDS.map((s) => (
              <button
                key={s}
                type="button"
                className={styles.speed}
                aria-pressed={speed === s}
                onClick={() => setSpeed(s)}
              >
                {s === 0.5 ? "½" : s}×
              </button>
            ))}
          </div>
          <ShareMove id={id} step={step} title={title} buttonClass={styles.button} />
        </div>
        <p className={styles.keys}>{embedded ? t("keysEmbedded") : t("keys")}</p>
      </div>

      <div className={styles.layout}>
        <div className={styles.main}>
          <Board frame={frame} names={names} lit={lit} over={isLast} />
          {isLast && <ResultBanner replay={replay} names={names} />}
        </div>

        <aside className={styles.aside}>
          <MovePanel replay={replay} step={step} names={names} />
          {replay.commentary && (
            <CommentaryPanel
              lines={lines}
              commentator={replay.commentary.commentator}
              judge={replay.commentary.judgeModel}
            />
          )}
          <PredictionsPanel predictions={forecasts.predictions} turn={forecasts.turn} />
          {replay.lobby && <LobbyPanel lobby={replay.lobby} />}
        </aside>
      </div>
    </Root>
  );
}
