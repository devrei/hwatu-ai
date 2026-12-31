import { BASE, expect, test } from "./fixtures";

test.describe("landing page", () => {
  test("opens with the heading and the two ways in", async ({ page }) => {
    await page.goto("/en/");
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Watch AI agents play Go-Stop");
    await page.getByRole("link", { name: "Watch a recorded game" }).click();
    await expect(page).toHaveURL(/#demo$/);
    await expect(page.getByRole("link", { name: "Learn to play" })).toHaveAttribute("href", `${BASE}/en/rules/`);
  });

  test("the demo steps with its keys only when it has focus", async ({ page }) => {
    await page.goto("/en/");
    const demo = page.locator("#demo");
    const position = demo.getByRole("slider");
    await expect(position).toHaveAttribute("aria-valuetext", /^Move 0 of/);
    await page.keyboard.press("ArrowRight");
    await expect(position).toHaveAttribute("aria-valuetext", /^Move 0 of/);
    await demo.getByRole("button", { name: "Next move" }).click();
    await page.keyboard.press("ArrowRight");
    await expect(position).toHaveAttribute("aria-valuetext", /^Move 2 of/);
  });
});

test.describe("games page", () => {
  test("the header's Games tab opens its own page, not a scroll", async ({ page }) => {
    await page.goto("/en/");
    await page.getByRole("navigation").getByRole("link", { name: "Games" }).click();
    await expect(page).toHaveURL(/\/en\/games\/$/);
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Recorded games");
  });

  test("every recorded game opens its replay, which leads back here", async ({ page }) => {
    await page.goto("/en/games/");
    const games = page.getByRole("main").getByRole("link");
    const count = await games.count();
    expect(count).toBeGreaterThan(0);
    for (let i = 0; i < count; i++) {
      const href = await games.nth(i).getAttribute("href");
      const res = await page.request.get(href!);
      expect(res.status(), href!).toBe(200);
    }
    await games.first().click();
    await page.getByRole("link", { name: /All games/ }).click();
    await expect(page).toHaveURL(/\/en\/games\/$/);
  });
});

test.describe("how it works page", () => {
  test("the header's How it works tab opens its own page", async ({ page }) => {
    await page.goto("/en/");
    await page.getByRole("navigation").getByRole("link", { name: "How it works" }).click();
    await expect(page).toHaveURL(/\/en\/how\/$/);
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("How it works");
    await expect(page.getByRole("main").getByRole("listitem")).toHaveCount(5);
  });
});

test.describe("themes", () => {
  test("Spotlight Gold is the default", async ({ page }) => {
    await page.goto("/en/");
    await expect(page.locator("html")).toHaveAttribute("data-theme", "gold");
  });

  test("a chosen theme survives reloads and switching language", async ({ page }) => {
    const scriptWarnings: string[] = [];
    page.on("console", (message) => {
      if (/encountered a script tag while rendering react component/i.test(message.text())) {
        scriptWarnings.push(message.text());
      }
    });
    await page.goto("/en/");
    await page.getByLabel("Theme").selectOption("white");
    await page.reload();
    await expect(page.locator("html")).toHaveAttribute("data-theme", "white");
    await page.getByLabel("Language").selectOption("ko");
    await expect(page).toHaveURL(/\/ko\/$/);
    await expect(page.locator("html")).toHaveAttribute("data-theme", "white");
    await expect(page.getByLabel("테마")).toHaveValue("white");
    expect(scriptWarnings).toEqual([]);
  });
});

test.describe("Mexican Spanish", () => {
  test("the language picker opens the same page in Spanish", async ({ page }) => {
    await page.goto("/en/rules/");
    await page.getByLabel("Language").selectOption("es-MX");
    await expect(page).toHaveURL(/\/es-MX\/rules\/$/);
    await expect(page.locator("html")).toHaveAttribute("lang", "es-MX");
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Cómo jugar Go-Stop");
    await expect(page.getByRole("navigation").getByRole("link", { name: "Partidas" })).toBeVisible();
  });

  test("a replay shows the recorded commentary in English, marked as English", async ({ page }) => {
    await page.goto("/es-MX/replays/2026-12-10-gogo-vs-imo/");
    await expect(page.getByText("Mostrar la línea en coreano")).toBeVisible();
    await page.getByRole("button", { name: "Final" }).click();
    const panel = page.locator("section").filter({ has: page.getByRole("heading", { name: "Comentarios" }) });
    await expect(panel.locator('span[lang="en"]').first()).toBeVisible();
    await expect(panel.locator('span[lang="ko"]').first()).toBeVisible();
  });

  test("no page scrolls sideways on a narrow phone", async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 800 });
    for (const path of ["/es-MX/", "/es-MX/rules/", "/es-MX/how/", "/es-MX/tech/", "/es-MX/design/", "/es-MX/months/"]) {
      await page.goto(path);
      const wide = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
      expect(wide, path).toBeLessThanOrEqual(0);
    }
  });
});

test.describe("keyboard and screen readers", () => {
  test("the first Tab offers Skip to content, which jumps past the header", async ({ page, isMobile }) => {
    test.skip(isMobile, "phones have no Tab key");
    await page.goto("/en/rules/");
    await page.keyboard.press("Tab");
    const skip = page.getByRole("link", { name: "Skip to content" });
    await expect(skip).toBeFocused();
    await expect(skip).toBeInViewport();
    await page.keyboard.press("Enter");
    await expect(page.locator("#content")).toBeFocused();
  });

  test("the Korean commentary toggle names the English line in Korean", async ({ page }) => {
    await page.goto("/ko/replays/2026-12-10-gogo-vs-imo/");
    await expect(page.getByText("영어 해설도 보기")).toBeVisible();
  });
});
