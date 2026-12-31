import { getTranslations } from "next-intl/server";

import { loadTokens } from "@/lib/load";
import { contrast, PAIRS, THEMES } from "@/lib/tokens";

import styles from "./page.module.css";

// The design page's foundations. Every value shown is read from tokens.css
// when the site is built, so the page cannot drift from the site.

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

/** Each colour in all three themes side by side, then the contrast of every promised pair. */
export async function ColourSection() {
  const t = await getTranslations("design");
  const tokens = loadTokens();
  return (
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
                {THEMES.map((theme) => {
                  // tokens.test.ts checks every theme has these; a gap shows as a dash, not a crash.
                  const [a, b] = [tokens.themes[theme][fg], tokens.themes[theme][bg]];
                  return <td key={theme}>{a && b ? `${contrast(a, b).toFixed(1)}:1` : "—"}</td>;
                })}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}

/** The display face, then the six text sizes, largest first. */
export async function TypeSection() {
  const t = await getTranslations("design");
  const shared = loadTokens().shared;
  return (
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
  );
}

/** The spacing scale, each step drawn at its width. */
export async function SpaceSection() {
  const t = await getTranslations("design");
  const shared = loadTokens().shared;
  return (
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
  );
}

/** Corner sizes, the control height and the card widths, each drawn. */
export async function ShapeSection() {
  const t = await getTranslations("design");
  const shared = loadTokens().shared;
  return (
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
  );
}

/** The four widths where the layout changes, and what changes. */
export async function BreakpointsSection() {
  const t = await getTranslations("design");
  return (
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
  );
}
