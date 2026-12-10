import { getTranslations, setRequestLocale } from "next-intl/server";
import type { ReactNode } from "react";

import { Card } from "@/components/Card";
import { MovePanel } from "@/components/MovePanel";
import moveStyles from "@/components/MovePanel.module.css";
import panel from "@/components/Panel.module.css";
import viewer from "@/components/ReplayViewer.module.css";
import deck from "@/components/rules/DeckExplorer.module.css";
import header from "@/components/SiteHeader.module.css";
import { LANGUAGES, routing } from "@/i18n/routing";
import { loadReplay, loadTokens } from "@/lib/load";
import { messageMetadata } from "@/lib/meta";
import { replayFacts } from "@/lib/replay";
import { contrast, PAIRS, THEMES } from "@/lib/tokens";

import landing from "../page.module.css";
import month from "../months/[month]/page.module.css";

import { DesignNav, type NavItem } from "./DesignNav";
import styles from "./page.module.css";

const PRINCIPLES = ["cards", "forecasts", "labelled", "tokens", "breathe", "readable"] as const;
const COLOUR_GROUPS = {
  surfaces: ["bg", "surface", "table", "line", "frame"],
  text: ["text", "muted"],
  accents: ["accent", "on-accent", "accent-2", "on-accent-2"],
  cards: ["card-back"],
} as const;
const SIZES = ["2xl", "xl", "lg", "base", "sm", "xs"];
const SPACES = ["1", "2", "3", "4", "5", "6", "8", "10", "12", "16", "20"];
const SHAPES = ["radius-card", "radius-control", "radius-panel", "radius-pill", "control-height", "card-w", "card-w-small"] as const;
const BREAKPOINTS = ["phone", "rules", "design", "replay"] as const;

// The chat example: professor's first move in a real recorded game, where it used a tool.
const CHAT_GAME = "2026-12-10-professor-tools-vs-greedy";

export async function generateMetadata({ params }: PageProps<"/[locale]/design">) {
  return messageMetadata((await params).locale, "design/", "design.title", "design.lead");
}

/**
 * The design system, read top-down: principles, components, foundations.
 * Every example uses the real component or its real CSS Module; every value
 * is read from tokens.css when the site is built.
 */
