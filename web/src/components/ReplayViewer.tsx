"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";

import { modelOf, reached, type Replay, shortName, shownLines } from "@/lib/replay";

import { Board } from "./Board";
import { CommentaryPanel } from "./CommentaryPanel";
import { MovePanel } from "./MovePanel";
import panel from "./Panel.module.css";
import { PredictionsPanel } from "./PredictionsPanel";
import styles from "./ReplayViewer.module.css";

const STEP_MS = 1600;

// Auto-play speeds: 1× is one move every STEP_MS.
const SPEEDS = [0.5, 1, 2, 4] as const;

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
  const tl = useTranslations("lobby");
  const tGames = useTranslations("games");
  const locale = useLocale();
  const names: [string, string] = [shortName(replay.seats[0]), shortName(replay.seats[1])];
  const last = replay.frames.length - 1;
  const [step, setStep] = useState(0);
  const [playing, setPlaying] = useState(false);
  const [speed, setSpeed] = useState<(typeof SPEEDS)[number]>(1);
  const root = useRef<HTMLElement>(null);

  const go = useCallback((n: number) => setStep(Math.max(0, Math.min(last, n))), [last]);

  // A shared link names its move (?move=12): the full page opens there.
  useEffect(() => {
    if (embedded) return;
    const n = Number(new URLSearchParams(window.location.search).get("move"));
    if (!Number.isInteger(n) || n <= 0) return;
    // The page is built at move 0; jump once the browser has it.
    const frame = requestAnimationFrame(() => go(n));
    return () => cancelAnimationFrame(frame);
  }, [embedded, go]);

  // Auto-play advances one step at a time; at the last move it simply stops.
  const isPlaying = playing && step < last;
  useEffect(() => {
    if (!isPlaying) return;
    const id = setTimeout(() => setStep((s) => s + 1), STEP_MS / speed);
    return () => clearTimeout(id);
  }, [isPlaying, step, speed]);

  // Play or pause; at the last move, play again from the deal.
  const togglePlay = useCallback(() => {
    const atEnd = step === last;
    if (atEnd) go(0);
    setPlaying(atEnd || !isPlaying);
  }, [step, last, isPlaying, go]);

  // Keyboard: arrows step, space plays or pauses, Home and End jump.
  // A full page listens everywhere; an embedded player only inside itself.
  useEffect(() => {
    const target: HTMLElement | Window | null = embedded ? root.current : window;
    if (!target) return;
    function onKey(e: Event) {
      if (!(e instanceof KeyboardEvent)) return;
      const el = e.target instanceof Element ? e.target : null;
      if (el?.closest("input, select, textarea")) return;
      // A focused button, link or <summary> already answers space; the arrows still step.
      if (e.key === " " && el?.closest("button, a, summary")) return;
      if (e.key === "ArrowRight") go(step + 1);
      else if (e.key === "ArrowLeft") go(step - 1);
      else if (e.key === "Home") go(0);
      else if (e.key === "End") go(last);
      else if (e.key === " ") togglePlay();
      else return;
      e.preventDefault();
    }
    target.addEventListener("keydown", onKey);
    return () => target.removeEventListener("keydown", onKey);
  }, [go, step, last, togglePlay, embedded]);

  const frame = replay.frames[step];
  const isLast = step === last;

  // Cards that moved in this step: everything named by its events.
  const lit = useMemo(() => {
    const from = step === 0 ? 0 : replay.frames[step - 1].eventSeq;
    return new Set(replay.events.slice(from, frame.eventSeq).flatMap((e) => e.cards ?? []));
  }, [replay, step, frame.eventSeq]);

  const lines = shownLines(replay).filter((l) => reached(l.eventSeq, frame, isLast));

  // The latest moment the spectators were asked about, and their answers then.
  const predictions = replay.predictions ?? [];
  const moments = [...new Set(predictions.map((p) => p.eventSeq))].filter((s) => reached(s, frame, isLast));
  const moment = moments.length ? Math.max(...moments) : null;
  const current = predictions.filter((p) => p.eventSeq === moment);
  const momentTurn = moment ? replay.events[moment]?.turn ?? null : null;

  const model = replay.seats.map(modelOf).find(Boolean) ?? "";
  const Root = embedded ? "section" : "main";
  return (
    <Root
      ref={root}
      className={embedded ? styles.embedded : styles.page}
      tabIndex={embedded ? -1 : undefined}
      aria-label={embedded ? tGames("vs", { a: names[0], b: names[1] }) : undefined}
    >
      <div className={styles.top}>
        <div>
          {!embedded && (
            <Link href={`/${locale}/games/`} className={styles.back}>
              ← {t("back")}
            </Link>
          )}
          {embedded ? (
            <h3 className={styles.title}>
              {tGames("vs", { a: names[0], b: names[1] })}
            </h3>
          ) : (
            <h1 className={styles.title}>
              {tGames("vs", { a: names[0], b: names[1] })}
            </h1>
          )}
        </div>
        <span className={styles.recorded}>{t("recorded", { model, date: replay.recorded.slice(0, 10) })}</span>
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
          <ShareMove id={id} step={step} title={tGames("vs", { a: names[0], b: names[1] })} />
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
          <PredictionsPanel predictions={current} turn={momentTurn} />
          {replay.lobby && (
            <details className={panel.panel}>
              <summary className={panel.title}>{tl("title")}</summary>
              <p className={panel.note}>{tl("note")}</p>
              <div className={panel.list}>
                {replay.lobby.map((c) => (
                  <div key={c.name} className={styles.lobbyRow}>
                    <span>
                      <strong>{shortName(c.name)}</strong> · <span className={styles.role}>{tl(c.given as "player")}</span>
                    </span>
                    <span className={panel.note} lang="en">
                      “{c.reason}”
                    </span>
                  </div>
                ))}
              </div>
            </details>
          )}
        </aside>
      </div>
    </Root>
  );
}

