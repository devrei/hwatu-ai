import { expect, test } from "./fixtures";

test.describe("landing page", () => {
  test("opens with the heading and the two ways in", async ({ page }) => {
    await page.goto("/en/");
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Watch AI agents play Go-Stop");
    await page.getByRole("link", { name: "Watch a recorded game" }).click();
    await expect(page).toHaveURL(/#demo$/);
    await expect(page.getByRole("link", { name: "Learn to play" })).toHaveAttribute("href", "/en/rules/");
  });

  test("the demo steps with its keys only when it has focus", async ({ page }) => {
    await page.goto("/en/");
    const demo = page.locator("#demo");
    const position = demo.getByRole("slider");
    await expect(position).toHaveAttribute("aria-label", /^Move 0 of/);
    await page.keyboard.press("ArrowRight");
    await expect(position).toHaveAttribute("aria-label", /^Move 0 of/);
    await demo.getByRole("button", { name: "Next move" }).click();
    await page.keyboard.press("ArrowRight");
    await expect(position).toHaveAttribute("aria-label", /^Move 2 of/);
  });

  test("every recorded game in the list opens its replay", async ({ page }) => {
    await page.goto("/en/");
    const games = page.locator("#games").getByRole("link");
    const count = await games.count();
    expect(count).toBeGreaterThan(0);
    for (let i = 0; i < count; i++) {
      const href = await games.nth(i).getAttribute("href");
      const res = await page.request.get(href!);
      expect(res.status(), href!).toBe(200);
    }
  });
});

test.describe("themes", () => {
  test("Spotlight Gold is the default", async ({ page }) => {
    await page.goto("/en/");
    await expect(page.locator("html")).toHaveAttribute("data-theme", "gold");
  });

  test("a chosen theme survives reloads and switching language", async ({ page }) => {
    await page.goto("/en/");
    await page.getByLabel("Theme").selectOption("paper");
    await page.reload();
    await expect(page.locator("html")).toHaveAttribute("data-theme", "paper");
    await page.getByLabel("Language").selectOption("ko");
    await expect(page).toHaveURL(/\/ko\/$/);
    await expect(page.locator("html")).toHaveAttribute("data-theme", "paper");
    await expect(page.getByLabel("테마")).toHaveValue("paper");
  });
});
