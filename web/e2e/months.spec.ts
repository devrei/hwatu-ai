import { MONTH_PAGES } from "../src/lib/months";
import { expect, test } from "./fixtures";

for (const locale of ["en", "ko", "es-MX"]) {
  for (const month of MONTH_PAGES) {
    test(`month ${month} (${locale}): four cards, every citation resolves`, async ({ page }) => {
      await page.goto(`/${locale}/months/${month}/`);
      const cards = page.locator("#cards ~ ul img");
      await expect(cards).toHaveCount(4);
      for (const img of await cards.all()) {
        await expect(img).toHaveJSProperty("complete", true);
        expect(await img.evaluate((el: HTMLImageElement) => el.naturalWidth)).toBeGreaterThan(0);
      }
      // Each [n] points at an entry in the sources list, and each entry links out.
      for (const cite of await page.locator("sup a").all()) {
        const target = (await cite.getAttribute("href"))!;
        await expect(page.locator(target)).toHaveCount(1);
      }
      for (const link of await page.locator("#sources ~ ol a").all()) {
        expect(await link.getAttribute("href")).toMatch(/^https:\/\//);
      }
    });
  }
}

test("the Cards tab lists all twelve months, each leading to its page and back", async ({ page }) => {
  await page.goto("/en/");
  await page.getByRole("navigation").getByRole("link", { name: "Cards" }).click();
  await expect(page).toHaveURL(/\/en\/months\/$/);
  const months = page.getByRole("main").getByRole("link");
  await expect(months).toHaveCount(MONTH_PAGES.length);
  await expect(page.getByRole("main").getByRole("img")).toHaveCount(MONTH_PAGES.length * 4);
  await months.nth(2).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("March · Cherry blossom");
  await page.getByRole("link", { name: /All months/ }).click();
  await expect(page).toHaveURL(/\/en\/months\/$/);
});

test("the rules page links to all twelve months", async ({ page }) => {
  await page.goto("/en/rules/");
  await page.getByRole("link", { name: /See all twelve months/ }).click();
  await expect(page).toHaveURL(/\/en\/months\/$/);
});

test("the month pages chain from first to last", async ({ page }) => {
  await page.goto(`/en/months/${MONTH_PAGES[0]}/`);
  for (const next of MONTH_PAGES.slice(1)) {
    await page.getByRole("link", { name: /Next month/ }).click();
    await expect(page).toHaveURL(new RegExp(`/en/months/${next}/$`));
  }
  await expect(page.getByRole("link", { name: /Next month/ })).toHaveCount(0);
});

test("the rules page leads to a month page", async ({ page }) => {
  await page.goto("/en/rules/");
  await page.getByRole("button", { name: "January bright" }).first().click();
  await page.getByRole("link", { name: /More about January/ }).click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("January · Pine");
});

test("a month page fits a phone without sideways scrolling", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 800 });
  await page.goto("/ko/months/2/");
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
  expect(overflow).toBe(0);
});
