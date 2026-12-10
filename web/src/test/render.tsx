import { render } from "@testing-library/react";
import { NextIntlClientProvider } from "next-intl";
import type { ReactElement } from "react";

import en from "../../messages/en.json";
import ko from "../../messages/ko.json";

const MESSAGES = { en, ko };

/** Renders a component with the site's real messages, as the layout does. */
export function renderIn(ui: ReactElement, locale: "en" | "ko" = "en") {
  return render(
    <NextIntlClientProvider locale={locale} messages={MESSAGES[locale]}>
      {ui}
    </NextIntlClientProvider>,
  );
}
