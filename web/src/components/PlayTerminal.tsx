"use client";

import { useLocale, useTranslations } from "next-intl";
import { type FormEvent, type KeyboardEvent, useEffect, useRef, useState } from "react";

import { cardName, parseCard } from "@/lib/cards";
import { loadEngine, type Seen, type Shell, type ShellReply } from "@/lib/engine";

import { Card } from "./Card";

import styles from "./PlayTerminal.module.css";
import { TerminalTable } from "./TerminalTable";

type Entry = { command?: string; reply: ShellReply };
const MAX_COMMAND_LENGTH = 256;

/**
 * A button in the corner that opens a full-screen terminal: a game against
 * the greedy bot, run by the same Go commands as `go run ./cmd/hwatu`, with
 * the cards drawn beside the text. Wide screens show both; a phone switches
 * between them.
 * The engine prints English, as the command-line program does; the frame
 * around it follows the page's language. The game carries on while the
 * terminal is closed.
 */
export function PlayTerminal() {
  const t = useTranslations("terminal");
  const dialog = useRef<HTMLDialogElement>(null);
  const input = useRef<HTMLInputElement>(null);
  const log = useRef<HTMLDivElement>(null);
  const shell = useRef<Shell | null>(null);
  const history = useRef<string[]>([]);
  const back = useRef(0); // how far back in history the arrow keys are
  const [entries, setEntries] = useState<Entry[]>([]);
  const [last, setLast] = useState<ShellReply | null>(null); // the latest reply that knew the game
  const [pane, setPane] = useState<"cards" | "text">("cards");
  const moves = last?.moves ?? [];
  const [line, setLine] = useState("");
  const [status, setStatus] = useState<"idle" | "loading" | "ready" | "failed">("idle");

  useEffect(() => () => shell.current?.end(), []);
  // Braces matter: newer browsers return a promise from scrollIntoView, and
  // an effect may return only a clean-up function.
  useEffect(() => {
    log.current?.lastElementChild?.scrollIntoView({ block: "start" });
  }, [entries]);
  // Type straight away with a keyboard; on a phone the keyboard would cover the move buttons.
  function focusInput() {
    if (matchMedia("(pointer: fine)").matches) input.current?.focus();
  }
  useEffect(() => {
    if (status === "ready") focusInput();
  }, [status]);

  function run(command: string, echo = true) {
    if (!shell.current) return;
    const reply = shell.current.run(command);
    if (reply.quit) {
      close();
      return;
    }
    setEntries((es) => [...es, echo ? { command, reply } : { reply }]);
    if (reply.view) setLast(reply);
  }

  function open() {
    dialog.current?.showModal();
    if (status === "ready") focusInput();
    if (status !== "idle" && status !== "failed") return;
    setStatus("loading");
    loadEngine()
      .then((engine) => {
        shell.current = engine.newShell();
        setStatus("ready");
        run("new", false);
      })
      .catch(() => setStatus("failed"));
  }

  function close() {
    dialog.current?.close();
  }

  function submit(e: FormEvent) {
    e.preventDefault();
    const command = line.trim();
    if (command.length > MAX_COMMAND_LENGTH) return;
    setLine("");
    back.current = 0;
    if (!command) return;
    history.current.push(command);
    run(command);
  }

  // Up and down walk through earlier commands, as in a terminal.
  function recall(e: KeyboardEvent<HTMLInputElement>) {
    if (e.key !== "ArrowUp" && e.key !== "ArrowDown") return;
    e.preventDefault();
    const h = history.current;
    back.current = Math.max(0, Math.min(h.length, back.current + (e.key === "ArrowUp" ? 1 : -1)));
    setLine(h[h.length - back.current] ?? ""); // back 0 is past the end: an empty line
  }

  return (
    <>
      <button type="button" className={styles.fab} onClick={open} aria-haspopup="dialog">
        <span className={styles.prompt} aria-hidden="true">
          &gt;_
        </span>
        {t("open")}
      </button>
      <dialog ref={dialog} className={styles.dialog} aria-labelledby="terminal-title">
        <div className={styles.frame}>
          <header className={styles.top}>
            <div>
              <h2 id="terminal-title" className={styles.title}>
                {t("title")}
              </h2>
              <p className={styles.note}>{t("note")}</p>
            </div>
            <button type="button" className={styles.close} onClick={close}>
              {t("close")}
            </button>
          </header>

          <div className={styles.switch} role="group" aria-label={t("show")}>
            {(["cards", "text"] as const).map((p) => (
              <button key={p} type="button" aria-pressed={pane === p} onClick={() => setPane(p)}>
                {t(p)}
              </button>
            ))}
          </div>

          <div className={styles.body} data-pane={pane}>
            <div className={styles.cards}>
              {last?.view && (
                <TerminalTable view={last.view} moves={moves} over={!!last.over} onMove={(id) => run(id)} />
              )}
            </div>
            <div ref={log} className={styles.log} role="log">
              {status === "loading" && <p className={styles.status}>{t("loading")}</p>}
              {status === "failed" && <p className={styles.status}>{t("failed")}</p>}
              {entries.map((e, i) => (
                <div key={i} className={styles.entry}>
                  {e.command && (
                    <p className={styles.echo}>
                      <span aria-hidden="true">hwatu&gt; </span>
                      {e.command}
                    </p>
                  )}
                  <pre className={e.reply.error ? styles.error : styles.out}>{e.reply.text}</pre>
                </div>
              ))}
            </div>
          </div>

          {moves.length > 0 && (
            <div className={styles.moves} role="group" aria-label={t("moves")}>
              {moves.map((m) => (
                <button key={m.id} type="button" className={styles.move} onClick={() => run(m.id)}>
                  <b className={styles.moveId}>{m.id}</b>
                  <MoveCards move={m} view={last?.view} />
                </button>
              ))}
            </div>
          )}

          <form className={styles.line} onSubmit={submit}>
            <label htmlFor="terminal-input" className={styles.prompt}>
              hwatu&gt;
            </label>
            <input
              ref={input}
              id="terminal-input"
              className={styles.input}
              value={line}
              maxLength={MAX_COMMAND_LENGTH}
              onChange={(e) => setLine(e.target.value.slice(0, MAX_COMMAND_LENGTH))}
              onKeyDown={recall}
              disabled={status !== "ready"}
              aria-label={t("input")}
              autoComplete="off"
              autoCapitalize="off"
              spellCheck={false}
              enterKeyHint="send"
            />
            <button type="submit" className={styles.run} disabled={status !== "ready"}>
              {t("run")}
            </button>
          </form>
        </div>
      </dialog>
    </>
  );
}

/**
 * A move as cards: the card played (or flipped) and what it takes, each
 * named underneath in the page's language, so playing teaches the names.
 * Go and stop have no cards and keep their words.
 */
function MoveCards({ move, view }: { move: ShellReply["moves"][number]; view: Seen | undefined }) {
  const locale = useLocale();
  const { action, card, target } = move.move;
  let played: string | undefined;
  let taken: string[] = [];
  if (action === "play" && card) {
    played = card;
    const month = parseCard(card).month;
    taken = target ? [target] : (view?.table.filter((id) => parseCard(id).month === month) ?? []);
  } else if (action === "take" && target) {
    played = view?.flipped;
    taken = [target];
  }
  if (!played) return <span className={styles.moveWord}>{move.label}</span>;

  const named = (id: string) => (
    <span key={id} className={styles.moveCard}>
      <Card id={id} locale={locale} small />
      {/* The picture already carries the name for screen readers. */}
      <span aria-hidden="true">{cardName(id, locale)}</span>
    </span>
  );
  return (
    <span className={styles.moveCards}>
      {named(played)}
      {taken.length > 0 && (
        <>
          <span className={styles.arrow} aria-hidden="true">
            →
          </span>
          {taken.map(named)}
        </>
      )}
    </span>
  );
}
