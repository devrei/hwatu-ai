import { expect, test as base } from "@playwright/test";

/** The site's prefix when it is built for a sub-folder, as on GitHub Pages. */
export const BASE = process.env.BASE_PATH ?? "";

/**
 * Tests open pages by their path in the site ("/en/"); with a base path set,
 * page.goto adds it, so the same tests run either way.
 *
 * Every browser test fails if the page logs an error or throws. React's
 * note about the theme script tag is the one known, harmless message.
 */
export const test = base.extend<{ errors: string[] }>({
  page: async ({ page }, provide) => {
    const goto = page.goto.bind(page);
    page.goto = (url, options) => goto(url.startsWith("/") ? `${BASE}${url}` : url, options);
    await provide(page);
  },
  errors: [
    async ({ page }, use) => {
      const errors: string[] = [];
      page.on("pageerror", (e) => errors.push(e.message));
      page.on("console", (m) => {
        if (m.type() === "error" && !m.text().includes("script tag")) errors.push(m.text());
      });
      await use(errors);
      expect(errors, "errors in the page").toEqual([]);
    },
    { auto: true },
  ],
});

export { expect };
