import { expect, test } from "./fixtures";

test.describe("technical details and design system", () => {
  test("the footer leads to both pages, in each language", async ({ page }) => {
    for (const [locale, tech, design, designHeading] of [
      ["en", "Technical details", "Design system", "How the pages are built"],
      ["ko", "기술 정보", "디자인 시스템", "페이지를 만드는 방법"],
    ] as const) {
      await page.goto(`/${locale}/`);
      await page.getByRole("contentinfo").getByRole("link", { name: tech }).click();
      await expect(page).toHaveURL(new RegExp(`/${locale}/tech/$`));
      await expect(page.getByRole("heading", { level: 1 })).toHaveText(tech);
      await page.getByRole("contentinfo").getByRole("link", { name: design }).click();
      await expect(page).toHaveURL(new RegExp(`/${locale}/design/$`));
      await expect(page.getByRole("heading", { level: 1 })).toHaveText(designHeading);
    }
  });

  test("each colour swatch shows the three themes side by side", async ({ page }) => {
    await page.goto("/en/design/");
    const bg = page.locator("li", { has: page.locator("code", { hasText: /^--bg$/ }) });
    for (const [theme, colour] of [
      ["gold", "rgb(11, 11, 12)"],
      ["jade", "rgb(7, 17, 15)"],
      ["white", "rgb(247, 247, 245)"],
    ] as const) {
      await expect(bg.locator(`i[data-theme="${theme}"]`)).toHaveCSS("background-color", colour);
    }
  });

  test("the contents mark the section being read", async ({ page }) => {
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.goto("/en/design/");
    const contents = page.getByRole("navigation", { name: "Contents" });
    await contents.getByRole("link", { name: "Colour" }).click();
    await expect(contents.getByRole("link", { name: "Colour" })).toHaveAttribute("aria-current", "location");
  });

  test("both pages fit a phone without sideways scrolling", async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 800 });
    for (const path of ["/ko/tech/", "/ko/design/"]) {
      await page.goto(path);
      const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
      expect(overflow, path).toBe(0);
    }
  });
});
