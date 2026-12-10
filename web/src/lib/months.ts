// The month pages: which exist so far, and where each claim on them comes
// from. Text lives in messages/*.json under "months"; this file only says
// which paragraphs there are and which sources back each one.

export type SourceKey = "encyHwatu" | "encySipjangsaeng" | "encySagunja" | "wikiHanafuda" | "wikiHwatuKo" | "wiktGodori" | "wikiGostopKo" | "folkMorando";

export type Source = { title: string; work: string; url: string };

/** Every source was read on the date below; the page shows it. */
export const CHECKED = "2026-12-10";

export const SOURCES: Record<SourceKey, Source> = {
  encyHwatu: {
    title: "화투(花鬪)",
    work: "Encyclopedia of Korean Culture (한국민족문화대백과사전)",
    url: "https://encykorea.aks.ac.kr/Article/E0064919",
  },
  encySipjangsaeng: {
    title: "십장생문(十長生文)",
    work: "Encyclopedia of Korean Culture (한국민족문화대백과사전)",
    url: "https://encykorea.aks.ac.kr/Article/E0034033",
  },
  encySagunja: {
    title: "사군자(四君子)",
    work: "Encyclopedia of Korean Culture (한국민족문화대백과사전)",
    url: "https://encykorea.aks.ac.kr/Article/E0025395",
  },
  folkMorando: {
    title: "모란도(牡丹圖)",
    work: "Encyclopedia of Korean Folklore and Traditional Culture (한국민속대백과사전), National Folk Museum of Korea",
    url: "https://folkency.nfm.go.kr/topic/detail/6567",
  },
  wikiHanafuda: {
    title: "Hanafuda",
    work: "Wikipedia (English)",
    url: "https://en.wikipedia.org/wiki/Hanafuda",
  },
  wikiHwatuKo: {
    title: "화투",
    work: "Wikipedia (Korean, 위키백과)",
    url: "https://ko.wikipedia.org/wiki/%ED%99%94%ED%88%AC",
  },
  wikiGostopKo: {
    title: "고스톱",
    work: "Wikipedia (Korean, 위키백과)",
    url: "https://ko.wikipedia.org/wiki/%EA%B3%A0%EC%8A%A4%ED%86%B1",
  },
  wiktGodori: {
    title: "고도리",
    work: "Wiktionary (Korean, 위키낱말사전)",
    url: "https://ko.wiktionary.org/wiki/%EA%B3%A0%EB%8F%84%EB%A6%AC",
  },
};

/** A paragraph's message key and the sources it rests on. */
export type Paragraph = { key: string; sources: SourceKey[] };

/** The story of each month that has a page. Add a month here to publish it. */
export const MONTH_STORY: Record<number, Paragraph[]> = {
  1: [
    { key: "p1", sources: ["encySipjangsaeng"] },
    { key: "p2", sources: ["wikiHanafuda", "wikiHwatuKo"] },
  ],
  2: [
    { key: "p1", sources: ["encySagunja"] },
    { key: "p2", sources: ["wikiHwatuKo", "wikiHanafuda"] },
    { key: "p3", sources: ["wiktGodori"] },
  ],
  3: [
    { key: "p1", sources: ["wikiHwatuKo"] },
    { key: "p2", sources: ["wikiHanafuda", "wikiHwatuKo"] },
  ],
  4: [
    { key: "p1", sources: ["wikiHwatuKo", "wikiHanafuda"] },
    { key: "p2", sources: ["wikiHwatuKo", "wikiHanafuda"] },
    { key: "p3", sources: ["wikiGostopKo"] },
  ],
  5: [
    { key: "p1", sources: ["wikiHwatuKo"] },
    { key: "p2", sources: ["wikiHwatuKo"] },
    { key: "p3", sources: ["encySagunja"] },
  ],
  6: [
    { key: "p1", sources: ["wikiHwatuKo", "wikiGostopKo"] },
    { key: "p2", sources: ["folkMorando"] },
    { key: "p3", sources: ["wikiGostopKo"] },
  ],
  7: [
    { key: "p1", sources: ["wikiHwatuKo"] },
    { key: "p2", sources: ["wikiHanafuda"] },
  ],
  8: [
    { key: "p1", sources: ["wikiHwatuKo"] },
    { key: "p2", sources: ["wikiHanafuda"] },
    { key: "p3", sources: ["wikiHanafuda"] },
  ],
  9: [
    { key: "p1", sources: ["wikiHwatuKo", "wikiHanafuda"] },
    { key: "p2", sources: ["wikiGostopKo", "wikiHwatuKo"] },
    { key: "p3", sources: ["encySagunja"] },
  ],
  10: [
    { key: "p1", sources: ["wikiHwatuKo", "wikiHanafuda"] },
    { key: "p2", sources: ["encySipjangsaeng"] },
  ],
  11: [
    { key: "p1", sources: ["wikiHwatuKo", "wikiHanafuda"] },
    { key: "p2", sources: ["wikiHwatuKo"] },
  ],
  12: [
    { key: "p1", sources: ["wikiHwatuKo", "wikiHanafuda"] },
    { key: "p2", sources: ["wikiHanafuda", "wikiHwatuKo"] },
    { key: "p3", sources: ["wikiGostopKo"] },
  ],
};

/** The history of the deck, shown on every month page. */
export const HISTORY: Paragraph[] = [
  { key: "p1", sources: ["wikiHanafuda", "encyHwatu"] },
  { key: "p2", sources: ["encyHwatu", "wikiHwatuKo"] },
  { key: "p3", sources: ["encyHwatu", "wikiHwatuKo"] },
];

export const MONTH_PAGES = Object.keys(MONTH_STORY).map(Number);

/** Sources in the order the page first cites them, so they number 1, 2, 3… */
export function citedSources(paragraphs: Paragraph[]): SourceKey[] {
  return [...new Set(paragraphs.flatMap((p) => p.sources))];
}
