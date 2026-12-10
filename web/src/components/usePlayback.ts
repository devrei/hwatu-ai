"use client";

import { type RefObject, useCallback, useEffect, useState } from "react";

const STEP_MS = 1600;

/** Auto-play speeds: 1× is one move every 1.6 s. */
export const SPEEDS = [0.5, 1, 2, 4] as const;
export type Speed = (typeof SPEEDS)[number];

/**
 * Where a replay is (step 0 is the deal, step n the board after the n-th
 * decision) and how it moves: buttons, auto-play, the keyboard and a shared
 * ?move= link.
 *
 * embedded: the player sits inside another page. Then the keys work only
 * while it has focus (root), so they never take over the page's scrolling,
 * and the address's ?move= belongs to the page, not to it.
 */
export function usePlayback(last: number, embedded: boolean, root: RefObject<HTMLElement | null>) {
  const [step, setStep] = useState(0);
  const [playing, setPlaying] = useState(false);
  const [speed, setSpeed] = useState<Speed>(1);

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
    const timer = setTimeout(() => setStep((s) => s + 1), STEP_MS / speed);
    return () => clearTimeout(timer);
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
  }, [go, step, last, togglePlay, embedded, root]);

  return { step, go, isPlaying, togglePlay, speed, setSpeed };
}
