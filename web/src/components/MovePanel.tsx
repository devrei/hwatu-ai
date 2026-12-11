"use client";

import { useLocale, useTranslations } from "next-intl";
import { useEffect, useRef, useState } from "react";

import { cardName } from "@/lib/cards";
import { at } from "@/lib/at";
import type { Decision, Move, Replay } from "@/lib/replay";
import { type Asked, askedBefore } from "@/lib/tools";

import styles from "./MovePanel.module.css";
import panel from "./Panel.module.css";

type View = "chat" | "move";

/**
 * What the players did and said. Two views: the chat, every turn so far as a
 * message with the tools it used underneath; or this move alone, in detail.
 */
export function MovePanel({ replay, step, names }: { replay: Replay; step: number; names: [string, string] }) {
  const t = useTranslations("move");
  const [view, setView] = useState<View>("chat");
  const text = useMoveText(names);
  // Screen readers hear only the newest move, from one place, whichever view is shown.
  const latest = step === 0 ? t("opening", { first: names[0] }) : text(at(replay.decisions, step - 1));
  return (
    <section className={panel.panel}>
      <p className="visually-hidden" aria-live="polite">
        {latest}
      </p>
      <div className={panel.titleRow}>
        <h2 className={panel.title}>{t("title")}</h2>
        <div className={styles.views} role="group" aria-label={t("view.label")}>
          {(["chat", "move"] as const).map((v) => (
            <button
              key={v}
              type="button"
              className={styles.viewButton}
              aria-pressed={view === v}
              onClick={() => setView(v)}
            >
              {t(`view.${v}`)}
            </button>
          ))}
        </div>
      </div>
      {view === "chat" ? (
        <ChatView replay={replay} step={step} names={names} />
      ) : (
        <MoveView replay={replay} step={step} names={names} />
      )}
    </section>
  );
}

/**
 * "gogo plays the January bright on the January junk." In the chat the name
 * is already above the message, so there it is left out: "Plays the …".
 */
function useMoveText(names: [string, string], chat = false) {
  const t = useTranslations(chat ? "move.chat" : "move");
  const locale = useLocale();
  return (d: Decision) => {
    const name = names[d.seat];
    const m = d.chosen;
    const card = m.card ? cardName(m.card, locale) : "";
    const target = m.target ? cardName(m.target, locale) : "";
    switch (m.action) {
      case "play":
        return target ? t("playOn", { name, card, target }) : t("play", { name, card });
      case "take":
        return t("take", { name, target });
      case "go":
        return t("go", { name });
      default:
        return t("stop", { name });
    }
  };
}

/** Every turn so far, oldest first, the newest at the bottom like a chat. */
function ChatView({ replay, step, names }: { replay: Replay; step: number; names: [string, string] }) {
  const t = useTranslations("move");
  const text = useMoveText(names, true);
  const log = useRef<HTMLOListElement>(null);
  const turns = replay.decisions.slice(0, step);

  // Keep the newest message in sight. Only the chat scrolls, never the page.
  useEffect(() => {
    const el = log.current;
    if (el) el.scrollTop = el.scrollHeight;
  }, [step]);

  return (
    <ol ref={log} className={styles.chat}>
      <li className={styles.system}>{t("opening", { first: names[0] })}</li>
      {turns.map((d, i) => {
        const asked = askedBefore(d);
        const latest = i === turns.length - 1;
        return (
          <li
            key={i}
            className={`${styles.message} ${d.seat === 0 ? styles.seat0 : styles.seat1} ${latest ? styles.latest : ""}`}
          >
            <span className={styles.who}>{names[d.seat]}</span>
            <div className={styles.bubble}>
              <span>{text(d)}</span>
              {d.options.length > 1 && d.why?.reason && (
                <span className={styles.reason} lang="en">
                  “{d.why.reason}”
                </span>
              )}
            </div>
            {asked.length > 0 && <ToolsUsed asked={asked} />}
            {!d.legal && <span className={panel.note}>{t("illegal")}</span>}
          </li>
        );
      })}
    </ol>
  );
}

/** This move alone: what happened, what the player said, how long it took. */
function MoveView({ replay, step, names }: { replay: Replay; step: number; names: [string, string] }) {
  const t = useTranslations("move");
  const text = useMoveText(names);
  if (step === 0) return <p className={panel.text}>{t("opening", { first: names[0] })}</p>;
  const d = at(replay.decisions, step - 1);
  const name = names[d.seat];
  const tries = d.why?.attempts ?? [];
  const refused = tries.filter((a) => a.problem).length;
  const ms = tries.reduce((s, a) => s + a.ms, 0);
  return (
    <div className={panel.list}>
      <p className={panel.text}>{text(d)}</p>
      {d.options.length === 1 ? (
        <p className={panel.note}>{t("forced")}</p>
      ) : (
        d.why?.reason && (
          <>
            <p className={panel.note}>{t("said", { name })}</p>
            <blockquote className={panel.quote} lang="en">
              {d.why.reason}
            </blockquote>
            <p className={panel.note}>
              {t("time", { s: (ms / 1000).toFixed(1) })}
              {refused > 0 && <> · {t("tries", { n: refused })}</>}
            </p>
          </>
        )
      )}
      {!d.legal && <p className={panel.note}>{t("illegal")}</p>}
    </div>
  );
}

/** The questions a player asked the engine before moving, shown under its message. */
function ToolsUsed({ asked }: { asked: Asked[] }) {
  const t = useTranslations("move.tools");
  const tAll = useTranslations();
  const locale = useLocale();
  const names = (ids: string[]) => ids.map((id) => cardName(id, locale)).join(", ");
  const move = (m: Move | null) => {
    if (!m) return "?";
    if (m.action === "go" || m.action === "stop") return t(m.action);
    const id = m.card ?? m.target;
    return id ? cardName(id, locale) : m.action;
  };
  return (
    <div className={styles.tools}>
      <span className={styles.toolsLabel}>{t("used", { n: asked.length })}</span>
      <ul className={styles.toolList}>
        {asked.map((a, i) => (
          <li key={i}>
            {a.tool === "score_if" && (
              <>
                <span className={styles.ask}>{t("scoreIf", { move: move(a.move) })}</span> →{" "}
                {a.captures.length
                  ? t("scoreIfAnswer", { cards: names(a.captures), now: a.now, after: a.after })
                  : t("scoreIfNothing", { now: a.now, after: a.after })}
              </>
            )}
            {a.tool === "unseen_cards" && (
              <>
                <span className={styles.ask}>{t("unseen", { month: tAll(`months.${a.month}.name`) })}</span> →{" "}
                {a.unseen.length ? names(a.unseen) : t("unseenNone")}
              </>
            )}
            {a.tool === "other" && <span className={styles.ask}>{t("other", { name: a.name })}</span>}
          </li>
        ))}
      </ul>
    </div>
  );
}
