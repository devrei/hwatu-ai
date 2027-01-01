import "server-only";

import { readFileSync } from "node:fs";
import path from "node:path";

import type { ReactElement, ReactNode } from "react";
import { ImageResponse } from "next/og";
import sharp from "sharp";

import { loadTokens } from "./load";

// Share images (Open Graph), drawn once per page when the site is built.
// The image renderer reads PNG but not WebP, and only TTF/OTF/WOFF fonts, so
// the committed WebP card art is converted to PNG here.

export const OG_SIZE = { width: 1200, height: 630 };

/** The Spotlight Gold colours, read from tokens.css like the rest of the site. */
export function ogColours() {
  const gold = loadTokens().themes.gold;
  return { bg: gold.bg, surface: gold.surface, text: gold.text, muted: gold.muted, accent: gold.accent, line: gold.line, shadow: gold["card-shadow"] };
}

const ART = path.join(process.cwd(), "..", "assets", "cards");

/** A card as a PNG data URL, at the width it is drawn. */
export async function cardImage(id: string, width: number): Promise<string> {
  const png = await sharp(readFileSync(path.join(ART, `${id}.webp`)))
    .resize({ width: Math.round(width * 2) })
    .png()
    .toBuffer();
  return `data:image/png;base64,${png.toString("base64")}`;
}

const FONT_DIR = path.join(process.cwd(), "assets", "fonts");
const fonts = [
  { name: "Noto Sans KR", data: readFileSync(path.join(FONT_DIR, "NotoSansKR-Regular.otf")), weight: 400 as const, style: "normal" as const },
  { name: "Noto Sans KR", data: readFileSync(path.join(FONT_DIR, "NotoSansKR-Bold.otf")), weight: 700 as const, style: "normal" as const },
  { name: "Black Han Sans", data: readFileSync(path.join(FONT_DIR, "BlackHanSans-Regular.ttf")), weight: 400 as const, style: "normal" as const },
];

/** Every share image's frame: the brand at the top, a footnote at the bottom. */
export function OgFrame({ children, foot }: { children: ReactNode; foot: string }) {
  const c = ogColours();
  return (
    <div
      style={{
        width: "100%",
        height: "100%",
        display: "flex",
        flexDirection: "column",
        justifyContent: "space-between",
        padding: "56px 72px",
        background: c.bg,
        color: c.text,
        fontFamily: "Noto Sans KR",
      }}
    >
      <div style={{ display: "flex", alignItems: "baseline", gap: 16, fontFamily: "Black Han Sans", fontSize: 40 }}>
        <span style={{ color: c.accent }}>화투</span>
        <span>Hwatu Arena</span>
      </div>
      {children}
      <div style={{ display: "flex", fontSize: 24, color: c.muted }}>{foot}</div>
    </div>
  );
}

/** Cards in a slightly overlapping, fanned row. */
export function CardFan({ srcs, width }: { srcs: string[]; width: number }) {
  const c = ogColours();
  const turn = (i: number) => (i - (srcs.length - 1) / 2) * 5;
  return (
    <div style={{ display: "flex" }}>
      {srcs.map((src, i) => (
        // eslint-disable-next-line @next/next/no-img-element -- the image renderer takes plain <img>
        <img
          key={i}
          src={src}
          width={width}
          height={width * 1.5}
          alt=""
          style={{
            marginLeft: i ? -width * 0.22 : 0,
            borderRadius: width * 0.06,
            transform: `rotate(${turn(i)}deg) translateY(${Math.abs(turn(i)) * 2}px)`,
            boxShadow: c.shadow,
          }}
        />
      ))}
    </div>
  );
}

/** Draws a share image using the bundled fonts. */
export async function ogResponse(node: ReactElement): Promise<ImageResponse> {
  return new ImageResponse(node, { ...OG_SIZE, fonts });
}

/** Text that wraps between words in Korean too, as on the site. */
export const WRAP = { wordBreak: "keep-all" as const };

/**
 * The site icon: 화 in the brand face, gold on the stage colour. Browser tabs
 * get rounded corners; Apple's home screen icon is square, as iOS rounds it.
 */
export async function iconResponse(size: number, rounded: boolean): Promise<ImageResponse> {
  const c = ogColours();
  const iconFonts = fonts.filter((f) => f.name === "Black Han Sans");
  return new ImageResponse(
    (
      <div
        style={{
          width: "100%",
          height: "100%",
          display: "flex",
          alignItems: "center",
          justifyContent: "center",
          background: c.bg,
          borderRadius: rounded ? size * 0.22 : 0,
          color: c.accent,
          fontFamily: "Black Han Sans",
          fontSize: size * 0.72,
          lineHeight: 1,
          // The face sits high in its line; this centres the glyph by eye.
          paddingTop: size * 0.08,
        }}
      >
        화
      </div>
    ),
    { width: size, height: size, fonts: iconFonts },
  );
}
