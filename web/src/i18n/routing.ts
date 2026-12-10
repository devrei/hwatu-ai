import { defineRouting } from "next-intl/routing";

// English is the default; Korean matches the bilingual commentary. The
// language is part of the address (/ko/), so a shared replay link opens in
// the sender's language. More languages come later.
export const routing = defineRouting({
  locales: ["en", "ko"],
  defaultLocale: "en",
});

export type Locale = (typeof routing.locales)[number];

/** Each language's own name, shown in the picker. */
export const LANGUAGES: Record<Locale, string> = { en: "English", ko: "한국어" };