export default async function Design({ params }: PageProps<"/[locale]/design">) {
  const { locale } = await params;
  setRequestLocale(locale);
  const t = await getTranslations("design");
  const tr = await getTranslations("replay");
  const th = await getTranslations("header");
  const tm = await getTranslations("months");
  const tv = await getTranslations("move.view");
  const td = await getTranslations("rules.deck");
  const tokens = loadTokens();
  const shared = tokens.shared;
  const chat = loadReplay(CHAT_GAME);
  const chatFacts = replayFacts(chat);
  const chatNames = chatFacts.names;

  const nav: NavItem[] = [
    { id: "start", label: t("nav.start") },
    { group: t("nav.components") },
    { id: "navigation", label: t("nav.navigation") },
    { id: "controls", label: t("nav.controls") },
    { id: "content", label: t("nav.content") },
    { group: t("nav.foundations") },
    { id: "colour", label: t("nav.colour") },
    { id: "type", label: t("nav.type") },
    { id: "space", label: t("nav.space") },
    { id: "shape", label: t("nav.shape") },
    { id: "breakpoints", label: t("nav.breakpoints") },
  ];

  /** One component: its name, where its styles live, what it is for and where it is used, then the live example. */
  const specimen = (key: string, code: string, stage: ReactNode, wide = false) => (
    <figure className={`${styles.specimen} ${wide ? styles.wide : ""}`}>
      <figcaption>
        <b>{t(`specimens.${key}.name`)}</b>
        <code>{code}</code>
        <span>{t(`specimens.${key}.body`)}</span>
        <em>
          <strong>{t("usedOn")}</strong> {t(`specimens.${key}.used`)}
        </em>
      </figcaption>
      {/* Examples only: inert, so they cannot be focused or clicked. */}
      <div className={styles.stage} inert>
        {stage}
      </div>
    </figure>
  );

  return (
    <div className={styles.ds}>
      <DesignNav items={nav} label={t("contents")} />

      <main className={styles.body}>
        <section id="start" className={styles.section}>
          <p className={styles.eyebrow}>{t("title")}</p>
          <h1 className={styles.title}>{t("heading")}</h1>
          <p className={styles.lede}>{t("lead")}</p>
          <ul className={styles.principles}>
            {PRINCIPLES.map((k) => (
              <li key={k}>
                <b>{t(`principles.${k}.title`)}</b>
                <span>{t(`principles.${k}.body`)}</span>
              </li>
            ))}
          </ul>
        </section>

        <section id="navigation" className={styles.section}>
          <h2 className={styles.heading}>{t("nav.navigation")}</h2>
          <div className={styles.specimens}>
            {specimen(
              "tabs",
              "SiteHeader · .navLink",
              <div className={styles.row}>
                {(["games", "rules", "cards", "how"] as const).map((k) => (
                  <span key={k} className={header.navLink}>
                    {th(k)}
                  </span>
                ))}
              </div>,
            )}
            {specimen(
              "pickers",
              "SiteHeader · .select",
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
              </div>,
            )}
            {specimen(
              "monthNav",
              "months · .monthLink",
              <div className={styles.row}>
                <span className={month.monthLink}>
                  <span className={month.monthDir}>← {tm("prev")}</span>
                  {tm("1.name")} · {tm("1.flower")}
                </span>
                <span className={`${month.monthLink} ${month.monthNext}`}>
                  <span className={month.monthDir}>{tm("next")} →</span>
                  {tm("3.name")} · {tm("3.flower")}
                </span>
              </div>,
            )}
          </div>
        </section>

        <section id="controls" className={styles.section}>
          <h2 className={styles.heading}>{t("nav.controls")}</h2>
          <div className={styles.specimens}>
            {specimen(
              "links",
              "home · .primary .secondary",
              <div className={styles.row}>
                <span className={landing.primary}>{tr("play")}</span>
                <span className={landing.secondary}>{tr("back")}</span>
              </div>,
            )}
            {specimen(
              "filters",
              "DeckExplorer · .filter",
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
              </div>,
            )}
            {specimen(
              "playback",
              "ReplayViewer · .button .primary",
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
              </div>,
              true,
            )}
            {specimen(
              "switch",
              "MovePanel · .views  ·  ReplayViewer · .speeds",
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
              </div>,
            )}
          </div>
        </section>

        <section id="content" className={styles.section}>
          <h2 className={styles.heading}>{t("nav.content")}</h2>
          <div className={styles.specimens}>
            {specimen(
              "cards",
              "Card · small / large",
              <div className={styles.cardsRow}>
                <Card id="01-bright" locale={locale} small />
                <Card id="01-bright" locale={locale} />
                <Card id="01-bright" locale={locale} large />
              </div>,
            )}
            {specimen(
              "recorded",
              "ReplayViewer · .recorded",
              <div className={styles.row}>
                <span className={viewer.recorded}>
                  {tr("recorded", { model: chatFacts.model, date: chatFacts.date })}
                </span>
              </div>,
            )}
            {specimen(
              "panel",
              "Panel · .panel .titleRow .note",
              <section className={panel.panel}>
                <div className={panel.titleRow}>
                  <h3 className={panel.title}>{t("specimens.panel.name")}</h3>
                  <span className={panel.note}>{t("specimens.panel.used")}</span>
                </div>
                <p className={panel.text}>{t("specimens.panel.body")}</p>
              </section>,
            )}
            {specimen("chat", "MovePanel · .message .tools", <MovePanel replay={chat} step={1} names={chatNames} />)}
          </div>
        </section>

        <section id="colour" className={styles.section}>
          <h2 className={styles.heading}>{t("nav.colour")}</h2>
          <p className={styles.lede}>{t("colourLead")}</p>
          {Object.entries(COLOUR_GROUPS).map(([group, names]) => (
            <div key={group} className={styles.swatchGroup}>
              <h3 className={styles.subheading}>{t(`colourGroups.${group}`)}</h3>
              <ul className={styles.swatches}>
                {names.map((name) => (
                  <li key={name}>
                    {/* Each stripe sets its own theme, so var() resolves to that theme's colour. */}
                    <span className={styles.swatch} aria-hidden="true">
                      {THEMES.map((theme) => (
                        <i key={theme} data-theme={theme} style={{ background: `var(--${name})` }} />
                      ))}
                    </span>
                    <code>--{name}</code>
                    <small>{THEMES.map((theme) => tokens.themes[theme][name]).join(" · ")}</small>
                  </li>
                ))}
              </ul>
            </div>
          ))}

          <h3 className={styles.subheading}>{t("contrastTitle")}</h3>
          <p className={styles.lede}>{t("contrastLead")}</p>
          <div className={styles.tableWrap}>
            <table className={styles.table}>
              <thead>
                <tr>
                  <th scope="col">{t("pair")}</th>
                  {THEMES.map((theme) => (
                    <th key={theme} scope="col">
                      {t(`themeNames.${theme}`)}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {PAIRS.map(([fg, bg]) => (
                  <tr key={`${fg}-${bg}`}>
                    <th scope="row">
                      <code>{t("pairName", { fg: `--${fg}`, bg: `--${bg}` })}</code>
                    </th>
                    {THEMES.map((theme) => (
                      <td key={theme}>
                        {contrast(tokens.themes[theme][fg], tokens.themes[theme][bg]).toFixed(1)}:1
                      </td>
                    ))}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>

        <section id="type" className={styles.section}>
          <h2 className={styles.heading}>{t("nav.type")}</h2>
          <p className={styles.lede}>{t("typeLead")}</p>
          <ol className={styles.ladder}>
            <li>
              <span className={styles.displaySample}>화투 Hwatu Arena</span>
              <span className={styles.rungName}>
                <code>--font-display</code>
                <small>{t("fonts.display")}</small>
              </span>
            </li>
            {SIZES.map((s) => (
              <li key={s}>
                <span className={styles.typeSample} style={{ fontSize: `var(--text-${s})` }}>
                  {t("sample")}
                </span>
                <span className={styles.rungName}>
                  <code>--text-{s}</code>
                  <small>{shared[`text-${s}`]}</small>
                </span>
              </li>
            ))}
          </ol>
          <p className={styles.hint}>{t("fonts.sans")}</p>
        </section>

        <section id="space" className={styles.section}>
          <h2 className={styles.heading}>{t("nav.space")}</h2>
          <p className={styles.lede}>{t("spaceLead")}</p>
          <ol className={styles.ladder}>
            {SPACES.map((s) => (
              <li key={s}>
                <span className={styles.bar} style={{ width: `var(--space-${s})` }} aria-hidden="true" />
                <span className={styles.rungName}>
                  <code>--space-{s}</code>
                  <small>{shared[`space-${s}`]}</small>
                </span>
              </li>
            ))}
          </ol>
        </section>

        <section id="shape" className={styles.section}>
          <h2 className={styles.heading}>{t("nav.shape")}</h2>
          <p className={styles.lede}>{t("shapeLead")}</p>
          <div className={styles.shapes}>
            {SHAPES.map((name) => {
              const v = `var(--${name})`;
              const style = name.startsWith("radius")
                ? { borderRadius: v }
                : name === "control-height"
                  ? { height: v, width: "6rem" }
                  : { width: v, height: `calc(${v} * 1.5)` };
              return (
                <figure key={name} className={styles.shape}>
                  <span className={styles.shapeBox} style={style} aria-hidden="true" />
                  <figcaption>
                    <code>--{name}</code>
                    <small>{shared[name]}</small>
                    <small>{t(`shapeNotes.${name}`)}</small>
                  </figcaption>
                </figure>
              );
            })}
          </div>
        </section>

        <section id="breakpoints" className={styles.section}>
          <h2 className={styles.heading}>{t("nav.breakpoints")}</h2>
          <p className={styles.lede}>{t("breakpointsLead")}</p>
          <ul className={styles.breakpoints}>
            {BREAKPOINTS.map((k) => (
              <li key={k}>
                <b>{t(`breakpoints.${k}.width`)}</b>
                <span>{t(`breakpoints.${k}.body`)}</span>
              </li>
            ))}
          </ul>
        </section>
      </main>
    </div>
  );
}
