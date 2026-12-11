"use client";

import { useLocale, useTranslations } from "next-intl";
import { useEffect, useState } from "react";

import { withBase } from "@/lib/base";

import styles from "./ShareMove.module.css";

/** After a click: the link was copied, or copying was refused and the link is shown to copy by hand. */
type Note = { copied: true } | { link: string } | null;

/**
 * A link to this replay at this move. Phones get their own share sheet;
 * elsewhere the link is copied, and shown if copying is not allowed.
 * buttonClass: the look of the controls it sits among.
 */
export function ShareMove({ id, step, title, buttonClass }: { id: string; step: number; title: string; buttonClass?: string | undefined }) {
  const t = useTranslations("replay.share");
  const locale = useLocale();
  const [note, setNote] = useState<Note>(null);

  // "Link copied" fades after a moment; a link to copy by hand stays.
  useEffect(() => {
    if (!note || !("copied" in note)) return;
    const timer = setTimeout(() => setNote(null), 2500);
    return () => clearTimeout(timer);
  }, [note]);

  async function share() {
    const url = new URL(withBase(`/${locale}/replays/${id}/`), window.location.origin);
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
      setNote({ copied: true });
    } catch {
      setNote({ link });
    }
  }

  return (
    <span className={styles.share}>
      <button type="button" className={buttonClass} onClick={share}>
        {step > 0 ? t("move", { n: step }) : t("game")}
      </button>
      <span className={styles.shareStatus} role="status">
        {note && ("copied" in note ? t("copied") : <>{t("copy")} <code>{note.link}</code></>)}
      </span>
    </span>
  );
}
