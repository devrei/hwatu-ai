import { getTranslations } from "next-intl/server";

import { Card } from "@/components/Card";
import { MovePanel } from "@/components/MovePanel";
import moveStyles from "@/components/MovePanel.module.css";
import panel from "@/components/Panel.module.css";
import viewer from "@/components/ReplayViewer.module.css";
import deck from "@/components/rules/DeckExplorer.module.css";
import header from "@/components/SiteHeader.module.css";
import { LANGUAGES, routing } from "@/i18n/routing";
import { loadReplay } from "@/lib/load";
import { replayFacts } from "@/lib/replay";
import { THEMES } from "@/lib/tokens";

import landing from "../page.module.css";
import month from "../months/[month]/page.module.css";

import styles from "./page.module.css";
import { Specimen } from "./Specimen";

// The chat example: professor's first move in a real recorded game, where it used a tool.
const CHAT_GAME = "2026-12-10-professor-tools-vs-greedy";

// The design page's component sections. Each example is the real component,
// or the real CSS Module classes with example content.

export async function NavigationSection({ locale }: { locale: string }) {
  const t = await getTranslations("design");
  const th = await getTranslations("header");
  const tm = await getTranslations("months");
  return (
    <section id="navigation" className={styles.section}>
      <h2 className={styles.heading}>{t("nav.navigation")}</h2>
      <div className={styles.specimens}>
        <Specimen name="tabs" code="SiteHeader · .navLink">
          <div className={styles.row}>
            {(["games", "rules", "cards", "how"] as const).map((k) => (
              <span key={k} className={header.navLink}>
                {th(k)}
              </span>
            ))}
          </div>
        </Specimen>
        <Specimen name="pickers" code="SiteHeader · .select">
          <div className={styles.row}>
            <label className={header.field}>
              {th("language")}
              <select className={header.select} defaultValue={locale}>
                {routing.locales.map((l) => (
                  <option key={l} value={l}>
                    {LANGUAGES[l]}
                  </option>
                ))}
              </select>
            </label>
            <label className={header.field}>
              {th("theme")}
              <select className={header.select} defaultValue="gold">
                {THEMES.map((theme) => (
                  <option key={theme} value={theme}>
                    {th(theme)}
                  </option>
                ))}
              </select>
            </label>
          </div>
        </Specimen>
        <Specimen name="monthNav" code="months · .monthLink">
          <div className={styles.row}>
            <span className={month.monthLink}>
              <span className={month.monthDir}>← {tm("prev")}</span>
              {tm("1.name")} · {tm("1.flower")}
            </span>
            <span className={`${month.monthLink} ${month.monthNext}`}>
              <span className={month.monthDir}>{tm("next")} →</span>
              {tm("3.name")} · {tm("3.flower")}
            </span>
          </div>
        </Specimen>
      </div>
    </section>
  );
}

export async function ControlsSection() {
  const t = await getTranslations("design");
  const tr = await getTranslations("replay");
  const tv = await getTranslations("move.view");
  const td = await getTranslations("rules.deck");
  return (
    <section id="controls" className={styles.section}>
      <h2 className={styles.heading}>{t("nav.controls")}</h2>
      <div className={styles.specimens}>
        <Specimen name="links" code="home · .primary .secondary">
          <div className={styles.row}>
            <span className={landing.primary}>{tr("play")}</span>
            <span className={landing.secondary}>{tr("back")}</span>
          </div>
        </Specimen>
        <Specimen name="filters" code="DeckExplorer · .filter">
          <div className={deck.filters}>
            {(
              [
                ["all", 48],
                ["bright", 5],
                ["animal", 9],
              ] as const
            ).map(([kind, n]) => (
              <button key={kind} type="button" className={deck.filter} aria-pressed={kind === "all"}>
                {td(`kinds.${kind}`)} <span className={deck.count}>{n}</span>
              </button>
            ))}
          </div>
        </Specimen>
        <Specimen name="playback" code="ReplayViewer · .button .primary" wide>
          <div className={viewer.controls}>
            <button type="button" className={viewer.button} disabled>
              ⏮
            </button>
            <button type="button" className={viewer.button}>
              ◀
            </button>
            <button type="button" className={`${viewer.button} ${viewer.primary}`}>
              {tr("play")}
            </button>
            <button type="button" className={viewer.button}>
              ▶
            </button>
            <button type="button" className={viewer.button}>
              ⏭
            </button>
          </div>
        </Specimen>
        <Specimen name="switch" code="MovePanel · .views  ·  ReplayViewer · .speeds">
          <div className={styles.row}>
            <div className={moveStyles.views}>
              <button type="button" className={moveStyles.viewButton} aria-pressed="true">
                {tv("chat")}
              </button>
              <button type="button" className={moveStyles.viewButton} aria-pressed="false">
                {tv("move")}
              </button>
            </div>
            <div className={viewer.speeds}>
              {["½", "1", "2", "4"].map((s) => (
                <button key={s} type="button" className={viewer.speed} aria-pressed={s === "1"}>
                  {s}×
                </button>
              ))}
            </div>
          </div>
        </Specimen>
      </div>
    </section>
  );
}

export async function ContentSection({ locale }: { locale: string }) {
  const t = await getTranslations("design");
  const tr = await getTranslations("replay");
  const chat = loadReplay(CHAT_GAME);
  const { names, model, date } = replayFacts(chat);
  return (
    <section id="content" className={styles.section}>
      <h2 className={styles.heading}>{t("nav.content")}</h2>
      <div className={styles.specimens}>
        <Specimen name="cards" code="Card · small / large">
          <div className={styles.cardsRow}>
            <Card id="01-bright" locale={locale} small />
            <Card id="01-bright" locale={locale} />
            <Card id="01-bright" locale={locale} large />
          </div>
        </Specimen>
        <Specimen name="recorded" code="ReplayViewer · .recorded">
          <div className={styles.row}>
            <span className={viewer.recorded}>{tr("recorded", { model, date })}</span>
          </div>
        </Specimen>
        <Specimen name="panel" code="Panel · .panel .titleRow .note">
          <section className={panel.panel}>
            <div className={panel.titleRow}>
              <h3 className={panel.title}>{t("specimens.panel.name")}</h3>
              <span className={panel.note}>{t("specimens.panel.used")}</span>
            </div>
            <p className={panel.text}>{t("specimens.panel.body")}</p>
          </section>
        </Specimen>
        <Specimen name="chat" code="MovePanel · .message .tools">
          <MovePanel replay={chat} step={1} names={names} />
        </Specimen>
      </div>
    </section>
  );
}
