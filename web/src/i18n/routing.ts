import { defineRouting } from "next-intl/routing";

// English is the default; Korean matches the bilingual commentary. Mexican
// Spanish shows the recorded commentary in English (it was recorded in
// English and Korean only). The language is part of the address (/ko/), so a
// shared replay link opens in the sender's language.
export const routing = defineRouting({
  locales: ["en", "ko", "es-MX"],
  defaultLocale: "en",
});

export type Locale = (typeof routing.locales)[number];

/** Each language's own name, shown in the picker. */
export const LANGUAGES: Record<Locale, string> = { en: "English", ko: "한국어", "es-MX": "Español (México)" };