function ResultBanner({ replay, names }: { replay: Replay; names: [string, string] }) {
  const t = useTranslations("result");
  const r = replay.result;
  if (r.winner < 0) {
    return (
      <div className={styles.result} role="status">
        <span className={styles.resultMain}>{t("nagari")}</span>
      </div>
    );
  }
  const winner = names[r.winner];
  const loser = names[1 - r.winner];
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

/**
 * A link to this replay at this move. Phones get their own share sheet;
 * elsewhere the link is copied, and shown if copying is not allowed.
 */
function ShareMove({ id, step, title }: { id: string; step: number; title: string }) {
  const t = useTranslations("replay.share");
  const locale = useLocale();
  const [status, setStatus] = useState<"" | "copied" | string>("");

  useEffect(() => {
    if (status !== "copied") return;
    const timer = setTimeout(() => setStatus(""), 2500);
    return () => clearTimeout(timer);
  }, [status]);

  async function share() {
    const base = process.env.NEXT_PUBLIC_BASE_PATH ?? "";
    const url = new URL(`${base}/${locale}/replays/${id}/`, window.location.origin);
    if (step > 0) url.searchParams.set("move", String(step));
    const link = url.toString();
    if (navigator.share && window.matchMedia("(pointer: coarse)").matches) {
      try {
        await navigator.share({ title, url: link });
      } catch {
        // Closing the share sheet is not an error worth showing.
      }
      return;
    }
    try {
      await navigator.clipboard.writeText(link);
      setStatus("copied");
    } catch {
      setStatus(link);
    }
  }

  return (
    <span className={styles.share}>
      <button type="button" className={styles.button} onClick={share}>
        {step > 0 ? t("move", { n: step }) : t("game")}
      </button>
      <span className={styles.shareStatus} role="status">
        {status === "copied" ? t("copied") : status && <>{t("copy")} <code>{status}</code></>}
      </span>
    </span>
  );
}
